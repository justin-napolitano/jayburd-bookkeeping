<!-- stage-runbook: true -->
# CLI network recovery — 519

## Status and boundary

Owner login fails before password entry on December10UTC. Branch fix/519-cli-ipv4
under519/516; no session/credential inspection, cloud/provider mutation or SQL.

## Stage ledger

| Stage | Evidence |
| --- | --- |
| Reproduction | Default Go HTTPS connection to public auth-config fails on IPv6 with socket not connected; identical IPv4 probe returns200/valid configuration |
| Decision | Explicit --ipv4 before command; retain default dual-stack behavior otherwise. No automatic replay of credential POSTs or mutations |
| Implementation | Clone default HTTP transport and select tcp4 only; distinct fixed pre-password setup error |
| Verification | Synthetic TLS/login race tests and make check/test/build PASS; rebuilt native CLI with --ipv4 reaches Password prompt against public Production configuration, stopped before input |

## Current evidence

Selected Go documentation reviewed December10,2026:
[DialContext](https://pkg.go.dev/net#Dialer.DialContext) and
[Transport.Clone](https://pkg.go.dev/net/http#Transport.Clone). Selected API
sections only, not a complete networking/security review. tcp4 selects IPv4;
cloning retains default proxy/TLS policy. The observed route failure is local
evidence, not a claim that all IPv6 networks fail. Explicit per-command selection
avoids permanently restricting healthy networks or retrying authenticated writes.
No financial message, schema or financial-contract semantics change.

## Remaining work

Owner terminal login with --ipv4. The tool sandbox's direct executable call
could not connect; the approved Bash execution reached Password successfully.
No password, authenticator code or authenticated provider call was supplied.
Actual source
selection/approval, separate finite runtime activation and acquisition acceptance
remain516 work. No bank data has been collected by this fix.

## PR handoff

Refs519/516; Portfolio Tasks personal-infra22. CLI-only change, no server deploy
or migration required. Password prompt is transport proof, not successful login.
