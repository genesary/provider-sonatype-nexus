# ClampInt32 saturates and is the identity on int32

**Verdict: holds.** Checked at `69864b3`.

## Statement

For every `int` value `v`:

- **C1.** `ClampInt32(v) = v` when `MinInt32 ≤ v ≤ MaxInt32`.
- **C2.** `ClampInt32(v) = MaxInt32` when `v > MaxInt32`, and `MinInt32` when
  `v < MinInt32`.
- **C3.** `ClampInt32` is monotone and idempotent:
  `ClampInt32(int(ClampInt32(v))) = ClampInt32(v)`.

Code: `internal/helpers/formats.go` (`ClampInt32`).

## Proof

The two guards cover `v > MaxInt32` and `v < MinInt32` and return the bound
(C2). Otherwise `v` is in range and `int32(v)` is exact, as a conversion
between integer types preserves every value the target type represents (C1).
The result is always in range, so applying the function again hits C1 (C3).
Monotonicity: the function is the composition of `min(·, MaxInt32)` and
`max(·, MinInt32)`, both monotone. ∎

## Machine check

`proof_test.go` checks the boundary values `MinInt64`, `MinInt32 − 1`,
`MinInt32`, `−1`, `0`, `1`, `MaxInt32`, `MaxInt32 + 1`, `MaxInt64`, and C3 on
random values.

## Consequence

A spec value outside the int32 range is sent to Nexus as the bound. An
up-to-date check must then compare the clamped value too, or the field never
matches. `HTTPClient`, `IQServerConfiguration` and `EmailConfiguration` do;
`CleanupPolicy.retain` does not, see
[`controller/cleanuppolicy/retain-convergence`](../../controller/cleanuppolicy/retain-convergence/README.md).
