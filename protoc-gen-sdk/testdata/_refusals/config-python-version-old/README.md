# config-python-version-old

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/python.go:71`
- Triggered by: languages.python.python_version: 3.9.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-python-version-old/sdk.yaml: invalid sdk.yaml:
  languages.python.python_version: 3.9 is older than 3.10, the oldest the SDK supports
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
