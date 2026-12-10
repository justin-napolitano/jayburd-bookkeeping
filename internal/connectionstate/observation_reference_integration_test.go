//go:build integration

package connectionstate

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/justin-napolitano/jayburd-bookkeeping/db/migrations"
	"io/fs"
	"strings"
	"testing"
)

// TestObservationUSDRollover retains dated reference identity without authorizing accounting recognition.
func TestObservationUSDRollover(t *testing.T) {
	const anchor = "7ecf239a-85c5-4320-adb8-8b416877c417"
	const next = "9b1ca154-0406-45dc-b80f-d7e394219532"
	const source = "SIX-list-one:2026-09-17:sha256:33139b438657d1cee116ba737807ea71d19d6de4b90f799a09c56f0cc6a1b0ff"
	for _, scenario := range []string{"valid", "missing_anchor", "changed_anchor", "occupied_id", "overlap"} {
		t.Run(scenario, func(t *testing.T) {
			db := "obsref_" + strings.ReplaceAll(strings.ToLower(t.Name()), "/", "_")
			root := connect(t, "postgres", "postgres")
			defer root.Close(context.Background())
			exec(t, root, "CREATE DATABASE "+pgx.Identifier{db}.Sanitize()+" TEMPLATE connection_template")
			c := connect(t, db, "postgres")
			defer c.Close(context.Background())
			if scenario != "missing_anchor" {
				minor := 2
				if scenario == "changed_anchor" {
					minor = 3
				}
				exec(t, c, "INSERT INTO reference.currency VALUES($1,'USD','840',$2,'2026-09-17','2027-01-01',$3)", anchor, minor, source)
			}
			if scenario == "occupied_id" {
				exec(t, c, "INSERT INTO reference.currency VALUES($1,'EUR','978',2,'2027-01-01','2027-02-09','fictional')", next)
			}
			if scenario == "overlap" {
				exec(t, c, "INSERT INTO reference.currency VALUES('00000000-0000-4000-8000-000000000099','USD','840',2,'2027-01-02','2027-01-03','fictional')")
			}
			_, err := invoke(t, db, "synthetic_operator", "SELECT reference.install_observation_usd()::text")
			if scenario != "valid" {
				code := "P2804"
				if scenario == "overlap" {
					code = "P0001"
				}
				renewalCode(t, err, code)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			call(t, db, "synthetic_operator", "SELECT reference.install_observation_usd()::text")
			if value(t, c, "SELECT count(*)::text FROM reference.currency") != "2" || value(t, c, "SELECT valid_to::text||':'||source_release FROM reference.currency WHERE currency_version_id=$1", anchor) != "2027-01-01:"+source {
				t.Fatal("existing reference changed or replay duplicated")
			}
			for _, tc := range []struct {
				date, id, amount string
				valid            bool
			}{{"2026-12-31", anchor, "1.01", true}, {"2027-01-01", next, "1.01", true}, {"2027-02-08", next, "1.01", true}, {"2027-01-01", anchor, "1.01", false}, {"2026-12-31", next, "1.01", false}, {"2027-02-09", next, "1.01", false}, {"2027-01-01", next, "1.001", false}} {
				v := map[string]any{"account_id": "Account-A", "transaction_id": "Txn-A", "pending": false, "pending_transaction_id": nil, "date": tc.date, "authorized_date": nil, "datetime": nil, "authorized_datetime": nil, "iso_currency_code": "USD", "currency_version_id": tc.id, "amount_lexeme": tc.amount, "amount": tc.amount, "direction": "outflow", "eligible_for_review": true, "name": "Fictional rollover", "merchant_name": nil, "original_description": nil}
				_, err = invoke(t, db, "synthetic_operator", "SELECT integration.sync_row($1::jsonb,'Account-A',$2,false)::text", raw(v), anchor)
				if (err == nil) != tc.valid {
					t.Fatal("dated currency boundary or precision changed", tc.date, err)
				}
			}
			for _, login := range []string{"synthetic_runtime", "synthetic_sync"} {
				_, err = invoke(t, db, login, "SELECT reference.install_observation_usd()::text")
				renewalCode(t, err, "42501")
			}
			// This runner creates API/sync logins; audit the publisher group's effective ACL directly.
			if value(t, c, "SELECT has_function_privilege('bookkeeping_publisher','reference.install_observation_usd()','EXECUTE')::text") != "false" {
				t.Fatal("publisher can install reference metadata")
			}
			if value(t, c, "SELECT count(*)::text FROM ledger.journal_entry") != "0" || value(t, c, "SELECT count(*)::text FROM ledger.book_policy") != "0" {
				t.Fatal("reference installation authorized posting")
			}
		})
	}
}

// TestObservationProductionReferenceMigration proves automatic exact-target installation and atomic downgrade refusal.
func TestObservationProductionReferenceMigration(t *testing.T) {
	root := connect(t, "postgres", "postgres")
	defer root.Close(context.Background())
	exec(t, root, "CREATE DATABASE bookkeeping_prod TEMPLATE connection_template")
	c := connect(t, "bookkeeping_prod", "postgres")
	defer c.Close(context.Background())
	down, err := fs.ReadFile(migrations.Files, "000053_observation_run.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, err := fs.ReadFile(migrations.Files, "000053_observation_run.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(t, c, string(down))
	exec(t, c, "INSERT INTO reference.currency VALUES('7ecf239a-85c5-4320-adb8-8b416877c417','USD','840',2,'2026-09-17','2027-01-01','SIX-list-one:2026-09-17:sha256:33139b438657d1cee116ba737807ea71d19d6de4b90f799a09c56f0cc6a1b0ff')")
	exec(t, c, string(up))
	if value(t, c, "SELECT count(*)::text FROM reference.currency") != "2" || value(t, c, "SELECT valid_from::text||':'||valid_to::text FROM reference.currency WHERE currency_version_id='9b1ca154-0406-45dc-b80f-d7e394219532'") != "2027-01-01:2027-02-09" {
		t.Fatal("managed reference continuation absent")
	}
	_, err = c.Exec(context.Background(), string(down))
	renewalCode(t, err, "P2804")
	exec(t, c, "ROLLBACK")
	if value(t, c, "SELECT (to_regprocedure('integration.observation_health(uuid,uuid)') IS NOT NULL)::text") != "true" {
		t.Fatal("rejected downgrade partially removed runtime functions")
	}
}
