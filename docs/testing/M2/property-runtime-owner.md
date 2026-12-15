# Original execution owner and property backend composition

This private source composition addresses part of
[M2-RUNTIME-002](../../milestones/M2/property-runtime.md) for
[issue #139](https://github.com/gonz0w/horvium/issues/139). It connects the
policy-reviewed original restart owner to journaled property metadata, a shared
launch permit and the supervisor's original completion and wait. It does not
register a command or enable operator writes. The
[accepted recovery mechanism](../../milestones/M2/property-recovery-mechanism.md)
and [M2 Test Design](../../milestones/M2/TDD.md) remain authoritative.

## Ownership and publication

The private backend uses the registered original active restart owner and its
retained journal and ledger leases. Queued, applying, observing and outcome
metadata pass through the original journaled publication path. A transaction
publishes journal pending, the exact ledger successor and journal confirmation.
Original submission and claim acknowledgements remain tied to their existing
publication paths. Metadata confirmation preserves native pending.

Startup still refuses every retained job, including terminal jobs. Only a
review with at least one validated policy can supply the backend. Once the
original activation acknowledges its first job, later observations require
exactly that job and its matching terminal or nonterminal count. The original
journal binds the complete census. No second admission is available.

Original locked retry inspection can return existing metadata for an exact
retry, including an equivalent retry with a new job ID. This performs no new
publication and grants no new claim, admission receipt or launch authority.
Mismatched retries deny. Callback-only construction remains limited to isolated
test fixtures.

One permit is shared across backends belonging to the same owner. It is acquired
before applying metadata. Contention refuses the attempt and preserves the
queued job. The original ledger claim remains single-use. Before applying, the
backend persists the original supervisor token as native pending and uses that
same token for the private handshake. After ready, the original coordinator,
root identity, clock, native baseline, applying acknowledgement and activation
are checked again before authorization.

A completion receipt requires the matching completion frame, successful
original supervisor wait, boot checks and exact EOF. A copied receipt or token
cannot replace those observations. Independent post-effect observation and a
durable succeeded acknowledgement precede native-pending clearance and permit
release. Failed or lost acknowledgements, missing completion, failed wait and
reconciliation suspend later launches for the owner.

The lock order is backend, registered owner, original activation, original pair,
journal lease and ledger lease. The original activation serializes snapshots and
captures expected namespace changes at their sync callbacks. Retained directory,
lock and backing snapshots are compared between journal pending, ledger mutation
and journal confirmation. This prevents later journal confirmation from accepting
same-inode, same-mode directory change as an expected snapshot.

Admission marks both host and activation lifetimes used. Neither can use the
unused finish operation afterward. Close refuses to release an owner with an
active or suspended permit. Once native and outcome obligations finish, a used
owner may release its original leases while retaining the active journal and
job, policy and pool holds. This is not a used-lifetime clean close, retained-job
recovery or hold-resolution transition.

## Evidence and remaining gates

The preserved November 4 checkpoint compiled FreeBSD test binaries and the CLI
without executing them. That result belongs to its recorded source and does not
qualify this integrated candidate. Candidate-specific portable results and review
belong to the current work record.

### December 15 portable checks

On macOS 27.3 arm64 with Go 1.27.1 the restored host tests first failed to
compile on the base without the owner API. Two behavioral regressions then
failed against the recovered logic. The isolated catalog check accepted five
inconsistent histories after startup. An owner without a policy runtime could
reserve the shared slot. Neither observation established that a live system
could launch a change. Both checks now reject those inputs. The portable
contention test exercises reservation only, without a native activation.

Focused storage startup, policy and retirement tests and host owner, backend
and outer-drain tests passed. The CLI and the storage and host test binaries
compiled for FreeBSD/amd64. Each test binary compiled both with and without
the `horvium_native_fixture` tag. The outputs were hashed and removed without
execution. The private compile log has SHA-256
`e26481f215ddfeda46c38aed99b505ccc353ce62237d2bf0554c5138641d7248`.

### Native limits

The source includes cases for owner copy refusal, shared permit contention,
publication uncertainty, journal and ledger ordering, supervisor authorization
and the original wait. The new native composition has not been qualified. The
same-candidate lifecycle and fault evidence, original fixture retirement and
both-target startup gate in [#305](https://github.com/gonz0w/horvium/issues/305)
remain open. Earlier failed and incomplete observations retain their original
limits. Retained-job recovery, restore/rebinding, used-owner retirement and full
[#139](https://github.com/gonz0w/horvium/issues/139) acceptance remain open.

Configured storage-control remains empty-only, foreground and unregistered. Its
unused shutdown path has no backend attached. No CLI, helper or service command
is registered, and no runtime write or operational support is enabled.
