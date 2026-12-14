# Endpoint credentials are never sent over a weaker scheme

**Verdict: holds.** It did not hold before this fix: the counterexample below
is from `69864b3`.

## Statement

When a document source names an `https` endpoint and endpoint credentials,
the credentials are only ever sent over `https`.

Code: `internal/document/endpoint.go` (`endpointClient`, `fetch`,
`applyCredentials`).

## Counterexample

`fetch` sets `Authorization` (Basic or Bearer) on the request itself and
sends it with `endpointClient`, which follows redirects with Go's default
policy. Go copies `Authorization` to a redirect target when its *host name*
equals the original one, or is a subdomain of it
(`net/http.shouldCopyHeaderOnRedirect`). The comparison ignores scheme and
port.

So `https://docs.example/license` answering `302 Location: http://docs.example/license`
makes the provider send the credentials in clear text to port 80. This
happens with a reverse proxy that rewrites `Location` to `http`. A network
attacker who can't break TLS can then read the credentials, or a server they
control on the plain-text port receives them.

The Nexus API client does not have this flaw, as `apiTransport`
(`internal/clients/nexus`) adds credentials per request after checking
scheme and host.

## Fix

`endpointClient.CheckRedirect` refuses a redirect from `https` to any other
scheme, and keeps Go's limit of 10 redirects.

## Proof that the fix holds

`http.Client` calls `CheckRedirect(req, via)` before following each redirect,
and stops with its error when it returns one. `via[0]` is the original
request. Every request in the chain is either the original or one that
`CheckRedirect` allowed. By induction on the chain, if `via[0]` is `https`,
every request sent is `https`: the original by assumption, and each
redirect because `CheckRedirect` rejects any other scheme for it. Credentials
are only on requests of this chain, so they only travel over `https`. A
source that names an `http` endpoint already sends them in clear text, and
is out of the statement's scope. ∎

## Machine check

`proof_test.go` serves a document over TLS and redirects it, after 0 to 8
`https` hops, to a plain HTTP server on the same host name.
`TestProofEndpointCredentialsNoDowngrade` checks that every such fetch fails
without contacting the plain server, and that an `https → https` redirect
is still followed with the credentials. Before the fix, the plain server
receives `Authorization: Bearer s3cr3t`.

```sh
_proofs/run.sh _proofs/document/endpoint-credentials-no-downgrade
```
