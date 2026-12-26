# backend-sandbox-compose-directory

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/pipeline/pipeline.go:211`.
- Trigger: publish.sandbox.compose is `.`, a directory: config.Load only stats it, then ReadFile fails. A missing file is refused earlier by plugin/config/config.go:474 (not a backend site), so a directory is how the backend site is reached. All four backends call pipeline.Files; go-off is used.

## Message expected

```text
--sdk_out: sdk: sandbox: read <TMP>/stage/_refusals/backend-sandbox-compose-directory: is a directory
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
