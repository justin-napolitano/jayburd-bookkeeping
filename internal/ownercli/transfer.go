package ownercli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"time"
)

// transfer authorizes/revokes through normal owner HTTPS auth and saves the exact grant before transmission.
func (c *Client) transfer(ctx context.Context, args []string, out, diagnostics io.Writer) error {
	if len(args) == 0 || args[0] != "authorize" && args[0] != "revoke" {
		return ErrRequest
	}
	action := args[0]
	var defaults selectedScope
	_ = c.readPrivate("scope", &defaults)
	f := flag.NewFlagSet("transfer", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	e := f.String("entity", defaults.Entity, "")
	b := f.String("book", defaults.Book, "")
	s := f.String("source", "", "")
	id := f.String("grant-id", "", "")
	email := f.String("workload-email", "", "")
	subject := f.String("workload-subject", "", "")
	until := f.String("until", "", "")
	if f.Parse(args[1:]) != nil || len(f.Args()) != 0 || !validIdentifier(*e) || !validIdentifier(*b) {
		return ErrRequest
	}
	if *id == "" && action == "authorize" {
		r, err := newRequestID()
		if err != nil {
			return err
		}
		*id = r[:8] + "-" + r[8:12] + "-" + r[12:16] + "-" + r[16:20] + "-" + r[20:]
	}
	if !validIdentifier(*id) {
		return ErrRequest
	}
	path := "/v1/entities/" + *e + "/books/" + *b + "/transaction-transfers/grants"
	body := json.RawMessage(`{}`)
	if action == "authorize" {
		expiry, err := time.Parse(time.RFC3339, *until)
		if err != nil || expiry.UTC().Format(time.RFC3339) != *until || !validIdentifier(*s) || !regexp.MustCompile(`^[0-9]{10,30}$`).MatchString(*subject) || !regexp.MustCompile(`^[a-z][a-z0-9-]{4,62}@[a-z][a-z0-9-]{4,62}\.iam\.gserviceaccount\.com$`).MatchString(*email) {
			return ErrRequest
		}
		body, _ = json.Marshal(map[string]string{"grant_id": *id, "source_account_id": *s, "workload_subject": *subject, "workload_email": *email, "expires_at": *until})
	} else {
		if *s != "" || *email != "" || *subject != "" || *until != "" {
			return ErrRequest
		}
		path += "/" + *id + "/revoke"
	}
	if _, err := c.access(ctx); err != nil {
		return err
	}
	plan := mutation{c.profile, path, action, body, c.subject}
	name := "transfer-" + action + "-" + *id
	if _, err := os.Lstat(c.file(name)); err == nil {
		var saved mutation
		if c.readPrivate(name, &saved) != nil || saved.Profile != plan.Profile || saved.Path != path || saved.Intent != action || saved.Subject != c.subject || string(saved.Body) != string(body) {
			return ErrRequest
		}
		plan = saved
	} else if !os.IsNotExist(err) {
		return ErrSession
	} else {
		var err error
		plan, err = c.saveMutation(name, plan)
		if err != nil {
			return err
		}
		if plan.Subject != c.subject || plan.Path != path || string(plan.Body) != string(body) {
			return ErrRequest
		}
	}
	result, err := c.API(ctx, "POST", path, "", plan.Body)
	if err != nil {
		fmt.Fprintln(diagnostics, "Saved transfer grant; retry the same command with --grant-id", *id)
		return err
	}
	return json.NewEncoder(out).Encode(result)
}
