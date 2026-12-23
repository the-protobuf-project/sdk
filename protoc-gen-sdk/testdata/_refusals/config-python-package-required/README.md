# config-python-package-required

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/python.go:58`
- Triggered by: languages.python has no package (and a module, so only this site fires).

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-python-package-required/sdk.yaml: invalid sdk.yaml:
  languages.python.package: required
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
