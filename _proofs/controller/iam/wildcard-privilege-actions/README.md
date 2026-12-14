# A wildcard privilege converges once applied

**Verdict: holds.** It did not hold before this fix: the counterexample below
is from `69864b3`, confirmed against Nexus 3.96.0.

## Statement

For every Privilege spec, after Nexus stores the request the controller
builds, `IsPrivilegeUpToDate` holds.

Code: `internal/clients/iam/privilege.go` (`buildWildcardPrivilege`,
`IsPrivilegeUpToDate`).

## Counterexample

```yaml
spec:
  forProvider:
    name: all
    type: wildcard
    pattern: "nexus:*"
    actions: [READ]
```

The CRD accepts it: `actions` is optional for every type and nothing ties it
to `type`. A wildcard privilege has no actions in Nexus.
`buildWildcardPrivilege` sends none, and Nexus 3.96.0 reports none even when
a request carries some:

```
POST /v1/security/privileges/wildcard {"name":"pw-act","pattern":"nexus:*","actions":["READ"], …}
GET  /v1/security/privileges/pw-act → {"type":"wildcard","name":"pw-act","description":"","readOnly":false,"pattern":"nexus:*"}
```

`IsPrivilegeUpToDate` compares actions for every type, whenever the spec
sets them: `AreStringSlicesEqual([READ], nil)` is false, and so is
`AreStringSlicesEqual([], nil)`. The privilege is reported out of date and
updated on every poll.

## Fix

`IsPrivilegeUpToDate` compares actions only for the types that have them,
that is every type but wildcard: the same condition under which the
builders send them.

## Proof that the fix holds

Let `A(type)` be true for every type but wildcard. The builders send actions
iff `A(type)`: the five non-wildcard builders take `actions`, and
`buildWildcardPrivilege` does not. The fixed check compares actions iff
`A(type)` and the spec sets them.

- For `A(type)`, the comparison is unchanged, and converges after Nexus
  stores the actions sent, since those are `SliceOr(spec, observed)`.
- For wildcard, no actions are sent and none compared. The remaining
  conjuncts (`type`, `description`, `pattern`) compare values that are sent
  and echoed.

So the check holds after the update for every type. Drift in a compared
field is still reported. Actions of a wildcard privilege cannot drift, as
Nexus does not store them. ∎

## Machine check

`TestProofPrivilegeConverges` fills 5,000 random specs of each of the six
types, wildcard with and without actions included. It builds the request
Update sends, echoes it as Nexus reports it, with `type` and `readOnly`
added, and checks that the privilege is up to date. Before the fix, it fails
on the first wildcard spec that sets actions.

```sh
_proofs/run.sh _proofs/controller/iam/wildcard-privilege-actions
```
