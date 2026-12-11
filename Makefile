.PHONY: check test build backlog packet issue-drafts migration-create migration-seal migration-check migration-test ledger-test web-check web-test web-build web-browser app-integration automatic-categorization-test automatic-categorization-browser automatic-accounting-test automatic-accounting-browser

check:
	go run ./cmd/project check
	go run ./cmd/migrate -action=verify
	bash scripts/migrate.sh check
	bash scripts/check-stage-runbook.sh --validate
	go vet ./...
	git diff --check

automatic-categorization-test:
	bash scripts/test-automatic-categorization.sh

# Restricted synthetic PostgreSQL proves financial effects separately from analytic categories.
automatic-accounting-test:
	bash scripts/test-automatic-accounting.sh

automatic-accounting-browser:
	bash scripts/test-app-integration.sh --accounting

automatic-categorization-browser:
	bash scripts/test-app-integration.sh --automatic

test:
	node --test scripts/production-release-candidate.test.mjs scripts/production-build-proof.test.mjs scripts/production-image-build.test.mjs scripts/shared-production-foundation.test.mjs scripts/automatic-synthetic-release.test.mjs scripts/automatic-synthetic-smoke.test.mjs scripts/check-dev-transport.test.mjs
	go test -race ./...
	bash scripts/test-migration-files.sh

.PHONY: cli
.PHONY: analytics-transfer-test
analytics-transfer-test:
	bash scripts/test-analytics-transfer.sh

cli:
	go build -trimpath -o bin/jayburd ./cmd/jayburd

build:
	go build -trimpath -o bin/jayburd ./cmd/jayburd
	go build -trimpath -o bin/project ./cmd/project
	go build -trimpath -o bin/corpus ./cmd/corpus
	go build -trimpath -o bin/api ./cmd/api
	go build -trimpath -o bin/migrate ./cmd/migrate
	go build -trimpath -o bin/worker ./cmd/worker
	go build -trimpath -o bin/webhook ./cmd/webhook
	go build -trimpath -o bin/deliver ./cmd/deliver
	go build -trimpath -o bin/credential-check ./cmd/credential-check
	go build -trimpath -o bin/sandbox-qualify ./cmd/sandbox-qualify
	go build -trimpath -o bin/sandbox-probe ./cmd/sandbox-probe
	go build -trimpath -o bin/sandbox-verify ./cmd/sandbox-verify
	go build -trimpath -o bin/sandbox-webhook ./cmd/sandbox-webhook
	go build -trimpath -o bin/sandbox-identity-map ./cmd/sandbox-identity-map
	go build -trimpath -o bin/sandbox-identity-readback ./cmd/sandbox-identity-readback
	go build -trimpath -o bin/database-probe ./cmd/database-probe

web-check:
	npm --prefix web run api:check
	npm --prefix web run check

web-test:
	npm --prefix web test

web-build:
	npm --prefix web run build

web-browser:
	npm --prefix web run test:browser

app-integration:
	bash scripts/test-app-integration.sh

.PHONY: demo demo-test
demo:
	bash scripts/test-app-integration.sh --demo

demo-test:
	bash scripts/test-app-integration.sh --demo-test

backlog:
	go run ./cmd/project backlog

packet:
	go run ./cmd/project packet $(ID)

issue-drafts:
	go run ./cmd/project drafts

migration-create:
	bash scripts/migrate.sh create "$(NAME)"

migration-seal:
	bash scripts/migrate.sh seal

migration-check:
	bash scripts/migrate.sh check

migration-test:
	bash scripts/migrate.sh test
	bash scripts/test-production-bootstrap.sh
	bash scripts/test-shared-production-bootstrap.sh

ledger-test:
	bash scripts/test-ledger.sh

.PHONY: infra-test
infra-test:
	bash scripts/test-infra.sh

.PHONY: cloud-sql-test
cloud-sql-test:
	bash scripts/test-cloud-sql.sh

