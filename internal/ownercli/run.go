package ownercli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

type selectedScope struct {
	Entity string `json:"entity"`
	Book   string `json:"book"`
	Stream string `json:"stream"`
}
type mutation struct {
	Profile string          `json:"profile"`
	Path    string          `json:"path"`
	Intent  string          `json:"intent"`
	Body    json.RawMessage `json:"body"`
	Subject string          `json:"subject"`
}

const Help = `jayburd [--profile production|sandbox] [--ipv4] COMMAND
  auth login --email EMAIL   Sign in with password and TOTP (hidden terminal prompts)
  auth logout                Remove this profile's local session
  auth status                Verify the current signed-in subject
  books                      List authorized books
  connections [scope flags]  List a book's bank connections
  use --entity ID --book ID --stream ID  Save a verified default source
  sync status [scope flags]  Read current publication generations and last completion
  sync category-backfill [--days 60] [--through YYYY-MM-DD] [scope flags]
  sync coverage [--days 60] [--through YYYY-MM-DD] [--verify-provider] [scope flags]
  sync request|pause [--request-id ID] [scope flags]
  sync renew|resume --authorize-for 7d [--request-id ID] [scope flags]
  sync renew|resume --until RFC3339 [--request-id ID] [scope flags]
  transfer authorize --source ID --workload-email EMAIL --workload-subject UID --until RFC3339 [--grant-id ID] [scope flags]
  transfer revoke --grant-id ID [scope flags]
Scope flags: --entity ID --book ID --stream ID. Defaults come from 'use'.
60 days is the history target, not the authorization lifetime. Resume preserves the cursor.
Source approval and queued work do not prove worker runtime activation or completed collection.
`

func scopePath(s selectedScope) string  { return "/v1/entities/" + s.Entity + "/books/" + s.Book }
func streamPath(s selectedScope) string { return scopePath(s) + "/connections/streams/" + s.Stream }
func validIdentifier(v string) bool {
	return identifier.MatchString(v) && v != "00000000-0000-0000-0000-000000000000"
}
func newRequestID() (string, error) {
	var b [16]byte
	if _, e := rand.Read(b[:]); e != nil {
		return "", ErrRequest
	}
	return hex.EncodeToString(b[:]), nil
}
func duration(s string) (time.Duration, error) {
	if s == "7d" {
		return 7 * 24 * time.Hour, nil
	}
	if s == "60d" {
		return 60 * 24 * time.Hour, nil
	}
	return time.ParseDuration(s)
}

// Run has no ambient credential input. Only explicit login prompts may obtain secrets.
func Run(ctx context.Context, args []string, out, diagnostics io.Writer, prompt func(string) (string, error)) error {
	top := flag.NewFlagSet("jayburd", flag.ContinueOnError)
	top.SetOutput(io.Discard)
	profile := top.String("profile", "production", "")
	state := top.String("state-dir", "", "")
	ipv4 := top.Bool("ipv4", false, "use IPv4 when the local IPv6 route fails")
	if top.Parse(args) != nil {
		return errors.New("invalid options; use jayburd help")
	}
	args = top.Args()
	if len(args) == 0 || args[0] == "help" {
		_, e := io.WriteString(out, Help)
		return e
	}
	c, e := New(*profile, *state)
	if e != nil {
		return e
	}
	if *ipv4 {
		c.http.Transport = ipv4Transport()
	}
	return runWithClient(ctx, c, args, out, diagnostics, prompt)
}

