# Nexus credentials only go to the configured scheme and host

**Verdict: holds.** Checked at `69864b3`.

## Statement

Let `u = ParseURL(creds.URL)`. For every request the client built by
`NewClient(creds)` sends, including requests that follow redirects, the
`Authorization` header carries the Nexus credentials only if the request URL
has scheme `u.Scheme` and host `u.Host`.

Code: `internal/clients/nexus/api.go` (`NewClient`, `apiTransport`).

## Proof

The generated client never sets `Authorization` itself: `NewClient` gives it
no auth configuration, and the context carries none. So a request reaches
`http.Client.Do` without the header.

`http.Client` follows redirects by building new requests whose headers are
copied from the *initial* request (`makeHeadersCopier` snapshots
`ireq.Header`). That copy has no `Authorization`, as the client never
received one: `apiTransport` adds it to a clone, so the original is never
mutated. Every request, original or redirected, goes through
`apiTransport.RoundTrip`, which adds the credentials only when
`req.URL.Scheme == t.scheme && req.URL.Host == t.host`. A redirect from
`https://nexus` to `http://nexus` changes the scheme, and a redirect to
another host or port changes the host. Neither gets the credentials. ∎

## Machine check

`proof_test.go` runs a client against two test servers: Nexus, which
redirects, and another host. It checks that only requests to the Nexus origin
carry the credentials, and that `apiTransport` withholds them from a
same-host request with another scheme.

## Contrast

The document fetcher (`internal/document`) sets the header on the request
itself, and Go's redirect policy forwards it to the same host on any scheme.
See [`document/endpoint-credentials-no-downgrade`](../../../document/endpoint-credentials-no-downgrade/README.md).
