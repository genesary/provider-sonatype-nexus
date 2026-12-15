# The repository drift check is reflexive and one-way

**Verdict: holds.** Checked at `69864b3`.

## Statements

Over JSON values (`nil`, `bool`, `float64`, `string`, `[]any`,
`map[string]any`, as `encoding/json` decodes them), at any path `p`:

- **Q1 (reflexive).** `valueMatches(v, v, p)` holds for every `v`.
- **Q2 (one-way).** If `fieldsMatch(d, o, p)` holds and `o'` is `o` with
  extra keys added to any of its objects, at any depth, under keys absent
  from the corresponding object of `d`, then `fieldsMatch(d, o', p)` holds.
- **Q3 (no-intent values).** Removing from `d` a field whose value is `nil`,
  or `""` at a path outside `meaningfulEmptyPaths`, does not change
  `fieldsMatch(d, o, p)`.
- **Q4 (unordered string lists).** Arrays of strings match iff they are
  equal as multisets.

Code: `internal/controller/content/repository/diff.go`.

## Proof

*Q1*, by structural induction on `v`.

- `nil` matches by the first case.
- A string `s` matches, as `got == want`.
- A bool or a number matches by `got == want`. JSON has no NaN.
- An array `a`: `arrayMatches(a, a)` passes the length check. If all
  elements are strings, it is `AreStringSlicesEqual(s, s)`, true by S1 of
  [`slice-equality`](../../../helpers/slice-equality/README.md). Otherwise it
  is element by element, true by the induction hypothesis.
- An object `m`: `fieldsMatch(m, m)` skips unmanaged paths, skips unreported
  paths only when the observed value is nil, and otherwise needs
  `valueMatches(m[f], m[f])`, true by the induction hypothesis.

*Q2.* `fieldsMatch(d, o)` reads `o` only at the keys of `d`. Recursion
descends only through keys of `d`: `valueMatches` recurses on `wanted` maps
and arrays, never on keys of `got` alone. Extra keys of `o` at any depth are
never read.

*Q3.* `fieldsMatch` is a conjunction over the fields of `d`. For a removed
field, `valueMatches` returned true by its first two cases whatever `got` was,
so its conjunct was true.

*Q4.* `arrayMatches` returns `AreStringSlicesEqual` when both arrays are all
strings, after an equal-length check that S1 implies. ∎

## Consequence

Together with [`round-trip`](../round-trip/README.md), a repository the
controller applied is reported up to date as long as Nexus keeps what it
was sent. Fields Nexus adds never cause drift.

## Machine check

`proof_test.go` generates random JSON values up to depth 4 and checks Q1,
Q2 by inserting random keys into the observed copy at random depths, Q3 by
deleting no-intent fields from the desired copy, and Q4 on permuted string
arrays.
