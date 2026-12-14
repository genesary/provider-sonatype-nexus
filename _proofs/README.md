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
