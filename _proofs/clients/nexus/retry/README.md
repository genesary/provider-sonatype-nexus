# Retries are bounded, short, and only repeat idempotent requests

**Verdict: holds.** Checked at `69864b3`.

## Statements

For every request `req` sent through `retryTransport.RoundTrip`, and every
sequence of responses and errors the base transport returns:

- **T1.** The base transport is called at most `maxRequestAttempts = 3` times.
- **T2.** It is called more than once only if `req.Method` is GET, HEAD,
  OPTIONS, PUT or DELETE, and the body is absent or rewindable (`GetBody`).
- **T3.** Every wait between two attempts is at most `maxRetryDelay = 5s`.
- **T4.** Every attempt after the first carries a body equal to the original
  one: each attempt reads a fresh copy from `GetBody`.
- **T5.** `parseRetryAfter` never returns a negative delay, and never wraps
  around on a huge value.
- **T6.** `spreadBackoff(b)` lies in `[b − ⌊b/2⌋, b + ⌊b/2⌋]` for `b > 0`.

Code: `internal/clients/nexus/retry.go`.

## Proofs

*T1.* `retryDelay` returns `retry = false` when `attempt ≥ 3`, and `RoundTrip`
returns whenever `retry` is false. `attempt` starts at 1 and grows by one per
iteration, so the loop body runs at most 3 times.

*T2.* When `isReplayable(req)` is false, `RoundTrip` calls the base once and
returns. `isReplayable` is false for other methods, and for a body that is
neither nil, `http.NoBody`, nor backed by `GetBody`.

*T3.* `sleep` receives `delay` from `retryDelay`, and only when
`retry = true`. The candidate delays are `backoff = min(jitter(·), 5s) ≤ 5s`,
and `retryAfter` only with `retry = retryAfter ≤ 5s`. `withinDeadline` can
only veto a wait, never lengthen it.

*T4.* `rewind` returns `req` for attempt 1. Each later attempt is a clone
whose body is a fresh `req.GetBody()`. When `GetBody` is nil, the body is nil
or `NoBody` by T2.

*T5.* `strconv.Atoi` errors and negative values give `(0, false)`. Otherwise
`0 ≤ seconds`. If `seconds > MaxInt64 / 1e9`, the result is `MaxInt64`.
Otherwise `seconds · 1e9 ≤ MaxInt64`, so the product does not overflow.

*T6.* `s = ⌊b · 0.5⌋`, exact for every `b < 2^53` and within one ulp above
that. `rand.N(2s + 1)` lies in `[0, 2s]`, so the result is in `[b − s, b + s]`.
`2s + 1 ≥ 1` as `s > 0`. The backoffs actually used are `500ms` and `1s`,
far below the float limit. ∎

## Machine check

`proof_test.go` runs `RoundTrip` against a scripted base transport over every
combination of method (7 methods), body kind (none, rewindable, one-shot) and
three-step outcome sequence drawn from {200, 404, 429 without header, 429
with `Retry-After: 0`, `1`, `6`, 502, 503, 504, connection reset, DNS not
found, timeout}. It checks T1–T4 on each run, T5 on boundary strings, and
T6 on random backoffs.
