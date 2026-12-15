# Settings and content kinds converge once applied

**Verdict: holds** for the kinds below, under assumption E, except for the
cases split out as counterexamples. Checked at `69864b3`.

## Statement

For each kind below and every spec, after Nexus stores the request the
controller sends, and reports it back (assumption E), the kind's up-to-date
check holds. A spec that has been applied is not updated again.

| Kind | Request | Check |
|---|---|---|
| EmailConfiguration | `GenerateEmailConfigurationUpdate` | `IsEmailConfigurationUpToDate` |
| IQServerConfiguration | `GenerateIQServerUpdate` | `IsIQServerUpToDate` |
| HTTPClient | `GenerateHTTPSettingsUpdate` | `IsHTTPSettingsUpToDate` |
| Capability | `GenerateCapabilityUpdate` | `IsCapabilityUpToDate` |
| AnonymousAccess | `GenerateAnonymousAccessSettings` | `IsAnonymousAccessUpToDate` |
| UserTokenConfiguration | `GenerateUserTokenConfiguration` | `IsUserTokenConfigUpToDate` |
| Privilege, every type | `build*Privilege` | `IsPrivilegeUpToDate` |
| RoutingRule | `GenerateRoutingRule` | `IsRoutingRuleUpToDate` |
| ContentSelector | `GenerateContentSelector` | `IsContentSelectorUpToDate` |
| CleanupPolicy | `GenerateCleanupPolicy` | `IsCleanupPolicyUpToDate` |
| BlobStore, File and Azure | `generate{File,Azure}BlobStore` | `is{File,Azure}BlobStoreUpToDate` |

## Assumption E (echo)

Nexus reports every field it was sent with the value sent, adding only the
fields it owns (`type`, `readOnly`, ids). Where Nexus 3.96 is known to
differ, the difference is either already handled by the check or recorded as
a counterexample:

- duplicates in Role and User lists:
  [`iam/set-valued-lists`](../iam/set-valued-lists/README.md);
- actions of a wildcard privilege:
  [`iam/wildcard-privilege-actions`](../iam/wildcard-privilege-actions/README.md);
- cleanup `retain` outside int32:
  [`cleanuppolicy/retain-convergence`](../cleanuppolicy/retain-convergence/README.md);
- empty S3 prefix or region:
  [`blobstore/s3-convergence`](../blobstore/s3-convergence/README.md);
- an empty File blob store path, which Nexus rejects with 400, so it is
  never applied.

The other cases are excluded from the random inputs, and each exclusion is
marked in the check.

## Proof

Each check is a conjunction over fields, of one of three shapes:

1. `deref(spec.f, default) == observed.f`, where the request sends
   `deref(spec.f, default)`. By E, `observed.f` is the value sent.
2. `spec.f == nil || spec.f ≈ observed.f`, where the request sends `spec.f`
   when set. The equivalence `≈` is equality, or multiset equality for
   lists, and holds between a value and itself.
3. A comparison of `generate(spec)` with `generate(observed)` (Email), which
   holds when `observed` is the request echoed, the password aside: it is
   left out of both sides.

Every conjunct holds on the echo, so the conjunction does. For integers sent
clamped (`HTTPClient` timeouts and retries, IQ timeout, Email port), both
sides of the comparison are clamped. The machine check confirms this field
inventory on random specs, rather than trusting it. ∎

## Machine check

`*_proof_test.go` fill 2,000 random specs per kind with `randfill` (5,000 per
blob store type), build the request, echo it through the response type's
JSON decoder, and assert the check. Each file runs in its client package.

## Not covered

Task (`IsTaskUpToDate` normalises schedules and time zones against Nexus
behaviour this echo model does not capture), LDAP, SAML, License, Script,
SecurityRealm, SSRFProtection and SecuritySSLTruststore. Those are covered
by their unit and integration tests, not by a proof here.
