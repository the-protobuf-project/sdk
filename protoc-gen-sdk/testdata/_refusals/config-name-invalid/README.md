# config-name-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:597`
- Triggered by: name: Notes_API.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-name-invalid/sdk.yaml: invalid sdk.yaml:
  name: "Notes_API" must be lower-case letters, digits and dashes, starting with a letter
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
