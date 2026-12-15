# Documents come from the source the spec names, and the cache never crosses endpoints

**Verdict: holds.** Checked at `69864b3`.

## Statements

For a `Source s` and an owner whose connection Secret is `C`:

- **D1 (precedence).** `s.Read` returns `*s.Inline` when it is set, without
  reading anything. Otherwise it reads the Secret `s.From.SecretRef` when it
  is set, without fetching. Otherwise it fetches `s.From.EndpointURL`. With
  none of them it fails with `ErrNoSource`.
- **D2 (cache scope).** When the fetch fails, `Read` returns the document
  cached in `C` only if `C` records the same endpoint
  (`C[endpointUrl] = sha256(url)`), or records none (written before the key
  existed). It never returns a document recorded for another endpoint.
- **D3 (honest record).** The `ConnectionDetails` `Read` returns record
  `endpointUrl = sha256(url)` only for a document fetched from `url` now, or
  cached with that same record. An unrecorded cache hit is returned without
  the key, so it never becomes trusted.
- **D4 (no URL in the Secret).** `ConnectionDetails` never contain the
  endpoint URL itself, only its SHA-256.

Code: `internal/document/document.go`.

## Proof

*D1.* The `switch` in `Read` tests `Inline`, then `From`/no-source, then
`SecretRef`, in that order, and returns in each branch. The fetch comes after
the `switch`, so it runs only when no case matched: `Inline` is nil, `From`
is non-nil, `SecretRef` is nil, and `EndpointURL` is non-nil.

*D2.* After a failed fetch, `readCache` reads `C[endpointUrl]`. If it is
present and differs from `endpointID()`, `readCache` fails, and `Read`
returns the endpoint error. Otherwise `recorded` is whether it was present,
and the cached data is returned. That is a recorded match or a legacy cache.

*D3.* `parse` always records `endpointKey: endpointID()`. For a fresh fetch
that is the truth. For a cache hit with `recorded = true`, D2 shows the
record equals `endpointID()`. For `recorded = false`, `Read` deletes the key.

*D4.* The only values written are `data` and `endpointID()`, the hex SHA-256
of the URL. ∎

## Machine check

`proof_test.go` enumerates every combination of: inline set or not; secret
ref set or not; endpoint set or not; endpoint up or down; cache absent,
recorded for this endpoint, recorded for another one, or legacy. It checks
D1–D4 on each.
