# go-reason-sentinel-clash

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/golang.go:259 (aggregate error at 265)`.
- Trigger: An error reason NOT_FOUND in domain ledger.acme.example would be sentinel ErrNotFound, which is the status code sentinel.

## Message expected

```text
--sdk_out: sdk: go:
  error reason NOT_FOUND (ledger.acme.example) would be sentinel ErrNotFound, which is a status code's sentinel; rename it:
    errors:
      rename:
        NOT_FOUND: <Name>
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
