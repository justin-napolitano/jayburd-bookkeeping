# Image dependency patch sources — 2026-11-07

## IS03 — CLI deployment dependency gate, 2026-12-09

PR520 at `042ed84` passed hosted frontend build/browser checks but Seed run
48422473025 failed its unchanged npm high-severity audit. The matching tracked
`web/package-lock.json` SHA256 was
`2c72240247f65ae1cffc15d689d0b72179b94c0b057e635bde8506d411e63b17`.
It locked direct runtime Next16.4.2, runtime Firebase → faye-websocket →
websocket-driver0.7.5, and development jsdom → ws8.22.0. These are installed
dependency findings; application exploitability was not established.

Selected advisory affected/patched tables and descriptions reviewed December9:

- [GHSA-pc58-hwjq-p385](https://github.com/advisories/GHSA-pc58-hwjq-p385):
  Next versions through16.4.4 affected;16.4.5 patched. The scanner also listed
  mfr8-8qww-v76h, vc7v-qv4w-wrv8, 7qx7-33qx-rqx2, f3mh-rxg3-f5g2,
  rhh4-g77r-r9qj and vvgp-ww4w-46vf; their full descriptions were not reviewed.
- [GHSA-mxfr-rg9v-vp3c](https://github.com/advisories/GHSA-mxfr-rg9v-vp3c):
  websocket-driver before0.8.3 affected;0.8.3 patched. Its parent allows this
  version without a manifest override. Other grouped driver advisories remain
  scanner evidence rather than a separate exploit review.
- [GHSA-37g9-w4hg-h9qr](https://github.com/advisories/GHSA-37g9-w4hg-h9qr):
  ws8 before8.23.0 affected; select8.23.2 within jsdom's existing range.

Decision: patch direct Next to16.4.5 and refresh the two affected transitive
packages within parent ranges. Next native/env packages follow its exact patch;
driver's websocket-extensions dependency follows its new compatible manifest.
Reject the broader Next16.5 minor suggestion and any audit suppression.
The owner's deployment request covers required release-blocker repairs; it does
not accept residual vulnerabilities or waive the gate. No financial/API/ISO
contract changes. Acceptance is fresh locked installation/audit, existing web
type/unit/build/browser and composed regression plus exact-head hosted gates.
Only scanned candidate publication and actual rollout can establish deployed
package versions; a clean checkout audit is not deployed remediation.

## Historical November 7 scope

Scope: issue 454, rejected owner/main build 42341240949, blocking Sandbox 436.
No financial message, accounting semantics or ISO usage profile changes.

## IS01 — Go HTML parser advisory

Go Security Team, [GO-2026-6860](https://pkg.go.dev/vuln/GO-2026-6860),
published 2026-10-27, reviewed 2026-11-07. Read the complete description,
affected package/version/symbol table and references. It identifies quadratic
text coalescing in golang.org/x/net/html before v0.62.0, affecting Parse and
fragment/options variants. The project has no direct x/net/html imports; the
scanner finds module metadata in distributed Go binaries. Reachability is not
established here, and the release gate intentionally rejects installed findings.
The module-wide patch upgrades every binary through the shared go.mod pin.
Official module download resolved tag v0.62.0 to Go source commit
3de643db506517b3e652a13cc0b56034cea6b8e6 and verified module checksums.

## IS02 — Alpine runtime packages

Alpine Linux, [musl package](https://pkgs.alpinelinux.org/package/v3.24/main/x86_64/musl),
[musl-utils package](https://pkgs.alpinelinux.org/package/v3.24/main/x86_64/musl-utils),
[zlib package](https://pkgs.alpinelinux.org/package/v3.24/main/x86_64/zlib),
and [v3.24 security database](https://secdb.alpinelinux.org/v3.24/main.json),
access attempted 2026-11-07. Search discovery exposed musl 1.2.6-r3 and
v3.24 zlib 1.3.2-r1 on another architecture; the full relevant pages/database
were unavailable through the web tool, host DNS, and a credential-free Docker
fetch (certificate validation failure). No TLS bypass was used. This is an
access limitation, not full advisory review.

Exact repair bounds come from retained Trivy 0.75.0 rejected artifacts:
13562536146 reports CVE-2026-107891 in musl/musl-utils 1.2.6-r2, fixed r3,
and CVE-2026-85091 in zlib 1.3.2-r0, fixed r1. Extend the existing runtime
APK minimum-version mechanism on the unchanged digest-pinned Node 24.18.0 base.
Alternative: advance the whole base image, changing more runtime dependencies
and requiring a new digest review. Both require an actual final-image scan;
version constraints alone are not evidence that the image is clean.

## Acceptance and limits

Preserve scanner severity, ignore-unfixed=false, exact runtime proof, trusted
identity gates and no-rebuild publication. Source checks and runtime compatibility
must pass; a fresh trusted main build must report zero HIGH/CRITICAL findings
for all four candidates before rollout. No exploitability, SLSA or security
certification claim follows from these dependency changes.
