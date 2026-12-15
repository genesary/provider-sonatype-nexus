# A gated setup error stops the manager without blocking

**Verdict: holds.** Checked at `69864b3` against crossplane-runtime `v2.4.3`.

## Statement

With a gate in `opts`, `SetupGated(mgr, opts, setup, gvk)`:

- **G1.** never blocks the goroutine the gate runs `setup` in;
- **G2.** makes the manager's runnable return the error of `setup`, if
  `setup` fails before the manager context is done.

Code: `internal/helpers/gate.go`; `pkg/gate/gate.go` in crossplane-runtime.

## Proof

*The gate releases a registered function at most once.* `Gate.process` runs
under the gate's mutex. For each entry whose dependencies are all satisfied it
sets `released = true` and starts `go fn()`, then deletes every released entry
from `g.fns` before unlocking. A later `process` cannot see the entry again.
`Register` appends a new entry, but `SetupGated` registers once per call.

*G1.* The closure sends on `errs` only when `setup` fails, so at most once by
the previous paragraph. `errs` has capacity 1 and no other sender, so the
send finds a free slot and does not block, whether or not the runnable is
still receiving.

*G2.* The runnable selects on `ctx.Done()` and `<-errs`. If `setup` fails
before the context is done, the error is buffered (G1), and the receive case
is ready. If the runnable is already waiting in `select`, it is woken by the
send. If it has not started yet, the value stays buffered until it does.
`select` picks uniformly among ready cases, so the error is returned unless
the context is done at the same instant, in which case the manager is
already stopping. ∎

## Machine check

`proof_test.go` registers a failing setup with crossplane-runtime's real
`gate.Gate`, toggles the dependency five times, checks that setup ran exactly
once, and that the runnable added to the manager returns the setup error.