// runWithClient is shared by the executable and synthetic HTTP tests, never a production auth bypass.
func runWithClient(ctx context.Context, c *Client, args []string, out, diagnostics io.Writer, prompt func(string) (string, error)) error {
	printJSON := func(v any) error { enc := json.NewEncoder(out); enc.SetIndent("", "  "); return enc.Encode(v) }
	if len(args) == 0 {
		return ErrRequest
	}
	command := args[0]
	args = args[1:]
	if command == "auth" {
		if len(args) == 0 {
			return ErrRequest
		}
		action := args[0]
		args = args[1:]
		f := flag.NewFlagSet("auth", flag.ContinueOnError)
		f.SetOutput(io.Discard)
		email := f.String("email", "", "")
		if f.Parse(args) != nil || len(f.Args()) != 0 {
			return ErrRequest
		}
		switch action {
		case "login":
			if *email == "" || prompt == nil {
				return errors.New("auth login requires --email and an interactive terminal")
			}
			if e := c.Login(ctx, *email, prompt); e != nil {
				return e
			}
			return printJSON(map[string]any{"signed_in": true, "profile": c.profile})
		case "status":
			if *email != "" {
				return ErrRequest
			}
			if _, e := c.API(ctx, "GET", "/v1/workspace", "", nil); e != nil {
				return e
			}
			return printJSON(map[string]any{"signed_in": true, "profile": c.profile, "subject": c.subject})
		case "logout":
			if *email != "" {
				return ErrRequest
			}
			if e := c.Logout(); e != nil {
				return e
			}
			return printJSON(map[string]bool{"signed_out": true})
		default:
			return ErrRequest
		}
	}
	if command == "books" {
		if len(args) != 0 {
			return ErrRequest
		}
		b, e := c.API(ctx, "GET", "/v1/workspace", "", nil)
		if e != nil {
			return e
		}
		return printJSON(b)
	}
	if command == "transfer" {
		return c.transfer(ctx, args, out, diagnostics)
	}
	action := ""
	if command == "sync" {
		if len(args) == 0 {
			return ErrRequest
		}
		action = args[0]
		args = args[1:]
	}
	if command != "sync" && command != "use" && command != "connections" {
		return ErrRequest
	}
	var defaults selectedScope
	_ = c.readPrivate("scope", &defaults)
	f := flag.NewFlagSet("source", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	entity := f.String("entity", defaults.Entity, "")
	book := f.String("book", defaults.Book, "")
	stream := f.String("stream", defaults.Stream, "")
	key := f.String("request-id", "", "")
	authorizeFor := f.String("authorize-for", "", "")
	until := f.String("until", "", "")
	days := f.Int("days", 60, "")
	through := f.String("through", "", "")
	verifyProvider := f.Bool("verify-provider", false, "")
	if f.Parse(args) != nil || len(f.Args()) != 0 {
		return ErrRequest
	}
	s := selectedScope{*entity, *book, *stream}
	coverageOptions := false
	f.Visit(func(v *flag.Flag) {
		if v.Name == "days" || v.Name == "through" || v.Name == "verify-provider" {
			coverageOptions = true
		}
	})
	if coverageOptions && (command != "sync" || (action != "coverage" && action != "category-backfill")) {
		return ErrRequest
	}
	if !validIdentifier(s.Entity) || !validIdentifier(s.Book) || (command != "connections" && !validIdentifier(s.Stream)) {
		return errors.New("select a source with jayburd use, or supply scope flags")
	}
	if command == "connections" {
		if *key != "" || *authorizeFor != "" || *until != "" {
			return ErrRequest
		}
		b, e := c.API(ctx, "GET", scopePath(s)+"/connections", "", nil)
		if e != nil {
			return e
		}
		return printJSON(b)
	}
	if command == "sync" && (action == "coverage" || action == "category-backfill") {
		if *key != "" || *authorizeFor != "" || *until != "" || *days < 1 || *days > 90 {
			return ErrRequest
		}
		last := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -1)
		if *through != "" {
			var err error
			last, err = time.Parse("2006-01-02", *through)
			if err != nil || last.Format("2006-01-02") != *through || last.After(time.Now().UTC()) {
				return ErrRequest
			}
		}
		body, _ := json.Marshal(map[string]any{"start_date": last.AddDate(0, 0, -*days+1).Format("2006-01-02"), "end_date": last.Format("2006-01-02"), "verify_provider": *verifyProvider || action == "category-backfill"})
		result, err := c.API(ctx, "POST", streamPath(s)+"/"+action, "", body)
		if err != nil {
			return err
		}
		if action == "category-backfill" {
			if err := printJSON(result); err != nil {
				return err
			}
			var receipt struct {
				Profile       string `json:"profile"`
				InsertedCount *int   `json:"inserted_count"`
			}
			if json.Unmarshal(result, &receipt) != nil || receipt.Profile != "plaid-category-history-v1" || receipt.InsertedCount == nil || *receipt.InsertedCount < 0 {
				return errors.New("category backfill did not complete; see the response for status")
			}
			return nil
		}
		return printJSON(result)
	}
	if command == "use" || action == "status" {
		if *key != "" || *authorizeFor != "" || *until != "" {
			return ErrRequest
		}
		b, e := c.API(ctx, "GET", streamPath(s)+"/status", "", nil)
		if e != nil {
			return e
		}
		if command == "use" {
			if e = c.writePrivate("scope", s); e != nil {
				return e
			}
			return printJSON(map[string]any{"selected": s, "profile": c.profile})
		}
		return printJSON(b)
	}
	if action != "renew" && action != "resume" && action != "request" && action != "pause" {
		return ErrRequest
	}
	renewal := action == "renew" || action == "resume"
	if renewal && ((*authorizeFor == "") == (*until == "")) {
		return errors.New("supply exactly one of --authorize-for or --until")
	}
	if !renewal && (*authorizeFor != "" || *until != "") {
		return ErrRequest
	}
	if *key == "" {
		k, e := newRequestID()
		if e != nil {
			return e
		}
		*key = k
	}
	if !requestID.MatchString(*key) {
		return ErrRequest
	}
	path := streamPath(s) + "/operations"
	if renewal {
		path = streamPath(s) + "/renew-approval"
	}
	intent := action + ":" + *authorizeFor + ":" + *until
	name := "request-" + *key
	var plan mutation
	if _, e := os.Lstat(c.file(name)); e == nil {
		if c.readPrivate(name, &plan) != nil || plan.Profile != c.profile || plan.Path != path || plan.Intent != intent {
			return errors.New("request ID already belongs to different saved work")
		}
	} else if !os.IsNotExist(e) {
		return ErrSession
	} else {
		// Resolve pins exactly once and save the complete request before sending any mutation.
		status, e := c.API(ctx, "GET", streamPath(s)+"/status", "", nil)
		if e != nil {
			return e
		}
		var current struct {
			Item    string `json:"item_generation"`
			Binding string `json:"binding_revision"`
			Stream  string `json:"stream_revision"`
		}
		if json.Unmarshal(status, &current) != nil || current.Item == "" || current.Binding == "" || current.Stream == "" {
			return ErrRequest
		}
		body := map[string]any{"expected_item_generation": current.Item, "expected_binding_revision": current.Binding, "expected_stream_revision": current.Stream}
		if renewal {
			expiry := *until
			if *authorizeFor != "" {
				d, e := duration(*authorizeFor)
				if e != nil || d <= 0 || d > 60*24*time.Hour || c.profile == "sandbox" && d > 7*24*time.Hour {
					return errors.New("authorization must be positive and at most 60 days in Production (7 in Sandbox)")
				}
				expiry = time.Now().UTC().Add(d).Truncate(time.Second).Format(time.RFC3339)
			}
			t, e := time.Parse(time.RFC3339, expiry)
			if e != nil || t.UTC().Format(time.RFC3339) != expiry {
				return ErrRequest
			}
			body["expires_at"] = expiry
			body["resume"] = action == "resume"
		} else {
			body["action"] = action
		}
		b, e := json.Marshal(body)
		if e != nil {
			return ErrRequest
		}
		plan = mutation{c.profile, path, intent, b, c.subject}
		if plan, e = c.saveMutation(name, plan); e != nil {
			return e
		}
	}
	if _, e := c.access(ctx); e != nil {
		return e
	}
	if plan.Subject == "" || plan.Subject != c.subject {
		return errors.New("saved request belongs to a different signed-in owner")
	}
	b, e := c.API(ctx, "POST", plan.Path, *key, plan.Body)
	if e != nil {
		fmt.Fprintln(diagnostics, "Saved request; retry the same command with --request-id", *key)
		return e
	}
	return printJSON(map[string]any{"request_id": *key, "result": b, "collection_complete": false})
}

