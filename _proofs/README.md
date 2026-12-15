# Invariant proofs

Each directory states one invariant the code relies on without enforcing it
by type, proves it or refutes it, and carries a machine check. Proofs are
grouped by the package they are about, mirroring `internal/` and `apis/`.

## Layout

```
_proofs/
├── run.sh                    runs every machine check, or those under the given directories
├── <area>/<invariant>/
│   ├── README.md             statement, code covered, proof or counterexample, fix
│   └── *_test.go             machine check; first line: //proof:target <package dir>
```

A check runs inside the package it names, through `go test -overlay`, so it
can use unexported identifiers without living next to the code. Go ignores
directories starting with `_`, so `go build ./...`, `go test ./...` and the
linters never see these files.

```sh
_proofs/run.sh                    # every check
_proofs/run.sh _proofs/<area>     # those under one directory
GOFLAGS=-v _proofs/run.sh         # with the name of each test
```

Tests named `TestProof*` check that an invariant holds. Tests named
`TestCounterexample*` reproduce a violation, and fail once it is fixed. A fix
replaces its counterexample with a `TestProof*` showing the invariant holds.

## Index

Every invariant holds as of `b9c46e7`.

| Area | Invariant | Verdict |
|---|---|---|
| helpers | [Slice equality is multiset / set equality](helpers/slice-equality/README.md) | holds |
| helpers | [ClampInt32 saturates](helpers/clamp-int32/README.md) | holds |
| helpers | [Poll intervals stay in bounds, the jitter hook never panics](helpers/poll-interval/README.md) | holds¹ |
| helpers | [Adding the finalizer keeps the observed status](helpers/finalizer-status/README.md) | holds |
| helpers | [A gated setup error stops the manager without blocking](helpers/gated-setup/README.md) | holds |
| apis | [Spec identifiers are required and immutable](apis/spec-identifiers/README.md) | holds |
| controller | [Every managed kind has one controller, gated on its CRD](controller/registry/README.md) | holds |
| clients/nexus | [Retries are bounded, short, idempotent](clients/nexus/retry/README.md) | holds |
| clients/nexus | [Response bodies are size-limited](clients/nexus/response-limits/README.md) | holds |
| clients/nexus | [Nexus credentials only go to the Nexus origin](clients/nexus/credential-origin/README.md) | holds |
| clients/nexus | [Redacted URL errors hold no userinfo](clients/nexus/url-redaction/README.md) | holds, fixed in #101 |
| clients/nexus | [Memoized Secret reads are consistent](clients/nexus/secret-memo/README.md) | holds |
| clients/nexus | [Credential fingerprints track their inputs](clients/nexus/fingerprint/README.md) | holds² |
| document | [Source precedence; the cache never crosses endpoints](document/source-and-cache/README.md) | holds |
| document | [Document parsers are idempotent](document/parse-idempotence/README.md) | holds, fixed in #103 |
| resolve | [Self is excluded; unset lists stay unset](resolve/names-self-and-unset/README.md) | holds |
| resolve | [Unready targets keep their reference](resolve/names-unready-refs-kept/README.md) | holds, fixed in #102 |
| controller | [Unset lists are not managed, empty ones are](controller/unset-lists/README.md) | holds |
| controller/repository | [The drift check is reflexive and one-way](controller/repository/drift-check/README.md) | holds |
| controller/repository | [An echoed repository is up to date](controller/repository/round-trip/README.md) | holds³ |
| controller | [Settings and content kinds converge](controller/settings-convergence/README.md) | holds³ |
| controller/iam | [Role and User lists converge](controller/iam/set-valued-lists/README.md) | holds, fixed in #99 |
| controller/iam | [A wildcard privilege converges](controller/iam/wildcard-privilege-actions/README.md) | holds, fixed in #100 |
| controller/cleanuppolicy | [The retain count converges](controller/cleanuppolicy/retain-convergence/README.md) | holds, fixed in #97 |
| controller/blobstore | [An S3 blob store converges](controller/blobstore/s3-convergence/README.md) | holds, fixed in #96 |
| controller/blobstore | [Every S3 setting reaches Nexus](controller/blobstore/s3-settings-applied/README.md) | holds, fixed in #95 |

1. For the inputs the provider passes. Called directly with a negative
   percentage and a negative interval, the hook panics. No caller does that.
2. Assuming SHA-256 is collision resistant.
3. Assuming Nexus reports back what it stored. The deviations of Nexus 3.96
   from that assumption are the counterexamples of the same area.

## Evidence from a live Nexus

The claims about Nexus behaviour were checked against
`docker.io/sonatype/nexus3:3.96.0`, the version the integration tests use:
deduplication of role and user lists, kept duplicates in privilege actions,
routing rule matchers, realm lists and group members, dropped wildcard
actions, and the rejected empty File blob store path. Each README quotes the
requests and responses it relies on.

## Evidence from a live Nexus

The claims about Nexus behaviour were checked against
`docker.io/sonatype/nexus3:3.96.0`, the version the integration tests use:
deduplication of role and user lists, kept duplicates in privilege actions,
routing rule matchers, realm lists and group members, dropped wildcard
actions, and the rejected empty File blob store path. Each README quotes the
requests and responses it relies on.
