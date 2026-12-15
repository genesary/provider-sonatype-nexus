# A repository Nexus stores as sent is reported up to date

**Verdict: holds**, under assumption E below. Checked at `69864b3`.

## Statement

For every registered format and repository type, and every spec `s`, let
`r = build(desiredRepo{repo: s})` be the request the controller sends, and
`e` the response Nexus returns after storing `r` as-is (assumption E).
Then `isUpToDate(r, e)` is true: once the controller has applied a spec, it
does not report drift on the next poll.

Code: `internal/controller/content/repository/{handler,payload,convert,diff}.go`,
`format_*.go`.

## Assumption E (echo)

Nexus returns every field of the request with the value sent, adds `format`,
`type` and `url`, and fills the blocks the request leaves out with defaults.
Fields Nexus is known to rewrite or hide are excluded from the comparison
(`unmanagedPaths`, `unreportedPaths`, see `diff.go`). For those fields E is
not needed. The integration tests check E for the rest against a live Nexus
3.96.

## Proof

`isUpToDate` compares `json(r)` to `json(e)` with `fieldsMatch`. By E,
`json(e) ⊇ json(r)` field by field, with equal values on the shared fields,
up to the response type. So the claim reduces to two lemmas:

1. *Reflexivity and monotonicity of `fieldsMatch`*:
   `fieldsMatch(d, o)` holds whenever `o` agrees with `d` on every field `d`
   holds, whatever `o` adds. Proved in
   [`drift-check`](../drift-check/README.md).
2. *The response type holds every field of the request type*. Encoding `r`,
   decoding it into the response type, and encoding again keeps every field
   of `r` with its value. If a request field had no counterpart in the
   response type, the decoded echo would lack it, and the field would never
   match. This is a property of the generated client's types: the check
   below establishes it for every `(format, type)` pair registered, by
   exercising every field of the request type.

By lemma 2, `json(e)` agrees with `json(r)` on every field of `r`. By lemma 1,
`fieldsMatch(json(r), json(e))` holds. ∎

## Machine check

`proof_test.go` walks the handler registry. For each of the 69
`(format, type)` pairs it builds 300 random specs (`randfill`, 30% nil
pointers, up to 3 list items), builds the request, decodes it into the
response type of the pair's `get` function, decorated as in E, and asserts
`isUpToDate`. That is 20,700 cases.
