# Role and user lists converge once applied

**Verdict: holds.** It did not hold before this fix: the counterexample below
is from `69864b3`, confirmed against Nexus 3.96.0.

## Statement

For every Role and User spec, once the controller has applied it and Nexus
has accepted it, the next Observe reports the resource up to date:

- **V1.** `IsRoleUpToDate` holds after Nexus stores `GenerateRole(spec, ·)`.
- **V2.** `IsUserUpToDate` holds after Nexus stores `GenerateUser*(spec)`.

Code: `internal/clients/iam/role.go` (`IsRoleUpToDate`),
`internal/clients/iam/user.go` (`IsUserUpToDate`).

## Counterexample

`roles.privileges`, `roles.roles` and `users.roles` are sets in Nexus. The
REST models declare them `Set<String>`, so Nexus drops repeated entries.
Against `sonatype/nexus3:3.96.0`:

```
POST /v1/security/roles {"id":"pr-dup","privileges":["nx-healthcheck-read","nx-healthcheck-read"],"roles":["nx-anonymous","nx-anonymous"], …}
GET  /v1/security/roles/pr-dup → "privileges": ["nx-healthcheck-read"], "roles": ["nx-anonymous"]

POST /v1/security/users {"userId":"pu-dup","roles":["nx-anonymous","nx-anonymous"], …}
GET  /v1/security/users?userId=pu-dup → "roles": ["nx-anonymous"]
```

The CRDs accept repeated entries: none of these lists is `listType=set`.
The up-to-date checks compare with `AreStringSlicesEqual`, a *multiset*
equality (it counts repeated entries), and
`[a, a] ≠ [a]` as multisets. A Role with `privileges: [a, a]` is therefore
reported out of date on every poll and updated forever. A repeated entry is
easy to get when the list is assembled by a Composition or a template.

The same Nexus instance keeps repeated privilege `actions` and routing rule
`matchers` (`"actions": ["READ", "READ"]`), so multiset equality is right for
those, and they are not changed.

## Fix

Compare `Role.privileges`, `Role.roles` and `User.roles` with
`AreSlicesEqualDeDuped`, which is set equality.

## Proof that the fix holds

Let `L` be the spec list and `N` the list Nexus reports after storing the
request. The request carries `L` (or, when `L` is unset, the observed list,
which is not compared).
Nexus stores `set(L)` and reports a list `N` with `set(N) = set(L)`.

- *Convergence.* `AreSlicesEqualDeDuped(L, N)` iff `set(L) = set(N)`,
  which holds. So V1 and V2 hold for the list fields, and the other fields
  are compared as before.
- *Drift is still detected.* If someone changes the list in Nexus to `N'`,
  the check fails iff `set(N') ≠ set(L)`. Since Nexus holds sets,
  `set(N') = set(L)` means Nexus holds exactly what the spec asks for. ∎

## Machine check

`TestProofSetValuedListsConverge` takes every list of length 0 to 4 over a
3-letter alphabet as the spec. It checks convergence against the list stored
as Nexus does, deduplicated, in three orders. It then checks, against every
other such list held in Nexus, that drift is reported exactly when the sets
differ, for each of the three fields. Before the fix, it fails on the first
repeated entry.

```sh
_proofs/run.sh _proofs/controller/iam/set-valued-lists
```
