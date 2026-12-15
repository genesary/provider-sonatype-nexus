# A memoized Secret reader is indistinguishable from one consistent read

**Verdict: holds.** Checked at `69864b3`.

## Statement

Let `m = MemoizeSecrets(r)`. Within the lifetime of `m`:

- **M1.** Every successful `m.Get(key, s)` of a `*corev1.Secret` fills `s`
  with the Secret `r` returned for `key` on the first successful read of
  that key through `m`. Two values read from the same Secret are therefore
  read from the same version, so a fingerprint computed from one read
  describes the key applied from another.
- **M2.** Mutating a Secret a caller received does not change what later
  callers receive.
- **M3.** Reads of other kinds, and failed reads, are passed through
  unchanged and not cached.
- **M4.** `MemoizeSecrets(m) = m`, so nesting does not split the cache.

Code: `internal/clients/nexus/secrets.go`.

## Proof

`Get` on a Secret returns the cached entry when one exists, copying it into
`s` with `DeepCopyInto`. Otherwise it reads from `r` and, on success only,
caches a `DeepCopy` of the result. By induction on the number of reads of
`key`, the cache entry is the result of the first successful read and is
never mutated: it is only ever the source of `DeepCopyInto`, and callers get
copies (M1, M2). Non-Secret objects take the first branch to `r` without
touching the cache, and a failed read returns before caching (M3).
`MemoizeSecrets` returns its argument when it is already a `*secretMemo` (M4).

`secretMemo` is not safe for concurrent use. Every caller creates one per
reconcile step and uses it from one goroutine, so this is not a gap.

## Machine check

`proof_test.go` reads the same Secret twice through a memo while the
underlying store changes between the reads, mutates the first result, and
checks M1–M4.
