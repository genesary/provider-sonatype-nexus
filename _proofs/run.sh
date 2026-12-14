#!/usr/bin/env bash
# Runs the machine checks of the proofs under _proofs.
#
# Each check is a Go test file whose first line names the package it runs in:
#
#   //proof:target internal/helpers
#
# The file is overlaid into that package with `go test -overlay`, so it can
# reach unexported identifiers without living next to the code. Only tests
# named TestProof* (the invariant holds) and TestCounterexample* (a witness
# that it does not) are run.
#
# Usage: _proofs/run.sh [proof directory...]   (default: every proof)
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
proofs="${root}/_proofs"

if [[ $# -eq 0 ]]; then
  set -- "${proofs}"
fi

dirs=()
for dir in "$@"; do
  dirs+=("$(realpath "${dir}")")
done

overlay="$(mktemp "${TMPDIR:-/tmp}/proofs-overlay.XXXXXX.json")"
trap 'rm -f "${overlay}"' EXIT

declare -A targets=()
entries=()

while IFS= read -r -d '' file; do
  target="$(sed -n '1s|^//proof:target[[:space:]]*||p' "${file}")"
  if [[ -z "${target}" ]]; then
    echo "${file#"${root}/"}: first line must be //proof:target <package dir>" >&2
    exit 1
  fi

  relative="${file#"${proofs}/"}"
  name="zz_proof_$(tr '/.-' '___' <<<"${relative%_test.go}")_test.go"
  entries+=("\"${root}/${target}/${name}\": \"${file}\"")
  targets["./${target}"]=1
done < <(find "${dirs[@]}" -name '*_test.go' -print0 | sort -z)

if [[ ${#entries[@]} -eq 0 ]]; then
  echo "no proof checks found" >&2
  exit 1
fi

{
  printf '{"Replace": {'
  (IFS=,; printf '%s' "${entries[*]}")
  printf '}}\n'
} >"${overlay}"

cd "${root}"
go test -count=1 -overlay "${overlay}" -run '^Test(Proof|Counterexample)' "${!targets[@]}"
