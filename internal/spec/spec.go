// Package spec describes the Hoxly API operations the CLI exposes. The table
// itself is generated from the OpenAPI contract into zz_generated.go by
// gen/generate.mjs.
package spec

// Kind is how a flag's value is read and sent.
type Kind int

const (
	// String is sent as a JSON string.
	String Kind = iota
	// Integer is sent as a JSON number without decimals.
	Integer
	// Number is sent as a JSON number.
	Number
	// Bool is sent as true or false.
	Bool
	// StringList is a comma-separated or repeated flag, sent as an array of strings.
	StringList
	// Map is key=value pairs, sent as an object of strings.
	Map
	// JSON is any JSON value, given inline or as @file.
	JSON
)

// Field is one flag: a query parameter or a body property. Body properties
// inside objects use dotted names, such as contact.name. Name is the name on
// the wire (camelCase); the flag is its kebab-case form.
type Field struct {
	Name     string
	Kind     Kind
	Required bool
	// Nullable fields also take the word null, sent as JSON null.
	Nullable    bool
	Enum        []string
	Default     string
	Description string
}

// Param is a path parameter, given as a positional argument.
type Param struct {
	Name        string
	Description string
}

// Idempotency says whether an operation takes an Idempotency-Key header.
type Idempotency int

const (
	// NoIdempotency operations take no Idempotency-Key.
	NoIdempotency Idempotency = iota
	// IdempotencyOptional operations take one when given.
	IdempotencyOptional
	// IdempotencyRequired operations need one; the CLI makes one up when none is given.
	IdempotencyRequired
)

// Operation is one API call.
type Operation struct {
	Resource    string
	Method      string
	HTTP        string
	Path        string
	Summary     string
	Description string
	PathParams  []Param
	Query       []Field
	Body        []Field
	// HasBody is true when the operation takes a JSON body, even an empty one.
	HasBody     bool
	Idempotency Idempotency
	// Paged operations take page and pageSize and answer with page and pages.
	Paged bool
	// Scopes the key's role needs, and the plan feature the business needs.
	Scopes      []string
	PlanFeature string
	// Deprecated operations keep working but should not be used in new code.
	Deprecated bool
}