// saveMutation never overwrites another process's saved request after an uncertain outcome.
func (c *Client) saveMutation(name string, plan mutation) (mutation, error) {
	if c.privateDir() != nil {
		return mutation{}, ErrSession
	}
	b, e := json.Marshal(plan)
	if e != nil {
		return mutation{}, ErrRequest
	}
	f, e := os.CreateTemp(c.dir, ".request-")
	if e != nil {
		return mutation{}, ErrSession
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if f.Chmod(0600) != nil {
		f.Close()
		return mutation{}, ErrSession
	}
	if _, e = f.Write(b); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil || closeErr != nil {
		return mutation{}, ErrSession
	}
	if e = os.Link(tmp, c.file(name)); e != nil {
		if !os.IsExist(e) {
			return mutation{}, ErrSession
		}
		var saved mutation
		if c.readPrivate(name, &saved) != nil || saved.Profile != plan.Profile || saved.Path != plan.Path || saved.Intent != plan.Intent || saved.Subject != plan.Subject {
			return mutation{}, errors.New("request ID already belongs to different saved work")
		}
		return saved, nil
	}
	d, e := os.Open(c.dir)
	if e != nil {
		return mutation{}, ErrSession
	}
	defer d.Close()
	if d.Sync() != nil {
		return mutation{}, ErrSession
	}
	return plan, nil
}
