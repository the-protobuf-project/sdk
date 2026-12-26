# config-sandbox-compose-required

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:605`
- Triggered by: publish.sandbox is set without compose.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-sandbox-compose-required/sdk.yaml: invalid sdk.yaml:
  publish.sandbox.compose: required
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
