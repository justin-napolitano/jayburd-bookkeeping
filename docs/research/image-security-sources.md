# Image dependency patch sources — 2026-11-07

## IS04 — Production BusyBox runtime gate, 2026-12-10

Production build48453649251/attempt1 at dc20aeba98f6097983d77e15e8cf3cc78a614b64
passed API/migrator/worker publication but rejected the web candidate
sha256:eaaa9c570b90c149f2ee18999f5c4cbb40c636ad2fe4c010f8f4de6e3a4cc1b6.
Rejected report SHA2562e565a89cf3b2447f95f9a9708dc7211812dfe2cd96b456fb570d135844a3bb3
lists CVE-2026-140044 (HIGH) for busybox, busybox-binsh and ssl_client1.37.0-r31;
fixed1.37.0-r32. These are runtime packages inherited from the unchanged pinned
Node24.18.0 Alpine3.24 image, not new npm findings.

Alpine's [security tracker](https://security.alpinelinux.org/vuln/CVE-2026-140044),
description and branch-specific fixed-package table reviewed December10, identifies
an OpenRC BusyBox httpd document-root/privilege default and records3.24's fix as
1.37.0-r32. The scanner's Aqua page was unavailable. This app starts Node as a
non-root user; no exploitability or absence-of-reachability claim is made.
The release gate rejects installed HIGH findings independently of reachability.

Select the existing minimal-runtime-APK mechanism and require all three installed
subpackages at least1.37.0-r32. Keep the base digest, Node/Next/app code, non-root
entrypoint and scanner threshold. Removing the shell risks the base entrypoint;
advancing the entire base changes unrelated components. Acceptance: exact web
container behavior and fresh image scan, then canonical hosted source/runtime/
scan/publication evidence for a complete same-source candidate set. A source pin
alone is not a fixed deployed image. No financial message or SQL changes.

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

## IS04 — Transfer release security refresh (2026-12-11)

Hosted source run48673260531 at595122e passed migrations, ledger, browser and
composed application proof, then govulncheck reported GO-2026-7052,7051,7049,7039
and7037. Current [official Go release history](https://go.dev/doc/devel/release#go1.26.12)
(selected1.26.12 and1.27.5 entries) and complete official
[7051](https://vuln.go.dev/ID/GO-2026-7051.json) /
[7052](https://vuln.go.dev/ID/GO-2026-7052.json) JSON reports were reviewed.
The reports fix the covered standard-library paths in1.26.12 and x/net in0.64.0.
Use the patch on the existing1.26 line rather than a major toolchain upgrade;
update matching Docker/CI/probe pins. Docker Hub official golang tag API returned
1.26.12-alpine index digest
`sha256:d8fb4fff81351d1107e8cf6e1e542e556dcb78bb55e70631c65813e4a4e685dd`
at2026-12-11T12:30Z (tag updated10:23UTC). CI must pull and prove that exact image.

Upgrade x/net to0.64.0 and its declared x/crypto0.60.0, sys0.50.0, term0.48.0,
text0.44.0 and sync0.25.0 requirements. Public module archives/modfiles and
checksum-database records fetched over verified HTTPS; Go's normal checksum
validation remains enabled. No TLS, vulnerability or severity exceptions.
Local Go1.27.5 is patched but does not prove the pinned1.26.12 runtime; hosted
exact-head gates and scanned candidate images remain required. No financial
message/ISO/accounting semantics change. Existing SQL1–54 unchanged in this patch.
