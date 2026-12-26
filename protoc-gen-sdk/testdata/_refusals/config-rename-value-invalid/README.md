# config-rename-value-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:637`
- Triggered by: naming.rename gives acme.notes.v1.Note the name memo.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rename-value-invalid/sdk.yaml: invalid sdk.yaml:
  naming.rename[acme.notes.v1.Note]: "memo" must be a PascalCase identifier
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
