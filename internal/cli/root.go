// Package cli builds the hoxly command tree: one command per API operation,
// from the generated table in internal/spec, plus login, logout, whoami and
// api.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/hoxly-app/hoxly-cli/internal/api"
	"github.com/hoxly-app/hoxly-cli/internal/config"
	"github.com/hoxly-app/hoxly-cli/internal/spec"
	"github.com/hoxly-app/hoxly-cli/internal/version"
	"github.com/spf13/cobra"
)

// App is the CLI's state: where it writes, and the global flags.
type App struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
	// HTTP is the client for API calls; nil for the default.
	HTTP *http.Client
	// Sleep is replaced in tests.
	Sleep func(time.Duration)
	// IsTerminal reports whether In is a terminal, for the login prompt.
	IsTerminal func() bool
	// ReadSecret reads a line from the terminal without echo.
	ReadSecret func() (string, error)

	apiKey     string
	profile    string
	baseURL    string
	maxRetries int
	timeout    time.Duration
	compact    bool
	dryRun     bool
}

// usageError is a mistake in the command line; it exits with status 2.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

func usagef(format string, args ...any) error { return usageError{fmt.Errorf(format, args...)} }

// ExitCode maps an error from Execute to the process exit status.
func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var u usageError
	if errors.As(err, &u) {
		return 2
	}
	return 1
}

// NewRoot returns the hoxly command.
func NewRoot(app *App) *cobra.Command {
	if app.Sleep == nil {
		app.Sleep = time.Sleep
	}
	root := &cobra.Command{
		Use:   "hoxly",
		Short: "Work with the Hoxly API from your terminal",
		Long: `hoxly calls every operation of the Hoxly API: orders, menus, tables,
invoices, cash, reports, shifts, time off and the time clock of your venues.

Authenticate once with "hoxly login", or set HOXLY_API_KEY. Create keys in
Dashboard › Settings › API; keys are read-only unless created with write access.`,
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetIn(app.In)
	root.SetOut(app.Out)
	root.SetErr(app.Err)
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })

	pf := root.PersistentFlags()
	pf.StringVar(&app.apiKey, "api-key", "", "API key; overrides HOXLY_API_KEY and the profile")
	pf.StringVarP(&app.profile, "profile", "p", "", `profile saved by "hoxly login" (default "default", or HOXLY_PROFILE)`)
	pf.StringVar(&app.baseURL, "base-url", "", "API base URL; overrides HOXLY_BASE_URL and the profile (default "+spec.BaseURL+")")
	pf.IntVar(&app.maxRetries, "max-retries", 2, "retries after a 429 and, for requests safe to repeat, a network error, 408 or 5xx")
	pf.DurationVar(&app.timeout, "timeout", 30*time.Second, "time limit for each attempt")
	pf.BoolVar(&app.compact, "compact", false, "print JSON on one line")
	pf.BoolVar(&app.dryRun, "dry-run", false, "print the request instead of sending it")

	root.AddGroup(&cobra.Group{ID: "resources", Title: "API resources:"}, &cobra.Group{ID: "tools", Title: "Tools:"})
	for _, c := range resourceCommands(app) {
		c.GroupID = "resources"
		root.AddCommand(c)
	}
	for _, c := range []*cobra.Command{loginCommand(app), logoutCommand(app), whoamiCommand(app), apiCommand(app), versionCommand(app)} {
		c.GroupID = "tools"
		root.AddCommand(c)
	}
	root.AddCommand(docsCommand(root))
	root.SetHelpCommandGroupID("tools")
	root.SetCompletionCommandGroupID("tools")
	return root
}

// Execute runs the CLI with the process's arguments and streams, and returns the exit status.
func Execute(ctx context.Context) int {
	app := &App{In: os.Stdin, Out: os.Stdout, Err: os.Stderr, IsTerminal: stdinIsTerminal, ReadSecret: readSecret}
	root := NewRoot(app)
	err := root.ExecuteContext(ctx)
	if err != nil {
		printError(app.Err, err)
	}
	return ExitCode(err)
}

func printError(w io.Writer, err error) {
	var apiErr *api.Error
	if errors.As(err, &apiErr) {
		fmt.Fprintf(w, "Error: %s\n", err.Error())
		if h := apiErr.Hint(); h != "" {
			fmt.Fprintf(w, "Hint: %s\n", h)
		}
		return
	}
	msg := err.Error()
	var u usageError
	if errors.As(err, &u) && !strings.Contains(msg, "--help") {
		msg += "\nRun with --help for usage."
	}
	fmt.Fprintf(w, "Error: %s\n", msg)
}

// credentials resolves the key, base URL and profile name for a call.
type credentials struct {
	apiKey      string
	keySource   string
	baseURL     string
	profileName string
	profile     *config.Profile
	file        *config.File
}

func (app *App) credentials() (*credentials, error) {
	f, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("reading the config file: %w", err)
	}
	c := &credentials{file: f, profileName: app.profileName()}
	c.profile = f.Profile(c.profileName)
	switch {
	case app.apiKey != "":
		c.apiKey, c.keySource = app.apiKey, "--api-key"
	case os.Getenv("HOXLY_API_KEY") != "":
		c.apiKey, c.keySource = os.Getenv("HOXLY_API_KEY"), "HOXLY_API_KEY"
	case c.profile != nil && c.profile.APIKey != "":
		c.apiKey, c.keySource = c.profile.APIKey, "profile "+c.profileName
	}
	base := spec.BaseURL
	switch {
	case app.baseURL != "":
		base = app.baseURL
	case os.Getenv("HOXLY_BASE_URL") != "":
		base = os.Getenv("HOXLY_BASE_URL")
	case c.profile != nil && c.profile.BaseURL != "":
		base = c.profile.BaseURL
	}
	if c.baseURL, err = api.CheckBaseURL(base); err != nil {
		return nil, usageError{err}
	}
	return c, nil
}

func (app *App) profileName() string {
	if app.profile != "" {
		return app.profile
	}
	if p := os.Getenv("HOXLY_PROFILE"); p != "" {
		return p
	}
	return "default"
}

func (app *App) client(c *credentials) *api.Client {
	return &api.Client{
		APIKey:     c.apiKey,
		BaseURL:    c.baseURL,
		UserAgent:  api.DefaultUserAgent(version.Version),
		Timeout:    app.timeout,
		MaxRetries: app.maxRetries,
		HTTP:       app.HTTP,
		Sleep:      app.Sleep,
	}
}

// send runs one request, or prints it with --dry-run (and returns nil, nil).
func (app *App) send(ctx context.Context, r api.Request) (*api.Response, error) {
	c, err := app.credentials()
	if err != nil {
		return nil, err
	}
	if app.dryRun {
		return nil, app.printDryRun(c, r)
	}
	return app.client(c).Do(ctx, r)
}

func versionCommand(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the CLI and API versions",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintf(app.Out, "hoxly %s\nAPI v%s, %d operations\n", version.Version, spec.SpecVersion, len(spec.Operations))
			if version.Commit != "" && version.Commit != "none" {
				fmt.Fprintf(app.Out, "commit %s %s\n", version.Commit, version.Date)
			}
			return nil
		},
	}
}

func noArgs(_ *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usagef("unexpected argument %q", args[0])
	}
	return nil
}
