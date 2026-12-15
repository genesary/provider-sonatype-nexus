# Adding the finalizer keeps the status Observe recorded

**Verdict: holds.** Checked at `69864b3`.

## Statement

For every managed resource kind `K` of the provider and every object `o` of
kind `K` without the managed finalizer, if
`statusPreservingFinalizer.AddFinalizer(ctx, o)` returns nil, then `o.Status`
afterwards is deeply equal to `o.Status` before the call.

Code: `internal/helpers/finalizer.go`.

## Proof

`AddFinalizer` deep-copies `o` into `before`, calls the API finalizer, which
replaces `o` with the API server's copy, then calls `restoreStatus(o, before)`.

`restoreStatus` sets `o.Status ← before.Status` unless one of its guards
returns early. `before` comes from `o.DeepCopyObject()`, so it is a non-nil
pointer of the same dynamic type as `o`. The remaining guards return early
only when `*o` is not a struct or has no settable field named `Status`.

Lemma: every managed kind is a struct with an exported `Status` field. The
check enumerates every type registered by `apis.AddToScheme` that implements
`resource.Managed` and asserts it. Exported fields of an addressable struct
are settable, and `target.Elem()` of a pointer is addressable. So no guard
fires and the assignment runs. `reflect.Value.Set` copies the value, and
`before` is a deep copy, so `o.Status` is deeply equal to the status before
the call. ∎

When `o` already has the finalizer, `AddFinalizer` returns before touching
`o`, so the status is trivially unchanged.

## Machine check

`proof_test.go` enumerates the scheme, asserts the lemma for each managed
kind, and for each one runs `restoreStatus` on an object whose status was
wiped, checking that a condition and the whole status come back.
