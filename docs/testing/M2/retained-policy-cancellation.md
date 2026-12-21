# Retained-policy startup cancellation

On December 21, 2026, portable tests for [issue 305](https://github.com/gonz0w/horvium/issues/305)
covered the [pre-entry cancellation rule](../../milestones/M2/retained-policy-startup.md#original-lifecycle-and-policy-validation)
for M2-RUNTIME-002. A second call samples a live context while the first
observation holds the mutex. The observation cancels that caller before
releasing the mutex. The second call must return `context.Canceled` without
calling a producer, returning metadata or transferring authority.

| Original object | Cancelled call | What the live caller can still do |
| --- | --- | --- |
| Startup review | `Observe` or `Activate` | Observe again and transfer once |
| Restart activation | `Observe` or `FinishIdle` | Observe again, finish once and release once |
| Commissioned owner | `Observe` or `FinishIdle` | Observe again, finish once and release once. A second registration still fails. |

The [storage tests](../../../internal/storage/execution_startup_cancellation_test.go)
and [owner tests](../../../internal/host/freebsd/execution_owner_cancellation_test.go)
use channels to order the calls. They supply synthetic observations and a
private registry and leave the process-wide root registration untouched.

A temporary Go overlay removed the six post-lock context checks. All six cases
failed because they performed an extra read, transfer or finish. The transfer
also released the returned activation. With the original product code,
race detection with ten repetitions passed all 60 subtests.

These portable tests do not establish actual waiter scheduling, operating-system
lock behavior, full lifecycle acceptance, native qualification or additional
privilege. The existing native receipts and broader acceptance remain separate.
