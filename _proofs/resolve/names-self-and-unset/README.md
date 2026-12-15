# Resolved name lists never contain the resource itself, and unset lists stay unset

**Verdict: holds.** Checked at `69864b3`.

## Statements

For `resolve.Names(…, self, …, values, refs, selector)`:

- **N1 (unset stays unset).** If `*values == nil`, `len(*refs) == 0` and
  `selector == nil`, the call returns nil and leaves `*values` nil, so the
  list stays unmanaged rather than becoming an empty, managed one.
- **N2 (no self).** After a successful call, `*refs` holds no reference
  named `self` that a selector produced, and `*values` holds no value
  extracted from `self`. A Role whose selector matches itself does not
  contain itself, and a group repository is not its own member.
- **N3 (the resolve policy decides).** With `*values` non-empty and no
  Always policy, the call leaves `*values` and `*refs` as they are.

Code: `apis/internal/resolve/resolve.go`.

## Proof

*N1.* The guard at the top of `Names` returns before any change.

*N2.* `readyExternalName(self)` maps the target named `self` to `selfValue`,
whatever its readiness. `selfValue = "\x00self"` starts with a NUL byte,
which no Nexus name or Kubernetes name contains, so it differs from every
other extracted value. On the selector path it is therefore the key of one
entry only, the one for `self`. `withoutUnresolved` drops every index whose
value is `selfValue`, together with its reference. The response pairs values
and references by index in both paths, so the lengths are equal and the
filter runs.

*N3.* `MultiResolutionRequest.IsNoOp` is true when `CurrentValues` is
non-empty and no policy is Always. `ResolveMultiple` then returns the
current values and references unchanged, and `withoutUnresolved` only drops
`selfValue` and `""` entries, of which the stored spec has none: they are
removed before every write. ∎

## Machine check

`proof_test.go` checks N1 with every unset field, N2 with a selector
matching `self` and two other Ready Roles, `self` Ready or not, and N3 with
stored values and an IfNotPresent policy.
