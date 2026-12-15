# A target an Optional policy skips while it is not Ready keeps its reference

**Verdict: holds.** It did not hold for selectors before this fix: the
counterexample below is from `69864b3`.

## Statement

The documented contract of `resolve.Names` (`apis/internal/resolve/resolve.go`):

> A target an Optional policy skipped because it is not Ready is left out of
> values but kept in refs, so that the reference stays in the spec and joins
> values once it is Ready and resolved again, as its resolve policy allows.

Formally, for every call that resolves (not a no-op) and returns nil:

- **U1.** Every target `T` designated by `refs` or matched by `selector`
  that is not Ready has a reference in `*refs` afterwards.
- **U2.** No such `T` contributes a value to `*values`.
- **U3.** A designated or matched target that is not Ready makes the call
  fail unless the applicable policy is Optional.

## Counterexample (U1)

A Role with `roleSelector: {matchLabels: {team: a}, policy: {resolution: Optional}}`,
and two Roles `a1` and `a2` labelled `team: a`, neither Ready yet.

1. `ResolveMultiple` lists both and extracts each through `readyExternalName`,
   which returns `""` for both, as neither is Ready.
2. The selector path of crossplane-runtime (`reference.go`, `v2.4.3`) builds
   `valueMap[Extract(to)] = Reference{Name: to.GetName()}`, a map keyed by
   the *extracted value*. Both targets land on key `""`, so the second
   overwrites the first: the response is `values = [""]`, `refs = [a2]`.
3. `withoutUnresolved` drops `""` from values and keeps the ref:
   `roles = []`, `roleRefs = [a2]`.

`a1` is gone from the spec. From then on references take precedence over the
selector, so `a1` is never resolved again, even once Ready. With
`resolve: Always` the selector is re-listed every time and the loss heals once
`a1` is Ready, but the contract promises the reference stays meanwhile. The
same holds for `memberNames` of group repositories, `policyNames`, role
privileges and user roles.

References (`*Refs`) are not affected: their path builds one value per
reference, so nothing collides.

## Fix

`Names` extracts a target that is not Ready to a value unique to it,
`"\x00unready/" + name`, which no Nexus name contains. No two targets
collide in the selector map, so every one keeps its reference. Since the
runtime no longer sees an empty value, `Names` enforces U3 itself, with the
policy the runtime would have applied: that of the reference on the
reference path, and that of the selector on the selector path. `Name` and
`OptionalName` keep extracting `""`, as they resolve one target and cannot
collide.

## Proof that the fix holds

Let `x(T)` be the extracted value: `selfValue` for the referencing resource
itself, `unready(T) = "\x00unready/" + T.name` for another target that is not
Ready, its external name otherwise. `unready` is injective, and its values
are distinct from `selfValue` and from every external name, since none of
those starts with `"\x00unready/"`.

*Selector path.* The runtime keys `valueMap` by `x(T)`. Two distinct unready
targets have distinct keys, so each keeps an entry `x(T) ↦ ref(T)`. The
response pairs them by index. `withoutUnresolved` keeps every pair except
`selfValue`, so `ref(T) ∈ *refs` (U1), and drops `unready(·)` values from
`*values` (U2). Ready targets may still share a key when they share an
external name: they name the same Nexus object, and one reference to it is
enough.

*Reference path.* One value per reference, in order. Nothing is merged, and
the same filtering gives U1 and U2.

*U3.* Before mutating anything, `Names` scans the response. For every
`unready(·)` value at index `i`, it takes the policy of `refs[i]` on the
reference path, or of the selector on the selector path, and fails unless it
is Optional. That is the check the runtime made on `""` before. The path is
the one the runtime takes. It mirrors `MultiResolutionRequest.IsNoOp`, which
clears the references when the selector's resolve policy is Always, and
`ResolveMultiple`, which takes the reference path whenever references remain. ∎

## Machine check

`TestProofUnreadyRefsKept` runs `Names` against a fake API server in 1,056
configurations. It covers 0–3 targets, each Ready or not, and references to
the first 0–n targets. A selector may match every target and may match the
referencing resource too. The reference and selector policies are each
Optional or Required, with IfNotPresent or Always. Each call is checked for
U1–U3, and Ready targets must resolve to their external names. Before the
fix, it fails on two unready targets matched by an Optional selector.

```sh
_proofs/run.sh _proofs/resolve/names-unready-refs-kept
```
