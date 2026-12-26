# config-go-module-required

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:655`
- Triggered by: languages.go has no module.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-go-module-required/sdk.yaml: invalid sdk.yaml:
  languages.go.module: required
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
