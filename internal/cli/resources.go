package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/hoxly-app/hoxly-cli/internal/api"
	"github.com/hoxly-app/hoxly-cli/internal/spec"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var camelBoundary = regexp.MustCompile(`([a-z0-9])([A-Z])`)

// kebab turns API names into command and flag names: time_off -> time-off,
// set_sold_out -> set-sold-out, ubicacionId -> ubicacion-id.
func kebab(s string) string {
	return strings.ToLower(strings.ReplaceAll(camelBoundary.ReplaceAllString(s, "$1-$2"), "_", "-"))
}

// resourceCommands returns one command per resource, with one subcommand per operation.
func resourceCommands(app *App) []*cobra.Command {
	var out []*cobra.Command
	byName := map[string]*cobra.Command{}
	for i := range spec.Operations {
		op := &spec.Operations[i]
		parent := byName[op.Resource]
		if parent == nil {
			parent = &cobra.Command{
				Use:   kebab(op.Resource),
				Short: resourceShort(op.Resource),
				Long:  resourceLong(op.Resource),
				Args:  noArgs,
				RunE:  func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
			}
			byName[op.Resource] = parent
			out = append(out, parent)
		}
		parent.AddCommand(operationCommand(app, op))
	}
	return out
}

func resourceLong(resource string) string {
	if d := spec.Resources[resource]; d != "" {
		return d
	}
	return resourceFallback[resource]
}

// resourceShort is the first sentence of the resource's description.
func resourceShort(resource string) string {
	d := resourceLong(resource)
	if d == "" {
		return strings.ReplaceAll(resource, "_", " ")
	}
	sentences := strings.SplitAfter(d, ". ")
	short := strings.TrimSpace(sentences[0])
	if short == "Deprecated." && len(sentences) > 1 {
		short = "(deprecated) " + strings.TrimSpace(sentences[1])
	}
	return strings.TrimSuffix(short, ".")
}

// resourceFallback describes the resources while the contract has no tag
// descriptions; a tag description, once there, wins.
var resourceFallback = map[string]string{
	"cash":         "POS cash drawer sessions and the end-of-day Z report.",
	"invoices":     "Invoices issued from tables and the POS, and their CSV export.",
	"locations":    "The business's venues. Most operations take a location id from here.",
	"me":           "The business, plan, role and scopes of the API key.",
	"menus":        "Menus, their published version, prices and items sold out.",
	"orders":       "Orders sent to the kitchen, from diners, staff and devices.",
	"organization": "The business and its legal entities.",
	"reports":      "Sales and kitchen reports over a date range.",
	"reviews":      "Private feedback diners left.",
	"shifts":       "The weekly staff schedule.",
	"tables":       "Tables, their open session (bill) and its orders.",
	"time_entries": "Time clock records: clock in, out and breaks.",
	"time_off":     "Staff time off requests.",
}

// pageItems names the array that holds the items of each paged operation's
// answer. TestEveryPagedOperationNamesItsItems keeps it complete.
var pageItems = map[string]string{
	"invoices.list":  "invoices",
	"reports.orders": "rows",
	"reviews.list":   "reviews",
}

