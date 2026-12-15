# Response bodies are read up to a fixed size

**Verdict: holds.** Checked at `69864b3`.

## Statements

Let `M = MaxResponseBytes` and `n` the length of a response body.

- **L1.** Reading a Nexus API response through `limitedBody` yields exactly
  the body when `n ≤ M`, ending with the underlying reader's own result. When
  `n > M`, it yields at most `M + 1` bytes, then an error naming
  `ErrResponseTooLarge`, on that read and on every later one.
- **L2.** `ReadLimited(r, limit)` returns the full content when
  `n ≤ limit`, and an error with no data otherwise. It reads at most
  `limit + 1` bytes.
- **L3.** `ErrorBody(r)` returns valid UTF-8 of at most
  `MaxErrorBodyBytes + 3` bytes, and reads at most `MaxErrorBodyBytes + 1`.

Code: `internal/clients/nexus/api.go` (`limitedBody`), `http.go`.

## Proof of L1

Invariant: after each `Read`, `remaining = M − delivered`, where `delivered`
counts the bytes returned so far. It holds initially, and each `Read`
subtracts what it returns.

- While `remaining ≥ 0`, the buffer is cut to `remaining + 1` bytes, so one
  call returns at most `remaining + 1` bytes and leaves `remaining ≥ −1`.
  Hence `delivered ≤ M + 1` always.
- If `n ≤ M`, `delivered ≤ n ≤ M` keeps `remaining ≥ 0`, so no error is
  produced by `limitedBody`, and the underlying `(read, err)` is passed
  through. `io.Reader` delivers all `n` bytes before `EOF`.
- If `n > M`, the reader keeps getting buffers of at least one byte while
  `remaining ≥ 0`, so it eventually reads byte `M + 1`. Then
  `remaining = −1 < 0` and the read returns the error. Every later read hits
  the `remaining < 0` guard first. ∎

## Proof of L2

`io.LimitReader(r, limit + 1)` yields `min(n, limit + 1)` bytes, which
`ReadAll` collects. That is `> limit` iff `n > limit`. ∎

## Proof of L3

At most `MaxErrorBodyBytes + 1` bytes are read and truncated to
`MaxErrorBodyBytes`. `strings.ToValidUTF8` with an empty replacement only
removes bytes, and returns valid UTF-8. Appending the ASCII `"..."` keeps it
valid and adds 3 bytes. ∎

## Machine check

`proof_test.go` drives `limitedBody` with bodies of length `M − 1`, `M`,
`M + 1` and `2M`, served in chunks of 1, 7, 4096 and 1 MiB, with buffer sizes
of 1, 512, 32 KiB and 9 MiB. It checks L2 at `limit − 1`, `limit`, `limit + 1`
and L3 on random byte strings up to 4 KiB.
