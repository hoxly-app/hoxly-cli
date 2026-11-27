package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hoxly-app/hoxly-cli/internal/api"
	"github.com/hoxly-app/hoxly-cli/internal/config"
	"github.com/hoxly-app/hoxly-cli/internal/spec"
	"github.com/spf13/cobra"
)

func loginCommand(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Save an API key in a profile",
		Long: `Saves an API key, after checking it with GET /me, in the profile named by
--profile ("default" if not given). Paste the key at the prompt, or pipe it
in: echo "$KEY" | hoxly login. --base-url is saved with the profile.

Create keys in Dashboard › Settings › API. A key is read-only (GET requests)
unless it was created with write access.`,
		Example: "  hoxly login\n  hoxly login --profile pre --base-url " + spec.TestBaseURL,
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			key := app.apiKey
			if key == "" {
				var err error
				if key, err = app.promptKey(); err != nil {
					return err
				}
			}
			key = strings.TrimSpace(key)
			if !api.ValidKey(key) {
				return usagef("that does not look like a Hoxly API key (hxk_ and 43 characters)")
			}
			app.apiKey = key
			c, err := app.credentials()
			if err != nil {
				return err
			}
			me, err := app.me(cmd.Context(), c)
			if err != nil {
				return fmt.Errorf("the key did not work: %w", err)
			}
			p := c.file.Profile(c.profileName)
			if p == nil {
				p = &config.Profile{}
				c.file.Profiles[c.profileName] = p
			}
			p.APIKey = key
			if app.baseURL != "" {
				p.BaseURL = c.baseURL
			}
			if err := c.file.Save(); err != nil {
				return err
			}
			path, _ := config.Path()
			fmt.Fprintf(app.Err, "Saved %s (%s) as profile %q in %s\n", mask(key), me.describe(), c.profileName, path)
			return nil
		},
	}
}

func (app *App) promptKey() (string, error) {
	if app.IsTerminal != nil && app.IsTerminal() && app.ReadSecret != nil {
		fmt.Fprint(app.Err, "API key (hxk_…): ")
		key, err := app.ReadSecret()
		fmt.Fprintln(app.Err)
		return key, err
	}
	line, err := bufio.NewReader(app.In).ReadString('\n')
	if err != nil && line == "" {
		return "", usagef("no API key on stdin")
	}
	return line, nil
}

// meAnswer is the part of GET /me the CLI shows.
type meAnswer struct {
	Principal struct {
		Name   string `json:"name"`
		Access string `json:"access"`
	} `json:"principal"`
	Venue struct {
		Name string `json:"name"`
	} `json:"venue"`
	Plan struct {
		Label string `json:"label"`
	} `json:"plan"`
	Scopes []string `json:"scopes"`
}

// describe is "<business>, read access" or as much of it as the answer has.
func (m *meAnswer) describe() string {
	var parts []string
	if m.Venue.Name != "" {
		parts = append(parts, m.Venue.Name)
	}
	if m.Principal.Access != "" {
		parts = append(parts, m.Principal.Access+" access")
	}
	if len(parts) == 0 {
		return "accepted"
	}
	return strings.Join(parts, ", ")
}

func (app *App) me(ctx context.Context, c *credentials) (*meAnswer, error) {
	res, err := app.client(c).Do(ctx, api.Request{Method: "GET", Path: "/me"})
	if err != nil {
		return nil, err
	}
	m := &meAnswer{}
	_ = json.Unmarshal(res.Body, m)
	return m, nil
}

func logoutCommand(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove a saved profile",
		Long:  `Removes the profile named by --profile ("default" if not given) from the config file. The key itself stays valid until you revoke it in Dashboard › Settings › API.`,
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			f, err := config.Load()
			if err != nil {
				return err
			}
			name := app.profileName()
			if f.Profile(name) == nil {
				return usagef("there is no profile %q", name)
			}
			delete(f.Profiles, name)
			if err := f.Save(); err != nil {
				return err
			}
			fmt.Fprintf(app.Err, "Removed profile %q\n", name)
			return nil
		},
	}
}

func whoamiCommand(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show which key and base URL commands use, and what the key can do",
		Long: `Shows the config file, the key and base URL a command would use, and, from
GET /me, the business, the key's access (read or write), the plan and the
scopes. "hoxly me get" prints the whole answer as JSON.`,
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := app.credentials()
			if err != nil {
				return err
			}
			path, _ := config.Path()
			fmt.Fprintf(app.Out, "Config:   %s\n", path)
			if names := c.file.Names(); len(names) > 0 {
				fmt.Fprintf(app.Out, "Profiles: %s\n", strings.Join(names, ", "))
			}
			if c.apiKey == "" {
				fmt.Fprintln(app.Out, "Key:      none (run hoxly login or set HOXLY_API_KEY)")
				return nil
			}
			fmt.Fprintf(app.Out, "Key:      %s, from %s\n", mask(c.apiKey), c.keySource)
			fmt.Fprintf(app.Out, "Base URL: %s\n", c.baseURL)
			me, err := app.me(cmd.Context(), c)
			if err != nil {
				return fmt.Errorf("the key did not work: %w", err)
			}
			if me.Venue.Name != "" {
				fmt.Fprintf(app.Out, "Business: %s\n", me.Venue.Name)
			}
			if me.Principal.Name != "" {
				fmt.Fprintf(app.Out, "Key name: %s\n", me.Principal.Name)
			}
			if me.Principal.Access != "" {
				fmt.Fprintf(app.Out, "Access:   %s\n", me.Principal.Access)
			}
			if me.Plan.Label != "" {
				fmt.Fprintf(app.Out, "Plan:     %s\n", me.Plan.Label)
			}
			if len(me.Scopes) > 0 {
				fmt.Fprintf(app.Out, "Scopes:   %s\n", strings.Join(me.Scopes, ", "))
			}
			return nil
		},
	}
}