func operationCommand(app *App, op *spec.Operation) *cobra.Command {
	use := kebab(op.Method)
	for _, p := range op.PathParams {
		use += " <" + kebab(p.Name) + ">"
	}
	long := op.Summary + "."
	short := op.Summary
	if op.Deprecated {
		long = "Deprecated. " + long
		short = "(deprecated) " + short
	}
	if op.Description != "" {
		long += "\n\n" + op.Description
	}
	long += fmt.Sprintf("\n\nAPI: %s %s", op.HTTP, op.Path)
	if op.HTTP != "GET" {
		long += "\nNeeds an API key with write access."
	}
	if len(op.Scopes) > 0 {
		long += "\nScopes: " + strings.Join(op.Scopes, ", ")
	}
	if op.PlanFeature != "" {
		long += "\nPlan feature: " + op.PlanFeature
	}
	var described []string
	for _, p := range op.PathParams {
		if p.Description != "" {
			described = append(described, fmt.Sprintf("  <%s>  %s", kebab(p.Name), p.Description))
		}
	}
	if len(described) > 0 {
		long += "\n\nArguments:\n" + strings.Join(described, "\n")
	}
	if op.HasBody {
		long += "\n\nFlags set the body's fields; --data sends a whole JSON body, and flags given with it override its fields."
	}
	if op.Paged {
		long += "\n\nAnswers one page (--page, --page-size); --all follows every page."
	}

	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  long,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != len(op.PathParams) {
				names := make([]string, len(op.PathParams))
				for i, p := range op.PathParams {
					names[i] = "<" + kebab(p.Name) + ">"
				}
				if len(names) == 0 {
					return usagef("unexpected argument %q", args[0])
				}
				return usagef("expected %s", strings.Join(names, " "))
			}
			return nil
		},
	}
	cmd.Example = examples[op.Resource+"."+op.Method]

	f := cmd.Flags()
	query := bindFields(cmd, op.Query)
	body := bindFields(cmd, op.Body)
	var data, idempotencyKey string
	var all bool
	if op.HasBody {
		f.StringVarP(&data, "data", "d", "", "JSON body, inline or @file (@- for stdin)")
	}
	switch op.Idempotency {
	case spec.IdempotencyRequired:
		f.StringVar(&idempotencyKey, "idempotency-key", "", "Idempotency-Key header, 8 to 200 characters (default: a new UUID, reused on retries)")
	case spec.IdempotencyOptional:
		f.StringVar(&idempotencyKey, "idempotency-key", "", "Idempotency-Key header, 8 to 200 characters; makes the command safe to repeat")
	}
	if op.Paged {
		f.BoolVar(&all, "all", false, "follow every page and print all items as one JSON array")
	}

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		path := op.Path
		for i, p := range op.PathParams {
			if args[i] == "" {
				return usagef("<%s> cannot be empty", kebab(p.Name))
			}
			path = strings.Replace(path, "{"+p.Name+"}", url.PathEscape(args[i]), 1)
		}
		if err := query.checkRequired(cmd.Flags()); err != nil {
			return err
		}
		q := url.Values{}
		if err := query.toQuery(app, cmd.Flags(), q); err != nil {
			return err
		}
		req := api.Request{Method: op.HTTP, Path: path, Query: q}
		if op.HasBody {
			obj, err := readJSONObject(app, data)
			if err != nil {
				return err
			}
			if err := body.toBody(app, cmd.Flags(), obj); err != nil {
				return err
			}
			req.Body = obj
		} else if op.HTTP == "POST" || op.HTTP == "PATCH" || op.HTTP == "PUT" {
			// A write always carries a JSON object.
			req.Body = map[string]any{}
		}
		if op.Idempotency != spec.NoIdempotency {
			if idempotencyKey != "" && (len(idempotencyKey) < 8 || len(idempotencyKey) > 200) {
				return usagef("--idempotency-key must have 8 to 200 characters")
			}
			req.IdempotencyKey = idempotencyKey
			if req.IdempotencyKey == "" && op.Idempotency == spec.IdempotencyRequired {
				req.IdempotencyKey = api.NewIdempotencyKey()
			}
		}
		if all {
			return app.listAll(cmd.Context(), req, pageItems[op.Resource+"."+op.Method])
		}
		res, err := app.send(cmd.Context(), req)
		if err != nil || res == nil {
			return err
		}
		return app.printResponse(res)
	}
	return cmd
}

// readJSONObject parses --data: inline JSON, @file or @- for stdin. Empty means {}.
func readJSONObject(app *App, data string) (map[string]any, error) {
	obj := map[string]any{}
	if data == "" {
		return obj, nil
	}
	b, err := readArg(app, data)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &obj); err != nil {
		return nil, usagef("--data is not a JSON object: %v", err)
	}
	return obj, nil
}

// maxPage is the highest page the API serves.
const maxPage = 10000

// listAll asks for page 1, 2, … (from --page if given, 100 items a page
// unless --page-size says otherwise) and stops after the page whose number
// reaches the answer's "pages", after an empty page, or when the answer has
// no "pages". It prints every item as one JSON array. itemsKey names the
// array of items in each answer; when empty, it is the answer's only array of
// objects.
func (app *App) listAll(ctx context.Context, req api.Request, itemsKey string) error {
	q := url.Values{}
	for k, v := range req.Query {
		q[k] = v
	}
	page := 1
	if s := q.Get("page"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return usagef("--page must be a number from 1")
		}
		page = n
	}
	if q.Get("pageSize") == "" {
		q.Set("pageSize", "100")
	}
	items := []json.RawMessage{}
	for ; page <= maxPage; page++ {
		q.Set("page", strconv.Itoa(page))
		req.Query = q
		res, err := app.send(ctx, req)
		if err != nil || res == nil {
			return err
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(res.Body, &obj); err != nil {
			return fmt.Errorf("reading page %d: the answer is not a JSON object", page)
		}
		key := itemsKey
		if key == "" {
			if key, err = itemsArray(obj); err != nil {
				return err
			}
		}
		var got []json.RawMessage
		if err := json.Unmarshal(obj[key], &got); err != nil {
			return fmt.Errorf("reading page %d: no %q array in the answer", page, key)
		}
		items = append(items, got...)
		var pages int
		if err := json.Unmarshal(obj["pages"], &pages); err != nil || len(got) == 0 || page >= pages {
			break
		}
	}
	b, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return app.printJSON(b)
}

