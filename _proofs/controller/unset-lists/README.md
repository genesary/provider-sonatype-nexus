# An unset list is not managed, an empty one is

**Verdict: holds.** Checked at `69864b3`.

## Statement

For each list field `L` below, and every spec and observed state:

- **U1 (unset carries).** If the spec leaves `L` unset (nil), an update sends
  the list Nexus holds, as recorded by the last Observe. Nexus replaces the
  whole object on update, so this keeps `L` as it is.
- **U2 (set replaces).** If the spec sets `L`, empty included, an update sends
  exactly that list.
- **U3 (unset is not compared).** If the spec leaves `L` unset, the up-to-date
  check holds whatever list Nexus reports.

| Kind | Fields `L` |
|---|---|
| Repository | `cleanup.policyNames`, `group.memberNames`, `dockerProxy.foreignLayerUrlWhitelist`, `ociProxy.foreignLayerUrlWhitelist` |
| Role | `privileges`, `roles` |
| User | `roles` |
| Privilege | `actions` |

Code: `helpers.SliceOr`, `internal/controller/content/repository/convert.go`
(`cleanup`, `memberNames`, `containerProxyAttributes`),
`internal/clients/iam/{role,user,privilege}.go`.

## Proof

`SliceOr(v, f)` returns `f` iff `v == nil`. Each builder sends
`SliceOr(spec.L, current.L)`, with `current` the last observation on
update. This gives U1 and U2, since `[]` is not nil.

For U3: the repository comparison is one-way over the request built with
`current = nil`, so an unset `L` builds to nil. It is then either left out
(`cleanup` returns nil and the block is omitted) or encoded as an empty or
null array. Both match anything: `valueMatches` returns true on `nil`, and
on an empty array against a missing or empty one. The IAM checks guard
each list comparison with `spec.L != nil`. ∎

## Machine check

`repository_proof_test.go` builds update requests for specs with each list
unset, empty and set, against an observation holding other values, and
checks U1–U3 on the JSON sent. `iam_proof_test.go` does the same for Role
and User. For Privilege, `privilegeClient.Update` computes
`SliceOr(spec.Actions, status.Actions)` and `IsPrivilegeUpToDate` guards with
`spec.Actions != nil`. The proof is the same two lines, checked by reading,
as the client sends the request itself.
