# config-rename-name-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:634`
- Triggered by: naming.rename has the key Note, not a full name.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rename-name-invalid/sdk.yaml: invalid sdk.yaml:
  naming.rename: "Note" is not a full proto name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
