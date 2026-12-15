# The spec field that names a Nexus object is required and immutable

**Verdict: holds.** Checked at `69864b3`.

## Statement

For every kind whose external name is seeded by
`helpers.WithSpecExternalName(kube, func(cr) string { return cr.Spec.ForProvider.F })`,
the CRD makes `spec.forProvider.F` required and rejects any update that
changes it (`x-kubernetes-validations: self == oldSelf`).

| Kind | F |
|---|---|
| CleanupPolicy, ContentSelector, Repository, RoutingRule | `name` |
| LDAP, Privilege | `name` |
| Role | `id` |
| User | `userId` |
| BlobStore, Script, Task | `name` |

The kinds named by an identifier Nexus assigns, Capability and
SecuritySSLTruststore, use `WithServerAssignedExternalName` instead.

## Consequence

The controllers read the Nexus identifier as
`helpers.ExternalNameOr(cr, cr.Spec.ForProvider.F)`, or `F` first for
Repository. Since `F` never changes after creation, the identifier only
changes if someone edits the `crossplane.io/external-name` annotation. A spec
edit can therefore never make a controller observe, update or delete a
different Nexus object than the one it created.

## Proof

A CEL transition rule (`oldSelf`) runs on every update where the field is
present in both the old and the new object. A required field is present in
every stored object, so the rule runs on every update and admits only
`new = old`. Creation is not an update, so it accepts any value. The check
verifies, for each row:

1. the controller's `WithSpecExternalName` closure returns
   `cr.Spec.ForProvider.<GoField>`, by reading its source file;
2. the CRD in `package/crds` lists the field in `forProvider.required`;
3. the field schema carries the rule `self == oldSelf`.

## Machine check

`proof_test.go`.
