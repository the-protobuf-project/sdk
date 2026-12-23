# config-timeout-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:677`
- Triggered by: client.timeout: soon.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-timeout-invalid/sdk.yaml: invalid sdk.yaml:
  client.timeout: time: invalid duration "soon"
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
