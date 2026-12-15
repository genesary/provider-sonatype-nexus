# Slice equality helpers compare multisets and sets

**Verdict: holds.** Checked at `69864b3`.

## Statements

- **S1.** `AreStringSlicesEqual(a, b)` is true exactly when `a` and `b` hold the
  same multiset: every string occurs the same number of times in both.
- **S2.** `AreSlicesEqualDeDuped(a, b)` is true exactly when `a` and `b` hold the
  same set of values.

Code: `internal/helpers/formats.go` (`AreStringSlicesEqual`,
`AreSlicesEqualDeDuped`).

## Proof of S1

Write `#x(s)` for the number of occurrences of `x` in `s`. After the first
loop, `counts[x] = #x(a)` for all `x`.

(⇐) If `#x(a) = #x(b)` for all `x`, then `len(a) = Σ#x(a) = Σ#x(b) = len(b)`,
so the length guard passes. In the second loop, the value of `counts[x]` after
the k-th decrement on `x` is `#x(a) − k ≥ #x(a) − #x(b) = 0`, so no early
return fires and the function returns true.

(⇒) Suppose the function returns true. The length guard gives
`len(a) = len(b)`. No early return fired, so after the loop
`counts[x] = #x(a) − #x(b) ≥ 0` for every `x` of `b`, and
`counts[x] = #x(a) ≥ 0` for every other `x`. All final counts are
non-negative and sum to `len(a) − len(b) = 0`, so all are zero:
`#x(a) = #x(b)` for all `x`. ∎

## Proof of S2

When both slices are empty, both sets are empty and the function returns
true. Otherwise `setA = {x | x ∈ a}` and `setB = {x | x ∈ b}`. The function
returns true iff `|setA| = |setB|` and `setA ⊆ setB`. A subset of a finite set
with the same cardinality is the set itself, so this is `setA = setB`. ∎

## Machine check

`proof_test.go` compares both functions against reference definitions (sorted
equality, deduplicated sorted equality) on every pair of slices of length at
most 4 over a 3-letter alphabet, which covers every pattern of repetition and
every length difference up to 4.

## Consequence

S1 is the comparison used for lists Nexus may return with repeated entries.
For a list Nexus stores as a set, S1 over-constrains: a spec with a repeated
entry can never equal the deduplicated list Nexus returns. See
[`controller/iam/set-valued-lists`](../../controller/iam/set-valued-lists/README.md).
