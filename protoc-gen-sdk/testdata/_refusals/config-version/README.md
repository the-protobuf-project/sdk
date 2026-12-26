# config-version

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:594`
- Triggered by: version: 2.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-version/sdk.yaml: invalid sdk.yaml:
  version: 2 is not supported; use 1
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.

sdk.yaml is the base with `version: 2`.