// itemsArray finds the key of the only array of objects in a page.
func itemsArray(obj map[string]json.RawMessage) (string, error) {
	var arrays, ofObjects []string
	for k, v := range obj {
		var a []json.RawMessage
		if json.Unmarshal(v, &a) != nil {
			continue
		}
		arrays = append(arrays, k)
		if len(a) > 0 && strings.HasPrefix(strings.TrimSpace(string(a[0])), "{") {
			ofObjects = append(ofObjects, k)
		}
	}
	switch {
	case len(ofObjects) == 1:
		return ofObjects[0], nil
	case len(arrays) == 1:
		return arrays[0], nil
	}
	sort.Strings(arrays)
	return "", fmt.Errorf("cannot tell which array of the answer holds the items (%s); leave out --all and use --page", strings.Join(arrays, ", "))
}

// fieldSet is the flags bound for a list of fields.
type fieldSet []spec.Field

// flagName is a field's flag. A body field called data is --file-data:
// --data is the whole JSON body.
func flagName(field string) string {
	if field == "data" {
		return "file-data"
	}
	return kebab(field)
}

func flagUsage(fl spec.Field) string {
	u := fl.Description
	if fl.Kind == spec.Map {
		u = strings.TrimSpace(u + " Repeat as key=value.")
	}
	if fl.Kind == spec.JSON {
		u = strings.TrimSpace(u + " JSON, inline or @file; a plain word, such as an id, is sent as a string.")
	}
	if len(fl.Enum) > 0 {
		u = strings.TrimSpace(u + " One of: " + strings.Join(fl.Enum, ", ") + ".")
	}
	if fl.Nullable {
		u = strings.TrimSpace(u + " null sends null.")
	}
	if fl.Default != "" && !strings.Contains(u, "efault") {
		u = strings.TrimSpace(u + " Default " + fl.Default + ".")
	}
	if fl.Required {
		u = strings.TrimSpace("(required) " + u)
	}
	return u
}

// asString reports whether a field is read as a string flag: strings, JSON,
// and nullable numbers and booleans, which also take the word null.
func asString(fl spec.Field) bool {
	switch fl.Kind {
	case spec.Integer, spec.Number, spec.Bool:
		return fl.Nullable
	case spec.StringList, spec.Map:
		return false
	}
	return true
}

func bindFields(cmd *cobra.Command, fields []spec.Field) fieldSet {
	f := cmd.Flags()
	for _, fl := range fields {
		name := flagName(fl.Name)
		usage := flagUsage(fl)
		switch {
		case asString(fl):
			f.String(name, "", usage)
		case fl.Kind == spec.Integer:
			f.Int64(name, 0, usage)
		case fl.Kind == spec.Number:
			f.Float64(name, 0, usage)
		case fl.Kind == spec.Bool:
			f.Bool(name, false, usage)
		case fl.Kind == spec.StringList:
			f.StringSlice(name, nil, usage)
		case fl.Kind == spec.Map:
			f.StringArray(name, nil, usage)
		}
		if fl.Kind == spec.Bool {
			f.Lookup(name).NoOptDefVal = "true"
		}
		if len(fl.Enum) > 0 {
			enum := fl.Enum
			_ = cmd.RegisterFlagCompletionFunc(name, func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
				return enum, cobra.ShellCompDirectiveNoFileComp
			})
		}
	}
	return fieldSet(fields)
}

