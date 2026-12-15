# An S3 blob store converges once applied

**Verdict: holds.** It did not hold before this fix: the counterexample below
is from `69864b3`.

## Statement

For every BlobStore spec of type S3, once Nexus has stored
`generateS3BlobStore(spec)`, `isS3BlobStoreUpToDate` holds on the
observation `generateS3BlobStoreObservation` builds from what Nexus reports.

Code: `internal/controller/instance/blobstore/blobstore.go`.

## Counterexample

`s3Config.prefix: ""`. The request sends `prefix: ""`. Whatever Nexus
reports, an empty prefix, `null`, or no field, the observation sets
`BucketPrefix` only when the reported prefix is non-empty, so it stays nil.
The check then runs `matchesOptionalString(&"", nil)`, which is false.
The blob store is reported out of date and updated on every poll, for any
behaviour of Nexus.

`s3Config.region: ""` takes the same path, through `BucketRegion`, whenever
Nexus keeps the empty region it was sent.

The CRD accepts both: neither field has a `MinLength`.

## Fix

The observation drops empty values, so the check compares a set optional
string with the empty string when nothing is observed:
`desired == nil || *desired == ptr.Deref(observed, "")`.

## Proof that the fix holds

Write `o(v)` for the observed pointer built from a reported value `v`: nil
if `v = ""`, `&v` otherwise. The fixed check is
`m(d, o(v)) = (d = nil) ∨ (*d = deref(o(v), ""))`, and
`deref(o(v), "") = v` for every `v`, empty or not. So for a set `d`, the
check holds iff `*d = v`: it holds when Nexus reports the value sent, and
fails when Nexus reports another one, so drift is still detected. For an
unset `d` it holds, as before. ∎

## Machine check

`TestProofS3Converges` takes random blob store specs, with prefix and region
each unset, empty, or set. It echoes the request as Nexus reports it, with an
empty prefix either kept or dropped, and checks convergence. It then checks
that a prefix or region other than the one sent is reported as drift exactly
when the spec sets a different one. Before the fix, it fails on the first
empty region.

```sh
_proofs/run.sh _proofs/controller/blobstore/s3-convergence
```
