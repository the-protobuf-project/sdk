# config-python-package-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/python.go:60`
- Triggered by: languages.python.package: -notes.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-python-package-invalid/sdk.yaml: invalid sdk.yaml:
  languages.python.package: "-notes" is not a PyPI distribution name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
