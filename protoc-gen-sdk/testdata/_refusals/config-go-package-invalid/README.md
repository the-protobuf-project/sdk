# config-go-package-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:663`
- Triggered by: languages.go.package: Notes-Go.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-go-package-invalid/sdk.yaml: invalid sdk.yaml:
  languages.go.package: "Notes-Go" is not a Go package name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