.PHONY: release-test
release-test:
	node --test scripts/verify-promotion.test.mjs
	node --test scripts/sandbox-release.test.mjs scripts/release-manifest.test.mjs scripts/deployment-smoke.test.mjs scripts/migration-receipt.test.mjs scripts/database-probe-receipt.test.mjs
	bash scripts/test-deploy-dev.sh
	node --test scripts/worker-release-manifest.test.mjs scripts/worker-deployment-receipt.test.mjs
	node --test scripts/webhook-release.test.mjs scripts/webhook-rollout.test.mjs
	bash scripts/test-deploy-workers.sh
	node --test scripts/verifier-platform.test.mjs
	bash scripts/test-apply-sandbox-verifier.sh

.PHONY: identity-rehearsal identity-rehearsal-test
identity-rehearsal:
	npm --prefix web run rehearsal:build
	node scripts/identity-rehearsal-server.mjs

identity-rehearsal-test:
	node --test scripts/identity-rehearsal-server.test.mjs
	npm --prefix web run rehearsal:test

.PHONY: observer-test
observer-test:
	bash scripts/test-observer.sh

.PHONY: source-registry-test
source-registry-test:
	bash scripts/test-source-registry.sh

.PHONY: private-registry-test
private-registry-test:
	bash scripts/test-private-registry.sh

.PHONY: collection-labels-test tags-recovery-test labels-integration
collection-labels-test:
	bash scripts/test-collection-labels.sh
labels-integration:
	bash scripts/test-app-integration.sh --labels

tags-recovery-test:
	bash scripts/test-tags-recovery.sh

.PHONY: collection-query-test private-activation-test collection-rules-test collection-onboarding-test onboarding-integration
collection-onboarding-test:
	bash scripts/test-collection-onboarding.sh
onboarding-integration:
	bash scripts/test-app-integration.sh --onboarding
collection-query-test:
	bash scripts/test-collection-query.sh
private-activation-test:
	bash scripts/test-private-activation.sh
collection-rules-test:
	bash scripts/test-collection-rules.sh

.PHONY: import-service-test
import-service-test:
	bash scripts/test-import-service.sh

.PHONY: sync-state-test
sync-state-test:
	bash scripts/test-sync-state.sh

.PHONY: connection-state-test acquisition-test
connection-state-test:
	bash scripts/test-connection-state.sh

acquisition-test:
	bash scripts/test-acquisition.sh

.PHONY: connection-service-test
connection-service-test:
	bash scripts/test-connection-service.sh

.PHONY: provider-flow-test
provider-flow-test:
	bash scripts/test-provider-flow.sh

.PHONY: connection-browser-test
connection-browser-test:
	bash scripts/test-app-integration.sh --connections

.PHONY: connection-ops-test webhook-test
connection-ops-test:
	bash scripts/test-connection-ops.sh

webhook-test:
	bash scripts/test-webhook.sh

.PHONY: sync-dispatch-test
sync-dispatch-test:
	bash scripts/test-sync-dispatch.sh

.PHONY: worker-bootstrap-test sandbox-qualification-test
worker-bootstrap-test:
	bash scripts/test-worker-bootstrap.sh

.PHONY: webhook-bootstrap-test
webhook-bootstrap-test:
	bash scripts/test-webhook-bootstrap.sh

.PHONY: production-webhook-bootstrap-test
production-webhook-bootstrap-test:
	bash scripts/test-production-webhook-bootstrap.sh

sandbox-qualification-test:
	bash scripts/test-sandbox-qualification.sh

.PHONY: sandbox-bootstrap-test
sandbox-bootstrap-test:
	bash scripts/test-sandbox-bootstrap.sh
	bash scripts/test-show-worker-binding.sh

.PHONY: production-book-bootstrap-test
production-book-bootstrap-test:
	bash scripts/test-production-book-bootstrap.sh

.PHONY: sandbox-verification-test
sandbox-verification-test:
	bash scripts/test-sandbox-verification.sh

.PHONY: verifier-bootstrap-test
verifier-bootstrap-test:
	bash scripts/test-verifier-bootstrap.sh

.PHONY: production-journey-test
production-journey-test:
	bash scripts/test-app-integration.sh --production
