# Document parsers are idempotent

**Verdict: holds** for `ParseCertificate` and `ParseIdPMetadata`. It did not
hold for `ParseIdPMetadata` before this fix: the counterexample below is from
`69864b3`.

## Statement

`document.Source.Parse` must accept its own output: the cache stores what
`Parse` returned, and `Read` parses it again when falling back on the
cache. For the cache to give back the document Nexus accepted, `Parse` must
also return its input unchanged on its own output. For every `x` with
`P(x) = (y, nil)`:

- **I1.** `P(y) = (y, nil)`.

`ParseIdPMetadata` also documents a stronger contract:

- **I2.** Its output has no leading or trailing whitespace and no byte order
  mark.

Code: `internal/clients/instance/securityssltruststore.go`
(`ParseCertificate`), `internal/clients/iam/saml.go` (`ParseIdPMetadata`),
`internal/document/document.go` (`Source.Parse`).

## ParseCertificate: proof of I1

`y = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})`, where
`der` parsed as an X.509 certificate. `pem.Decode(y)` returns the same type
and bytes with no headers and an empty rest: PEM encoding round-trips. That
block is the first, of type `CERTIFICATE`, and its bytes parse, so
`P(y) = EncodeToMemory(same block) = y`. ∎

## ParseIdPMetadata: counterexample to I1 and I2

`ParseIdPMetadata` removes **one** leading UTF-8 byte order mark, then
whitespace. U+FEFF is not whitespace (`unicode.IsSpace` is false), and Go's
XML decoder accepts it as character data before the root element. So:

| input `x` | `P(x)` | `P(P(x))` |
|---|---|---|
| `BOM BOM <md:EntityDescriptor …/>` | `BOM <md:…/>` | `<md:…/>` |
| `␠BOM <md:EntityDescriptor …/>` | `BOM <md:…/>` | `<md:…/>` |

Both inputs are accepted, the first output still starts with a byte order
mark (I2 fails), and parsing it again changes it (I1 fails). The controller
sends `P(x)` to Nexus and caches it. After a fallback on the cache it applies
`P(P(x))`, a different document whose digest differs from the one Nexus
reports, which triggers a needless update.

## Fix

Trim every leading and trailing rune that is whitespace or U+FEFF:
`bytes.TrimFunc(data, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })`.

## Proof that the fix holds

Let `T` be that trim. `T(T(d)) = T(d)`, since `T(d)` starts and ends with a
rune outside the trimmed class (or is empty). The rest of the function only
checks `T(d)`, by UTF-8 validity and the namespace of its root element, and
returns it unchanged. So `P(x) = (T(x), nil)` implies `T(T(x)) = T(x)` passes
the same checks: `P(T(x)) = (T(x), nil)` (I1). `T(x)` starts and ends
outside the class, so it carries no leading or trailing BOM or whitespace
(I2). ∎

## Machine check

`ParseCertificate`: `instance_proof_test.go` checks I1 on generated
certificates wrapped in every combination of leading text, a private key
block, CRLF line endings and trailing certificates.

`ParseIdPMetadata`: `iam_proof_test.go` checks I1 and I2 on 200,000 inputs:
two valid metadata documents, one holding a BOM as character data, wrapped in
random runs of BOMs, ASCII and Unicode whitespace, comments, XML declarations
and stray text. Before the fix, it fails within the first few inputs.

```sh
_proofs/run.sh _proofs/document/parse-idempotence
```
