# config-python-module-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/python.go:63`
- Triggered by: languages.python.module: Acme-Notes.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-python-module-invalid/sdk.yaml: invalid sdk.yaml:
  languages.python.module: "Acme-Notes" is not a lower-case Python module name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
