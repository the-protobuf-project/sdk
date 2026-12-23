# errors

Pins `service.v1` error domains and reasons (`error_domain`, `error_reason`). `acme.ledger.v1.ErrorReason` (domain `ledger.acme.example`) uses every field of `error_reason`: `code`, `description`, `fix`, each `detail` kind (`DETAIL_KIND_PRECONDITION_FAILURE`, `BAD_REQUEST`, `RESOURCE_INFO`, and `UNSPECIFIED`), `retryable` and `sentinel`; `CODE_ONLY` has a code and nothing else. `acme.audit.v1.ErrorReason` (domain `audit.acme.example`) has the same reason name `ACCOUNT_FROZEN` as the ledger, with another code. `acme.ledger.v1.LegacyReason` (domain `legacy.acme.example`) is left out by `errors.domains`. `sdk.yaml` has `errors.rename` for both `ACCOUNT_FROZEN` (by `domain/REASON`) and for `RATE_LIMITED` (plain).

## Files

- `proto/acme/ledger/v1/errors.proto`: two domains.
- `proto/acme/ledger/v1/ledger.proto`, `proto/acme/audit/v1/audit.proto`: a service each (the audit file also holds its enum).
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-D warnings` reports nothing. No warning is intended.

## Old plugin (lang=ir)

`errors` has two domains, `audit.acme.example` then `ledger.acme.example`; `legacy.acme.example` is absent. Reason `name` follows `errors.rename` (`LedgerFrozen`, `AuditFrozen`, `Throttled`), the rest are CamelCase of the reason (`InvalidAmount`, `CodeOnly`); `detail` is the google.rpc type (`PreconditionFailure`, `BadRequest`, `ResourceInfo`; none for `UNSPECIFIED`); `retryable` is set on `Throttled` and `TransferConflict`. `sentinel` is not in the IR.

Refusals found while building the case (the case itself avoids each):

- A value of an `error_domain` enum with no `error_reason` option: `sdk: acme.ledger.v1.ERROR_REASON_UNANNOTATED: every reason of an error_domain enum needs (service.v1.error_reason) with a code`.
- An option with no `code`: `sdk: acme.ledger.v1.ERROR_REASON_CODE_ONLY: code "" is not a google.rpc.Code name`.
- Same reason in two domains without `errors.rename`: `sdk: error reasons ACCOUNT_FROZEN (audit.acme.example) and ACCOUNT_FROZEN (ledger.acme.example) both become sentinel AccountFrozen; rename one, by domain/reason:` followed by a YAML hint.
- An `errors.rename` key that matches no reason, and an `errors.domains` entry that matches no domain, are accepted without a message.
