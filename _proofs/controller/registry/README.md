# Every managed kind has one controller, gated on its own CRD

**Verdict: holds.** Checked at `69864b3`.

## Statements

- **R1.** Every type registered by `apis.AddToScheme` that implements
  `resource.Managed` has exactly one entry in `managedControllers`, and every
  entry names such a type.
- **R2.** For every entry, `crdgate.CRDName(gvk)` is the `metadata.name` of the
  CRD in `package/crds` that defines `gvk`. The gate therefore watches the
  CRD that actually serves the kind, and releases its controller once that
  CRD is established. A wrong guess would leave the controller gated forever.
- **R3.** The kind's version is served by that CRD, so `Reconcile` reaches the
  `version.Served` branch and opens the gate.

Code: `internal/controller/register.go`, `internal/controller/crdgate/crdgate.go`.

## Proof

These are finite facts about the build, so the check is the proof:

- R1 compares the set of managed kinds in the scheme with the multiset of GVKs in
  `managedControllers`.
- R2 loads every CRD in `package/crds` and, for each entry, finds the CRD
  whose group and `spec.names.kind` match and compares names.
  `UnsafeGuessKindToResource` and controller-gen pluralise differently in
  general, for example on words ending in `-ss` or `-is`. The check pins
  that they agree on every kind the provider has.
- R3 checks that the CRD has a version with `served: true` named like the
  GVK version.

Adding a kind whose plural the two disagree on makes R2 fail. That is the
point of keeping the check.

## Machine check

`proof_test.go`.
