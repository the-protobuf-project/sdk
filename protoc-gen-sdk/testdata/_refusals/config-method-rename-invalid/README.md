# config-method-rename-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:650`
- Triggered by: methods[...GetNote].name: fetch.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-method-rename-invalid/sdk.yaml: invalid sdk.yaml:
  methods[acme.notes.v1.NoteService.GetNote].name: "fetch" must be a PascalCase identifier
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
