# Redacted URL errors carry nothing of the URL's userinfo, query or fragment

**Verdict: holds.** It did not hold before this fix: the counterexample below
is from `69864b3`.

## Statement

For every error `err` whose chain holds a `*url.Error` for URL `u`, the
message of `RedactURLError(err)` contains no byte sequence taken from the
userinfo, query or fragment of `u`, beyond what is also in its scheme, host
and path.

Code: `internal/clients/nexus/redact.go`.

## Counterexample

A password that holds a `%` not followed by two hex digits, or an unescaped
`/`, makes the URL unparseable:

```
ParseURL("https://user:s3%crt@nexus.example/") → parse "<redacted>": invalid URL escape "%cr"
ParseURL("https://user:s3/crt@nexus.example/") → parse "<redacted>": invalid port ":s3" after host
```

`redactURL` cannot parse the URL either, so it replaces the whole URL with
`<redacted>`. But the `url.Error` wraps the parser's error, and its message
quotes the offending input: the bad escape, or, when a `/` ends the
authority early, the password read as a port. `RedactURLError` only rewrites
the URL, so those bytes stay in the message, which then reaches conditions,
events and logs.

## Fix

When the URL cannot be parsed, `RedactURLError` removes every quoted string
from the message of the inner error, and from the messages of the wrappers:

```
parse "<redacted>": invalid URL escape
parse "<redacted>": invalid port after host
```

## Proof that the fix holds

Every parse error of `net/url` either is a constant string or includes its
input through `strconv.Quote`, directly or via `%q`: `EscapeError`,
`InvalidHostError`, `invalid port %q after host`, and the
`netip.ParseAddr` error wrapped by `invalid host: %w`. The output of
`strconv.Quote` is matched exactly by `"(?:[^"\\]|\\.)*"`, as it escapes
every `"` and `\` inside. Two cases, after the fix:

1. *`u` parses.* `redactURL` clears `User`, `RawQuery`, `ForceQuery`,
   `Fragment` and `RawFragment`, then re-serialises the URL. That URL
   replaces `u` in the `url.Error` and in the message, so the message keeps
   the scheme, host and path only. A transport error names the host and port
   only.
2. *`u` does not parse.* The URL becomes `<redacted>`, and every quoted
   string is removed from the inner error. What remains are the constant
   parts of the messages, so the message holds no byte of `u`. ∎

A password with an unescaped `/`, `?` or `#` that still parses, such as
`https://user:12/ab@host`, is a different URL: its userinfo is empty and the
rest is path. Case 1 then keeps the path, as for any URL.

## Machine check

`TestProofURLRedaction` searches 200,000 random URLs. The password is drawn from secret letters and from the
characters that change how a URL parses (`%`, `:`, `@`, space, `[`, `]`, `/`
and hex digits). Query and fragment hold secret letters. Each error is checked
bare, wrapped by `fmt.Errorf`, and wrapped by `errors.Wrap`, and no secret
letter may appear in the message, unless it is part of the scheme, host or
path. Before the fix, it finds a leak within the first few URLs.

```sh
_proofs/run.sh _proofs/clients/nexus/url-redaction
```
