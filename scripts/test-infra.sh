#!/usr/bin/env bash
# Validate only a clean synthetic copy; never load owner backend, variable or credential files.
set -euo pipefail
cd "$(dirname "$0")/.."
terraform_bin=$(command -v terraform)
test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT
# Optional bounded targets avoid repeating unrelated foundation checks during a scoped change.
targets=("$@")
if [[ ${#targets[@]} == 0 ]]; then
  targets=(production-promotion production-observation production-acquisition production-runtime production-delivery shared-production-foundation production-foundation foundation application migration runtime identity workers worker-runtime delivery database-probe webhook-bootstrap webhook-runtime webhook-delivery sandbox-verifier)
fi
for target in "${targets[@]}"; do
case "$target" in
  production-promotion|production-observation|production-acquisition|production-runtime|production-delivery|shared-production-foundation|production-foundation|foundation|application|migration|runtime|identity|workers|worker-runtime|delivery|database-probe|webhook-bootstrap|webhook-runtime|webhook-delivery|sandbox-verifier) ;;
  *) echo 'BLOCKED: unknown synthetic infrastructure target' >&2; exit 1 ;;
esac
mkdir -p "$test_root/$target/tests"
for name in versions.tf variables.tf main.tf outputs.tf .terraform.lock.hcl; do
  cp "infra/gcp/$target/$name" "$test_root/$target/$name"
done
if [[ "$target" == shared-production-foundation ]]; then cp "infra/gcp/$target/resources.tf" "$test_root/$target/resources.tf"; fi
cp "infra/gcp/$target/tests/$target.tftest.hcl" "$test_root/$target/tests/"
# Empty CLI configuration and clean environment prevent ambient credentials/config injection.
: > "$test_root/terraform.rc"
run_terraform() {
  env -i PATH="$PATH" TF_IN_AUTOMATION=1 CHECKPOINT_DISABLE=1 \
    TF_CLI_CONFIG_FILE="$test_root/terraform.rc" \
    "$terraform_bin" -chdir="$test_root/$target" "$@"
}
run_terraform fmt -check -recursive
run_terraform init -backend=false -input=false -lockfile=readonly
run_terraform validate -no-color
run_terraform test -no-color -filter="tests/$target.tftest.hcl"
done
