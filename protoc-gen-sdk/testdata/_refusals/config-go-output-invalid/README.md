# config-go-output-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:660`
- Triggered by: languages.go.output: full.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-go-output-invalid/sdk.yaml: invalid sdk.yaml:
  languages.go.output: "full" is not one of types, grpc, sdk
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
