# config-python-version-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/python.go:69`
- Triggered by: languages.python.python_version: 4.0.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-python-version-invalid/sdk.yaml: invalid sdk.yaml:
  languages.python.python_version: "4.0" is not 3.<minor>
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
