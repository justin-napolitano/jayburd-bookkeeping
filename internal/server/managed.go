package server

import (
	"context"
	"errors"
	"os"
	"time"

	firebase "firebase.google.com/go/v4"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/autopost"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/clouddb"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectionactivation"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectionlabels"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectiononboarding"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/collectionread"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/identity"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ledger"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/observer"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/transfer"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/workerruntime"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
)

// runtimeSafety rejects owner/operator/worker or table authority and requires installed
// reviewed entrypoints. It does not claim provider availability or production approval.
const runtimeSafety = `SELECT
 EXISTS(SELECT FROM pg_roles WHERE rolname=current_user AND rolcanlogin AND NOT rolsuper AND NOT rolbypassrls AND NOT rolcreatedb AND NOT rolcreaterole AND NOT rolreplication)
 AND pg_has_role(current_user,'bookkeeping_api','USAGE')
 AND NOT EXISTS(SELECT FROM pg_roles WHERE (rolsuper OR rolbypassrls OR rolcreatedb OR rolcreaterole OR rolreplication OR rolname IN ('bookkeeping_owner','bookkeeping_identity_operator','bookkeeping_webhook','bookkeeping_publisher','bookkeeping_observer','bookkeeping_sync','bookkeeping_verifier','cloudsqlsuperuser')) AND pg_has_role(current_user,oid,'MEMBER'))
 AND NOT has_database_privilege(current_user,current_database(),'CREATE')
 AND NOT EXISTS(SELECT FROM pg_namespace WHERE nspname IN ('public','ledger','reporting','reference','audit','integration','banking','deployment') AND has_schema_privilege(current_user,oid,'CREATE'))
 AND NOT EXISTS(SELECT FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname IN ('ledger','reference','audit','integration','banking','deployment') AND c.relkind IN ('r','p','v','m','S') AND has_table_privilege(current_user,c.oid,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER'))
 AND NOT has_function_privilege(current_user,'ledger.enroll_principal(text,text)','EXECUTE')
 AND to_regprocedure('ledger.register_command(uuid,text,uuid,text)') IS NOT NULL
 AND has_function_privilege(current_user,'ledger.register_command(uuid,text,uuid,text)','EXECUTE')
 AND to_regprocedure('ledger.pending_command(uuid)') IS NOT NULL
 AND to_regprocedure('ledger.clear_inaccessible_command(uuid,uuid,text)') IS NOT NULL
 AND has_function_privilege(current_user,'ledger.pending_command(uuid)','EXECUTE')
 AND has_function_privilege(current_user,'ledger.clear_inaccessible_command(uuid,uuid,text)','EXECUTE')
 AND to_regprocedure('ledger.transition_command(uuid,uuid,uuid,text,text)') IS NOT NULL
 AND has_function_privilege(current_user,'ledger.transition_command(uuid,uuid,uuid,text,text)','EXECUTE')
	AND to_regprocedure('integration.prepare_registration(uuid,uuid,uuid,uuid,text,uuid,text)') IS NOT NULL
	AND has_function_privilege(current_user,'integration.prepare_registration(uuid,uuid,uuid,uuid,text,uuid,text)','EXECUTE')
	AND to_regprocedure('integration.registration_options(uuid,uuid,uuid,uuid)') IS NOT NULL
	AND has_function_privilege(current_user,'integration.registration_options(uuid,uuid,uuid,uuid)','EXECUTE')
	AND to_regprocedure('integration.registration_account_start(uuid,uuid,date)') IS NOT NULL
	AND NOT has_function_privilege(current_user,'integration.registration_account_start(uuid,uuid,date)','EXECUTE')
 AND to_regprocedure('reporting.workspace(uuid)') IS NOT NULL
 AND has_function_privilege(current_user,'reporting.workspace(uuid)','EXECUTE')
 AND to_regprocedure('banking.list_sources(uuid,uuid,uuid)') IS NOT NULL
 AND has_function_privilege(current_user,'banking.list_sources(uuid,uuid,uuid)','EXECUTE')
 AND to_regprocedure('banking.sorted_review_page(uuid,uuid,uuid,text)') IS NOT NULL
 AND NOT has_function_privilege(current_user,'banking.sorted_review_page(uuid,uuid,uuid,text)','EXECUTE')
 AND to_regprocedure('banking.search_review_items(uuid,uuid,uuid,text)') IS NOT NULL
 AND has_function_privilege(current_user,'banking.search_review_items(uuid,uuid,uuid,text)','EXECUTE')
 AND to_regprocedure('banking.query_source_activity(uuid,uuid,uuid,text)') IS NOT NULL
 AND has_function_privilege(current_user,'banking.query_source_activity(uuid,uuid,uuid,text)','EXECUTE')
 AND to_regprocedure('banking.activity_facts(uuid,uuid,uuid)') IS NOT NULL
 AND NOT has_function_privilege(current_user,'banking.activity_facts(uuid,uuid,uuid)','EXECUTE')
 AND to_regprocedure('banking.list_review_items(uuid,uuid,uuid,text)') IS NOT NULL
 AND has_function_privilege(current_user,'banking.list_review_items(uuid,uuid,uuid,text)','EXECUTE')
 AND to_regprocedure('banking.get_review_item(uuid,uuid,uuid,uuid)') IS NOT NULL
 AND has_function_privilege(current_user,'banking.get_review_item(uuid,uuid,uuid,uuid)','EXECUTE')
 AND to_regprocedure('banking.review_categories(uuid,uuid,uuid,uuid)') IS NOT NULL
 AND has_function_privilege(current_user,'banking.review_categories(uuid,uuid,uuid,uuid)','EXECUTE')
 AND to_regprocedure('banking.create_review_draft(uuid,uuid,uuid,uuid,text,text)') IS NOT NULL
 AND has_function_privilege(current_user,'banking.create_review_draft(uuid,uuid,uuid,uuid,text,text)','EXECUTE')`

