# Poll intervals stay within bounds and the jitter hook never panics

**Verdict: holds.** Checked at `69864b3` against crossplane-runtime `v2.4.3`.

## Statements

Let `P = opts.PollInterval`, `M = opts.MinPollInterval`, `m = minPollInterval(opts)`.

- **P1.** `m ≤ P` whenever `P > 0`, and `m = M` whenever `P ≤ 0` or `P ≥ M`.
  An annotation can always ask for the polling an unannotated resource gets.
- **P2.** For every `percentage > 0` and every interval `p` the managed
  reconciler passes to the hook, `pollJitterHook(percentage, m)` returns
  without panicking, and its result `r` satisfies:
  - `r = p` when the spread `s = ⌊p·f⌋ ≤ 0`, with
    `f = min(percentage, 50)/100`;
  - otherwise `max(p − s, m) ≤ r ≤ p + min(s, MaxInt64 − p)`, so `r ≥ m`,
    `r ≥ p/2 > 0`, and `r` does not overflow.

Code: `internal/helpers/reconciler.go` (`minPollInterval`, `pollJitterHook`,
`ReconcilerOptions`). Caller: `effectivePollInterval` in crossplane-runtime
`pkg/reconciler/managed/reconciler.go`.

## Proof of P1

If `0 < P < M`, `m = P`. Otherwise `m = M`, and either `P ≤ 0` or `P ≥ M = m`. ∎

## Precondition of the hook

`ReconcilerOptions` passes the same `m` to `managed.WithMinPollInterval` and to
the hook, and `P` to `managed.WithPollInterval`. crossplane-runtime computes the
interval it hands the hook as:

```go
if d, ok := meta.GetPollInterval(o); ok { if d >= r.minPollInterval { return d }; return r.minPollInterval }
return r.pollInterval
```

So `p ≥ m` when the annotation is set, and `p = P` otherwise. With P1,
**`p > 0 ⇒ p ≥ m`** (H) in every case.

## Proof of P2

`f ∈ (0, 0.5]`: `ReconcilerOptions` installs the hook only when
`opts.PollJitterPercentage > 0`, and `min` caps it at 50.

*Case `s ≤ 0`.* The hook returns `p`. This covers `p ≤ 0` and `p` small
enough that `⌊p·f⌋ = 0`.

*Case `s > 0`.* As `f > 0`, `p > 0`, so by (H) `m ≤ p`.

1. *Bound on `s`.* `float64(p)` rounds `p` to the nearest float, at most
   `2^63`, with relative error `≤ 2^−53`. Multiplying by `f ≤ 0.5` and
   truncating gives `s ≤ 2^62` and `s ≤ p` (for `p ≥ 1`, `p·0.5·(1 + 2^−53) < p`).
   The conversion back to `time.Duration` is exact below `2^63`.
2. *`lowest ≤ p ≤ highest`.* `lowest = max(p − s, m)`. Both `p − s ≤ p` and
   `m ≤ p`. `p − s` does not underflow, as `0 ≤ s ≤ p`.
   `highest = p + min(s, MaxInt64 − p)`: the addend is `≥ 0` and the sum is
   `≤ MaxInt64`.
3. *`rand.N` gets a positive argument.* `n = highest − lowest + 1`. From 2,
   `highest − lowest ≥ 0`. It is also at most `highest − (p − s) ≤ s + min(s, MaxInt64 − p)`.
   If `s ≤ 2^62 − 1`, this is `≤ 2^63 − 2`. If `s = 2^62`, then
   `float64(p) ≥ 2^63`, so `p > 2^63 − 2^10` and `MaxInt64 − p < 2^10`, giving
   `≤ 2^62 + 2^10`. Either way `n ≤ MaxInt64`, so `n ≥ 1` and `rand.N(n)`
   does not panic.
4. *Bounds on `r`.* `r = lowest + rand.N(n) ∈ [lowest, highest]`, so
   `r ≥ m`, `r ≥ p − s ≥ p/2` up to rounding, and `r ≤ MaxInt64`. ∎

## The precondition `percentage > 0` is needed

Called directly with a negative percentage and a negative interval, the hook
panics: `pollJitterHook(-10, 0)(nil, -1s)` computes `s = ⌊−1s · −0.1⌋ = 100ms > 0`,
then `lowest = 0`, `highest = −900ms`, and `rand.N(−899999999)` panics. The
provider never makes that call: `ReconcilerOptions` is the only caller and
skips the hook unless the percentage is positive. `TestCounterexamplePollJitterNegativePercentage`
records the witness so that a new caller of `pollJitterHook` is checked against it.

## Assumption

When `M = 0` (the limit removed) and the annotation asks for `0s`, crossplane-runtime
passes `p = 0`, the hook returns `0`, and controller-runtime stops requeueing
the resource. That is the requested interval, not a property of the hook.

## Machine check

`proof_test.go` checks P1 exhaustively on a grid of `(P, M)` signs and
orderings, and P2 on edge intervals (`1`, `m`, `MaxInt64`, `MaxInt64 − 1`,
`2^63 − 2^10`, `2^62`) and random intervals for percentages
`1, 33, 50, 51, 100, MaxInt`. Every `p` it feeds the hook is produced by a
copy of `effectivePollInterval`, so (H) holds by construction.
