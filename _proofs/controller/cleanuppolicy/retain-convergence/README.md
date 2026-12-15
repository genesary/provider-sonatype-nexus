# A cleanup policy's retain count converges once applied

**Verdict: holds.** It did not hold before this fix: the counterexample below
is from `69864b3`.

## Statement

For every CleanupPolicy spec, after Nexus stores
`GenerateCleanupPolicy(spec)`, `IsCleanupPolicyUpToDate(spec, observed)`
holds.

Code: `internal/clients/content/cleanup_policy.go`.

## Counterexample

`spec.forProvider.retain` is an `int` with no bound in the CRD. The request
sends `ClampInt32(retain)`, as the API field is an `int32`. The check compares the
unclamped value:

```go
helpers.IsComparablePtrEqualComparable(params.Retain, int(observed.GetRetain()))
```

`observed.GetRetain()` is an `int32`, so the right-hand side is at most
`MaxInt32`. For `retain: 3000000000` the request sends `2147483647`, Nexus
reports `2147483647`, and the check compares `3000000000` to `2147483647`.
That is false on every poll, whatever Nexus stores, so the policy is updated
forever. The same happens below `MinInt32`.

`HTTPClient`, `IQServerConfiguration` and `EmailConfiguration` already
compare clamped values.

## Fix

Compare `ClampInt32(*params.Retain)` with `observed.GetRetain()`, the value
that was sent.

## Proof that the fix holds

Let `r` be the spec value. The request carries `c = ClampInt32(r)`. If
Nexus stores and reports `c`, the check compares `ClampInt32(r) = c` and
holds. If Nexus reports `c' ≠ c`, it fails, so drift is still detected.
Two spec values with the same clamp are indistinguishable to Nexus, so
treating them as equal loses nothing. The other compared fields are
unchanged. ∎

## Machine check

`TestProofRetainConverges` checks 200,000 random values over the whole `int`
range, plus the int32 and int boundaries. Each spec must be up to date
against the request it produced, echoed, and out of date against any other
reported value. Before the fix, it fails at `MaxInt32 + 1`.

```sh
_proofs/run.sh _proofs/controller/cleanuppolicy/retain-convergence
```
