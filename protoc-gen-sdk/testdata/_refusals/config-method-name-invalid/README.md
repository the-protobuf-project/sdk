# config-method-name-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:647`
- Triggered by: methods has the key GetNote, not package.Service.Method.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-method-name-invalid/sdk.yaml: invalid sdk.yaml:
  methods: "GetNote" is not a full method name (package.Service.Method)
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
