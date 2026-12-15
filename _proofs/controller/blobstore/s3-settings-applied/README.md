# Every S3 setting of the spec reaches Nexus

**Verdict: holds.** It did not hold before this fix: the counterexample below
is from `69864b3`.

## Statement

Every field of `spec.forProvider.s3Config` that is not deprecated is sent to
Nexus on create and update, or the request fails.

Code: `internal/controller/instance/blobstore/blobstore.go`
(`generateS3BlobStore`), `apis/instance/v1alpha1/blobstore_types.go`
(`S3Config`).

## Counterexample

`S3Config` exposes `endpoint`, `forcePathStyle`, `assumeRole`,
`accessKeyIdSecretRef`, `secretAccessKeySecretRef` and
`sessionTokenSecretRef`. Only `expirationDays` is documented as ignored.
`generateS3BlobStore` copies `bucket`, `region` and `prefix` only. For

```yaml
s3Config:
  bucket: artifacts
  endpoint: https://minio.example
  forcePathStyle: true
  accessKeyIdSecretRef: {name: minio, key: user}
  secretAccessKeySecretRef: {name: minio, key: password}
```

the request carries no `advancedBucketConnection` and no `bucketSecurity`.
Nexus then targets AWS instead of the MinIO endpoint, with the credentials of
its own environment. The create fails, or worse, succeeds against another
store. The reconcile reports success either way, and nothing in the status
shows that most of the spec was ignored. The Secrets are never read.

## Fix

`generateS3BlobStore` sends `endpoint` and `forcePathStyle` as
`bucketConfiguration.advancedBucketConnection`, and `assumeRole` as
`bucketSecurity.role`. Create and Update read the three Secrets through one
memoized reader and add their values to `bucketSecurity`. They fail, before
any request, when a Secret cannot be read or a value is empty.

Nexus 3.96.0 reports the endpoint, path style and role back, but replaces
the secret access key and the session token with a placeholder:

```
GET /v1/blobstores/s3/ps3 → "bucketSecurity": {"accessKeyId": "AKIDPROOF", "secretAccessKey": "#~NXRM~PLACEHOLDER~PASSWORD~#", "role": "", "sessionToken": "#~NXRM~PLACEHOLDER~PASSWORD~#"},
                            "advancedBucketConnection": {"endpoint": "http://proofs-minio:9090", "forcePathStyle": true}
```

So the observation records the endpoint, path style and role, and the
up-to-date check compares them. As for Azure, the controller records a
fingerprint of the referenced Secrets when it applies them, and Observe
reports drift when it changes.

## Proof that the fix holds

*Every field is sent.* For each non-deprecated field `f` of `S3Config`, the
fixed `resolveS3BlobStore` writes `f`, or the Secret value `f` references,
to its API counterpart. The check enumerates the fields of `S3Config` by
reflection, so a field added later without a mapping fails it. A failed
Secret read returns an error before the client is called.

*Changes are re-applied.* A change of `endpoint`, `forcePathStyle` or
`assumeRole`, in the spec or in Nexus, makes the observed value differ from
the spec, so Observe reports drift and Update sends the spec. A change to a
referenced Secret changes its `resourceVersion`, and the fingerprint covers
the identity and `resourceVersion` of every referenced Secret. The
fingerprint therefore changes (assuming SHA-256 has no collision), and
Observe reports drift. With unchanged Secrets, the fingerprint equals the one
recorded, so there are no needless updates. ∎

## Machine check

`TestProofS3SettingsApplied` sets every field of `S3Config` by reflection
and checks that each non-deprecated one reaches the request. It checks that
rotating each Secret changes the fingerprint, and that the echoed request is
up to date while a changed endpoint, path style or role is drift. It also
checks that a missing Secret fails before any request.

The fixed controller was also run against Nexus 3.96.0 with an S3 mock
(`adobe/s3mock`) as the endpoint. The blob store was created with the
endpoint, path style and Secret credentials, and observed as up to date.
A changed path style and a rotated Secret were reported as drift, and the
next Update made the blob store up to date again.

```sh
_proofs/run.sh _proofs/controller/blobstore/s3-settings-applied
```