// value reads a changed flag as the JSON value to send.
func value(fs *pflag.FlagSet, fl spec.Field, app *App) (any, error) {
	name := flagName(fl.Name)
	if asString(fl) {
		s, err := fs.GetString(name)
		if err != nil {
			return nil, err
		}
		if fl.Nullable && s == "null" {
			return nil, nil
		}
		switch fl.Kind {
		case spec.Integer:
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return nil, usagef("--%s takes a whole number or null, got %q", name, s)
			}
			return n, nil
		case spec.Number:
			n, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return nil, usagef("--%s takes a number or null, got %q", name, s)
			}
			return n, nil
		case spec.Bool:
			b, err := strconv.ParseBool(s)
			if err != nil {
				return nil, usagef("--%s takes true, false or null, got %q", name, s)
			}
			return b, nil
		case spec.JSON:
			return jsonValue(app, name, s)
		}
		if err := checkEnum(fl, s); err != nil {
			return nil, err
		}
		return s, nil
	}
	switch fl.Kind {
	case spec.Integer:
		return fs.GetInt64(name)
	case spec.Number:
		return fs.GetFloat64(name)
	case spec.Bool:
		return fs.GetBool(name)
	case spec.StringList:
		v, err := fs.GetStringSlice(name)
		if err != nil {
			return nil, err
		}
		if err := checkEnum(fl, v...); err != nil {
			return nil, err
		}
		return v, nil
	default: // spec.Map
		pairs, err := fs.GetStringArray(name)
		if err != nil {
			return nil, err
		}
		m := map[string]any{}
		for _, p := range pairs {
			k, v, ok := strings.Cut(p, "=")
			if !ok || k == "" {
				return nil, usagef("--%s takes key=value, got %q", name, p)
			}
			m[k] = v
		}
		return m, nil
	}
}

// jsonValue reads a JSON flag, inline or @file. A plain word, such as an id,
// is sent as a string; anything that looks like JSON must parse.
func jsonValue(app *App, name, s string) (any, error) {
	b, err := readArg(app, s)
	if err != nil {
		return nil, err
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		if t := strings.TrimSpace(s); t != "" && !strings.HasPrefix(s, "@") && !strings.ContainsAny(t[:1], "{[\"") {
			return s, nil
		}
		return nil, usagef("--%s is not valid JSON: %v", name, err)
	}
	return v, nil
}

func checkEnum(fl spec.Field, vals ...string) error {
	if len(fl.Enum) == 0 {
		return nil
	}
	for _, v := range vals {
		ok := false
		for _, e := range fl.Enum {
			if v == e {
				ok = true
				break
			}
		}
		if !ok {
			return usagef("--%s must be one of %s, got %q", flagName(fl.Name), strings.Join(fl.Enum, ", "), v)
		}
	}
	return nil
}

// checkRequired refuses a command without a required query parameter: unlike
// body fields, these cannot come from --data.
func (fsx fieldSet) checkRequired(fs *pflag.FlagSet) error {
	var missing []string
	for _, fl := range fsx {
		if fl.Required && !fs.Changed(flagName(fl.Name)) {
			missing = append(missing, "--"+flagName(fl.Name))
		}
	}
	if len(missing) > 0 {
		return usagef("missing %s", strings.Join(missing, ", "))
	}
	return nil
}

func (fsx fieldSet) toQuery(app *App, fs *pflag.FlagSet, q url.Values) error {
	for _, fl := range fsx {
		if !fs.Changed(flagName(fl.Name)) {
			continue
		}
		v, err := value(fs, fl, app)
		if err != nil {
			return err
		}
		switch t := v.(type) {
		case nil:
		case []string:
			for _, s := range t {
				q.Add(fl.Name, s)
			}
		case map[string]any:
			for k, s := range t {
				q.Add(fl.Name+"["+k+"]", fmt.Sprint(s))
			}
		default:
			q.Set(fl.Name, fmt.Sprint(t))
		}
	}
	return nil
}

func (fsx fieldSet) toBody(app *App, fs *pflag.FlagSet, obj map[string]any) error {
	for _, fl := range fsx {
		if !fs.Changed(flagName(fl.Name)) {
			continue
		}
		v, err := value(fs, fl, app)
		if err != nil {
			return err
		}
		setPath(obj, strings.Split(fl.Name, "."), v)
	}
	return nil
}

// setPath sets obj[a][b]... = v, creating objects on the way and replacing
// anything that is not one.
func setPath(obj map[string]any, path []string, v any) {
	for _, k := range path[:len(path)-1] {
		next, ok := obj[k].(map[string]any)
		if !ok {
			next = map[string]any{}
			obj[k] = next
		}
		obj = next
	}
	obj[path[len(path)-1]] = v
}