// runtimeReady checks current role privileges on each probe using a bounded query.
func runtimeReady(ctx context.Context, p *pgxpool.Pool) error {
	var safe bool
	if err := p.QueryRow(ctx, runtimeSafety).Scan(&safe); err != nil || !safe {
		return errors.New("dependencies unavailable")
	}
	return nil
}

// Managed constructs clients only when explicitly selected. The Admin SDK receives
// a metadata-only token source and an explicit project: no ADC/file discovery.
func Managed(ctx context.Context, c Config) (Dependencies, error) {
	if c.Mode != "managed" || c.Validate() != nil || forbiddenEnvironment(func(k string) bool { _, ok := os.LookupEnv(k); return ok }) {
		return Dependencies{}, errConfiguration
	}
	var cfg *pgxpool.Config
	var err error
	closeTransport := func() {}
	if c.DatabaseMode == "cloudsql" {
		if _, present := os.LookupEnv("JAYBURD_DATABASE_URL"); present {
			return Dependencies{}, errConfiguration
		}
		environment := c.ProviderEnvironment
		if environment == "" {
			environment = "sandbox"
		}
		cfg, closeTransport, err = clouddb.ConnectorForEnvironment(ctx, clouddb.Config{Instance: c.CloudSQLInstance, Component: "api"}, environment)
	} else {
		cfg, err = poolConfig(c.DatabaseURL)
	}
	if err != nil {
		return Dependencies{}, errConfiguration
	}
	start, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(start, cfg)
	if err != nil {
		closeTransport()
		return Dependencies{}, errors.New("dependencies unavailable")
	}
	closeAll := func() { pool.Close(); closeTransport() }
	fail := func() (Dependencies, error) {
		closeAll()
		return Dependencies{}, errors.New("dependencies unavailable")
	}
	if runtimeReady(start, pool) != nil {
		return fail()
	}
	if c.CollectionEnabled && collectionReady(start, pool) != nil {
		return fail()
	}
	if c.AutomaticCategories && automaticReady(start, pool) != nil {
		return fail()
	}
	if c.AutomaticAccountingEnabled && automaticAccountingReady(start, pool) != nil {
		return fail()
	}
	if onboardingEnabled(c) && onboardingReady(start, pool) != nil {
		return fail()
	}
	if c.TransferAudience != "" && transferReady(start, pool) != nil {
		return fail()
	}
	svc := &ledger.Service{DB: pool}
	app, err := firebase.NewApp(start, &firebase.Config{ProjectID: c.Project}, option.WithTokenSource(google.ComputeTokenSource("default", "https://www.googleapis.com/auth/cloud-platform")))
	if err != nil {
		return fail()
	}
	client, err := app.Auth(start)
	if err != nil {
		return fail()
	}
	auth, err := identity.New(client, c.Project, svc)
	if err != nil {
		return fail()
	}
	d := Dependencies{Auth: auth, Operations: svc, Ready: func(ctx context.Context) error {
		if err := runtimeReady(ctx, pool); err != nil {
			return err
		}
		if c.TransferAudience != "" {
			if err := transferReady(ctx, pool); err != nil {
				return err
			}
		}
		if c.CollectionEnabled {
			if err := collectionReady(ctx, pool); err != nil {
				return err
			}
		}
		if c.AutomaticCategories {
			if err := automaticReady(ctx, pool); err != nil {
				return err
			}
		}
		if c.AutomaticAccountingEnabled {
			if err := automaticAccountingReady(ctx, pool); err != nil {
				return err
			}
		}
		if onboardingEnabled(c) {
			return onboardingReady(ctx, pool)
		}
		return nil
	}, Close: closeAll}
	if c.TransferAudience != "" {
		transport := workerruntime.DirectTransport()
		verifier, err := observer.NewGoogleTokenVerifier(transport)
		if err != nil {
			transport.CloseIdleConnections()
			return fail()
		}
		d.Transfer, err = transfer.Handler(auth, verifier, c.TransferAudience, &transfer.Service{DB: pool})
		if err != nil {
			transport.CloseIdleConnections()
			return fail()
		}
		d.Close = func() { transport.CloseIdleConnections(); closeAll() }
	}
	if c.CollectionEnabled {
		d.Collection = &collectionread.Service{DB: pool}
		d.Labels = &collectionlabels.Service{DB: pool, Rules: collectionlabels.RuleProcessor{}, AutomaticCategories: c.AutomaticCategories}
	}
	if c.AutomaticCategories {
		d.Automation = &collectionlabels.AutomationService{DB: pool}
		d.Automatic = &collectionlabels.AutomaticService{DB: pool}
	}
	if c.AutomaticAccountingEnabled {
		accounting := &autopost.Service{DB: pool}
		d.Accounting = accounting
		if c.AutomaticSourcePosting {
			d.SourcePosting = accounting
		}
	}
	if onboardingEnabled(c) {
		d.Onboarding = &collectiononboarding.Service{DB: pool}
	}
	if c.CollectionActivationPlanFile != "" {
		plan, err := collectionactivation.Load(c.CollectionActivationPlanFile, time.Now())
		if err != nil {
			return fail()
		}
		d.Activation, err = collectionactivation.NewService(pool, plan)
		if err != nil {
			return fail()
		}
	}
	return d, nil
}

