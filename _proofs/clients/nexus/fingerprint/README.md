# Credential fingerprints change exactly when what they cover changes

**Verdict: holds**, assuming SHA-256 is collision resistant. Checked at `69864b3`.

## Statement

Let `F(spec, s₁…sₙ)` be `CredentialsFingerprint(ctx, kube, ns, spec, s₁…sₙ)`.

- **F1.** `F = ""` iff `spec` is the nil interface and every selector is nil.
- **F2.** Otherwise `F` is a function of the JSON of `spec` and, for each
  position `i`, of `(namespace, name, key, uid, resourceVersion)` of the
  Secret `sᵢ` names, or of nil. It is the same across reads that see the
  same Secrets.
- **F3.** Changing any of those inputs changes `F`. In particular, every
  write to a referenced Secret changes its `resourceVersion` and so `F`.
  Recreating the Secret changes its `uid`. Pointing a selector at another
  key or Secret changes `F` even when the content is equal.

Code: `internal/clients/nexus/fingerprint.go`.

## Consequence

Controllers record `F` when they apply credentials, and report drift when
the current `F` differs. By F3, every change to a referenced Secret is
re-applied on the next poll. By F2, an unchanged Secret is never re-applied.
By F1, a resource that references no credentials records nothing, and an
empty status field matches.

## Proof

*F1.* `referenced` starts as `spec != nil` and becomes true on the first
non-nil selector. If it stays false the function returns `""`. Otherwise it
returns the hex SHA-256 of a JSON document, 64 characters, never `""`.

*F2.* The JSON document is
`{"secrets":[e₁…eₙ],"spec":spec}`, where `eᵢ` is `null` for a nil selector
and the identity tuple otherwise. `encoding/json` is deterministic: struct
fields in declaration order, map keys sorted. So equal inputs give equal
bytes and equal digests.

*F3.* The encoding is injective on these inputs: a JSON array keeps the
position and arity of each entry, strings are quoted and escaped, so field
boundaries cannot shift, and `spec` is the last field. Distinct inputs give
distinct documents, and SHA-256 collision resistance gives distinct digests.
The API server bumps `resourceVersion` on every write to an object and
assigns a fresh `uid` on creation. ∎

## Machine check

`proof_test.go` checks F1 on all nil inputs, F2 by fingerprinting twice, and
F3 by perturbing each identity field, the selector position, the selector
key, and the Secret's content through an update.
