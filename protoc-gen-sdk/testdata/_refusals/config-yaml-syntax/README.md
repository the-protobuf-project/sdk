# config-yaml-syntax

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:468`
- Triggered by: sdk.yaml is not valid YAML.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-yaml-syntax/sdk.yaml: yaml: line 1: did not find expected ',' or ']'
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