// transferReady requires the exact narrow functions before the optional API is mounted.
func transferReady(ctx context.Context, pool *pgxpool.Pool) error {
	var ready bool
	err := pool.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM unnest(ARRAY[
 'banking.authorize_transfer(uuid,uuid,uuid,text)','banking.revoke_transfer(uuid,uuid,uuid,uuid)',
 'banking.query_transfer(text,text,uuid,uuid,text)']) f(signature)
 WHERE to_regprocedure(f.signature) IS NULL OR NOT has_function_privilege(current_user,to_regprocedure(f.signature),'EXECUTE'))`).Scan(&ready)
	if err != nil || !ready {
		return errors.New("dependencies unavailable")
	}
	return nil
}

// automaticAccountingReady requires the reviewed narrow entrypoints after ordinary role/table safety checks.
func automaticAccountingReady(ctx context.Context, pool *pgxpool.Pool) error {
	var safe bool
	err := pool.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM unnest(ARRAY[
 'banking.get_automatic_accounting(uuid,uuid,uuid)',
 'banking.set_automatic_accounting(uuid,uuid,uuid,text)',
 'banking.automatic_accounting_status(uuid,uuid,uuid)',
 'banking.automatic_accounting_work()',
 'banking.prepare_automatic_accounting(uuid,uuid,uuid)',
 'banking.execute_automatic_accounting(uuid,uuid,uuid,uuid)',
 'banking.observe_automatic_accounting(uuid,uuid,uuid,uuid)'
 ]) AS f(signature) WHERE to_regprocedure(f.signature) IS NULL
 OR NOT has_function_privilege(current_user,to_regprocedure(f.signature),'EXECUTE'))
 AND NOT EXISTS(SELECT FROM unnest(ARRAY[
 'banking.automatic_accounting_error(text)',
 'banking.automatic_accounting_guard()',
 'banking.automatic_accounting_authorize(uuid,uuid,uuid,boolean)',
 'banking.automatic_accounting_source(uuid,uuid,uuid,uuid)',
 'banking.automatic_accounting_sources(uuid,uuid,uuid,jsonb)',
 'banking.automatic_accounting_policy_wire(uuid,uuid)',
 'banking.automatic_accounting_inputs(uuid,uuid,uuid,bigint)',
 'banking.automatic_accounting_visible(uuid,uuid,uuid,banking.automatic_accounting_operation)',
 'banking.render_automatic_accounting_operation(banking.automatic_accounting_operation)',
 'banking.create_source_draft(uuid,uuid,uuid,uuid,text,text,uuid)',
 'banking.authorize_source_post_core(uuid,uuid,uuid,jsonb,uuid)',
 'banking.commit_source_post(uuid,uuid,uuid,uuid,uuid,uuid,jsonb)'
 ]) AS f(signature) WHERE to_regprocedure(f.signature) IS NULL
 OR has_function_privilege(current_user,to_regprocedure(f.signature),'EXECUTE'))`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("dependencies unavailable")
	}
	return nil
}

