# Contributing

Use the pinned [method](.agent-temper/METHOD.md) with
[local project policy](PROJECT.md) and the existing workflow below. Its bounded
work, persistent decisions and reader-oriented documentation requirements apply
alongside local contracts; only the Codex profile is selected, with no new tracker.

Apply the immutable [Suite delivery agreement](https://github.com/gonz0w/suite-standards/blob/4aeb70ae4d7423c4ae7d52c025f94af4fb53ff22/docs/backlog-delivery.md)
and [consumer rollout](https://github.com/gonz0w/suite-standards/blob/4aeb70ae4d7423c4ae7d52c025f94af4fb53ff22/docs/backlog-delivery-rollout.md)
through the local [delivery extension](docs/policy/work.md#shared-delivery-extension).
Keep existing native/security and source-review requirements; a delivery pointer
supplies no execution authority.

Read [agent instructions](AGENTS.md), the [architecture baseline](docs/architecture/baseline.md),
and the active milestone before changing behavior. Link nontrivial work to an
issue in the [shared private Project](https://github.com/users/gonz0w/projects/2).
Follow the [GitHub workflow](docs/engineering/github-workflow.md) and
[roadmap index](docs/roadmap/github-roadmap-index.md): inspect open PRs and
unblocked Ready work before pickup; triage one bounded outcome with requirements,
acceptance, milestone, priority, parent and native blockers. Keep exactly one
status label synchronized with Project Status. Product work requires the relevant PRD, EDD, and Test Design Document;
a research spike must identify its question and time box.

## Development and review

Use short-lived topic branches from `main`. Add a failing test, implement the
smallest correct change, then refactor with passing tests. Bug fixes add regression
coverage. Keep a PR focused on one outcome and update its docs alongside code.
Include related adapters, tests, compatibility notes, runbook and source-bound
evidence in that PR. Use incremental signed commits for internal prerequisites.
Split delivery only for unresolved design/authorization, a distinct safety boundary
or scope too large to review coherently; explain the reason in the owning issue.

Use a permitted development host for classified portable source/metadata/Temper checks;
Horvium runtime and target-specific native checks remain FreeBSD under
[local policy](PROJECT.md). The lasting host policy supersedes the blanket restriction; the
finite #422 host exception expired. Existing executable gates remain required
until their revised mapping is implemented, reviewed and verified; no check is
waived by the policy clarification. Missing admission blocks the affected gate,
not source preparation; do not bypass hooks to publish a candidate.
On the admitted executor, run `make tools` and `make hooks`. After signing/signing
off the changes, run `PR_TITLE='type: actual proposed PR title' make review`
from a clean checkout.
The gate verifies commit signatures/DCO/title. Ordinary review runs
`make check lint test secrets` plus race/fuzz checks for affected packages and
consumers. The finite Temper and externally reviewed exact-source validation-tooling
routes run the mandatory metadata and affected checks described in local review;
set `REVIEW_SCOPE` only to the external separately reviewed binding for that exact
candidate. Missing, stale or additional scope keeps conservative review. Use
`make review-full` for fresh complete portable milestone/release validation; see
the [local review gate](docs/engineering/local-review.md).
Report the tested source/base/title and results in the PR. GitHub Actions are
disabled: maintainers review the evidence before merging. Native evidence still
needs both declared release candidates and disposable fixtures; see
[local qualification and teardown](docs/testing/local-qualification.md).
Use `make lab-status` and `make lab-stop` to verify/stop owned development sessions.
Native FreeBSD, client, recovery and release gates remain separate. Developer
tests may use VMs; Horvium's runtime is a dedicated file server.

Use Conventional-Commit-style titles and DCO trailers (`git commit -s`). Protected
history and release tags require signatures. See [Git workflow](docs/engineering/git-workflow.md).
Agents leave PRs open for the maintainer. Independent approval becomes required
when a distinct reviewer joins; the solo maintainer cannot approve their own PR.

A PR explains the problem, resulting behavior, meaningful validation, compatibility,
security implications, and migration/rollback where relevant. Do not include
credentials or identifiable operator data in test evidence.

## Dependencies and documentation

Apply the [dependency policy](docs/engineering/dependency-policy.md). Documents
follow the [lifecycle](docs/process/document-lifecycle.md). Use stable requirement
and test IDs so acceptance evidence can be traced back to the design.

## Issue references and acceptance

Use `Refs gonz0w/horvium#number` for broader gates. Use `Closes` only if the PR
satisfies every criterion of that bounded issue. A merged component does not
accept an entire milestone. Link candidate receipts and preserve failed/skipped
limits. Manually reconcile issue labels/state, Project fields and dependencies
at pickup, PR review, merge and acceptance; tracking adds no automation.

## Verification efficiency

Apply the [Suite verification profile](https://github.com/gonz0w/suite-standards/blob/90660522fc0bb07fb9ede04d999cae2527830541/docs/verification-efficiency.md)
to development here. Agent Temper owns workflow and evidence retention.
Time one already permitted `make check` from the root when investigating cost.
Record revision, host, elapsed time, cache state and outcome in the PR.

Compare the toolchain in `go.mod` with `tools/go-pins.json` and the
archive for this platform. The `tools/bootstrap-go.py` cached
binary digest detects executable changes against an unchanged marker, but
does not validate the rest of the installation. Before caching inventory,
count reads and verify that removal invalidates the view before destructive
operations. Keep FreeBSD storage qualification separate.

Review `tools/pins.json` for checker archives and `tools/requirements-ci.txt` for
the development Python dependencies. This profile enables no new cross-checkout reuse.
Archive pins alone lack independent proof of the installed files. Reject
a changed executable or supporting file even with an unchanged marker.
Before reuse require a protected, independently verified tree or rebuild
privately from verified inputs. Keep writable state private. Defer shared
storage until ownership, byte limits, expiry and cleanup are defined.
For Go scans require the exact official snapshot retrieved or revalidated
within 24 hours and meeting stricter local event cutoffs. A local read
never extends freshness. Leave the gate unmet if freshness is unknown.

Use `make check secrets` for source feedback. Keep the existing `make review`
selection and `make review-full` requirements.
Adopt no additional selector. Unknown scope, policy or dependency changes
require the full applicable gates. A hold leaves the gate outstanding.
Check available host capacity before heavy work and wait if uncertain.
Keep the current implementation unless a like-for-like comparison shows
a useful gain with unchanged behavior and a tested fallback.