// automaticReady requires only the six reviewed API functions; runtimeSafety still denies tables/owner roles.
func automaticReady(ctx context.Context, pool *pgxpool.Pool) error {
	var safe bool
	err := pool.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM unnest(ARRAY[
 'banking.get_collection_automation(uuid,uuid)',
 'banking.set_collection_automation(uuid,uuid,text)',
 'banking.collection_automation_work()',
 'banking.collection_automation_context(uuid,uuid)',
 'banking.prepare_collection_automatic_run(uuid,uuid,text,text)',
 'banking.execute_collection_automatic_run(uuid,uuid,uuid)'
 ]) AS f(signature) WHERE to_regprocedure(f.signature) IS NULL
 OR NOT has_function_privilege(current_user,to_regprocedure(f.signature),'EXECUTE'))`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("dependencies unavailable")
	}
	return nil
}

// collectionReady requires matching source and label functions only on explicit activation.
// The base runtime safety query separately denies table, operator and schema authority.
func collectionReady(ctx context.Context, pool *pgxpool.Pool) error {
	var safe bool
	err := pool.QueryRow(ctx, `SELECT
	 to_regprocedure('banking.get_collection_workspace(uuid)') IS NOT NULL
	 AND to_regprocedure('banking.list_collection_sources(uuid,uuid,text)') IS NOT NULL
	 AND to_regprocedure('banking.query_collection_observations(uuid,uuid,text)') IS NOT NULL
	 AND has_function_privilege(current_user,'banking.get_collection_workspace(uuid)','EXECUTE')
	 AND has_function_privilege(current_user,'banking.list_collection_sources(uuid,uuid,text)','EXECUTE')
	 AND has_function_privilege(current_user,'banking.query_collection_observations(uuid,uuid,text)','EXECUTE')
	 AND NOT EXISTS(SELECT FROM unnest(ARRAY[
	 'banking.get_collection_taxonomy(uuid,uuid)',
	 'banking.query_collection_review(uuid,uuid,text)',
	 'banking.preview_collection_labels(uuid,uuid,text)',
	 'banking.prepare_collection_label_command(uuid,uuid,text)',
	 'banking.pending_collection_label_command(uuid,uuid)',
	 'banking.transition_collection_label_command(uuid,uuid,uuid,text,text)',
 'banking.get_collection_taxonomy_v2(uuid,uuid)',
 'banking.query_collection_review_v2(uuid,uuid,text)',
 'banking.preview_collection_labels_v2(uuid,uuid,text)',
 'banking.prepare_collection_label_command_v2(uuid,uuid,text)',
 'banking.pending_collection_label_command_v2(uuid,uuid)',
 'banking.transition_collection_label_command_v2(uuid,uuid,uuid,text,text)',
 'banking.collection_recovery_status(uuid)',
 'banking.clear_collection_recovery(uuid,text)'
	 ,'banking.get_collection_taxonomy_v3(uuid,uuid)'
	 ,'banking.query_collection_review_v3(uuid,uuid,text)'
	 ,'banking.get_collection_detail(uuid,uuid,text)'
 ,'banking.preview_collection_labels_v3(uuid,uuid,text)'
 ,'banking.prepare_collection_label_command_v3(uuid,uuid,text)'
 ,'banking.pending_collection_label_command_v3(uuid,uuid)'
 ,'banking.transition_collection_label_command_v3(uuid,uuid,uuid,text,text)'
 ,'banking.collection_rule_context(uuid,uuid,text,boolean)'
 ,'banking.publish_collection_rule_preview(uuid,uuid,text,text)'
	 ]) AS f(signature) WHERE to_regprocedure(f.signature) IS NULL
	 OR NOT has_function_privilege(current_user,to_regprocedure(f.signature),'EXECUTE'))
	 AND NOT has_function_privilege(current_user,'banking.provision_collection_owner(uuid,text,text)','EXECUTE')`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("dependencies unavailable")
	}
	return nil
}

// onboardingReady requires the exact narrow entrypoints while retaining no general owner capability.
func onboardingReady(ctx context.Context, pool *pgxpool.Pool) error {
	var safe bool
	err := pool.QueryRow(ctx, `SELECT
 NOT EXISTS(SELECT FROM unnest(ARRAY[
 'banking.get_collection_onboarding(uuid)',
 'banking.preview_collection_onboarding(uuid,text)',
 'banking.prepare_collection_onboarding(uuid,text)',
 'banking.pending_collection_onboarding(uuid)',
 'banking.transition_collection_onboarding(uuid,uuid,text,text)',
 'banking.clear_collection_onboarding(uuid,text)'
 ]) AS f(signature) WHERE to_regprocedure(f.signature) IS NULL
 OR NOT has_function_privilege(current_user,to_regprocedure(f.signature),'EXECUTE'))
 AND NOT has_function_privilege(current_user,'banking.provision_collection_owner(uuid,text,text)','EXECUTE')
 AND NOT pg_has_role(current_user,'bookkeeping_owner','MEMBER')`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("dependencies unavailable")
	}
	return nil
}
