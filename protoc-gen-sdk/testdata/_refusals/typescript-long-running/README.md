# typescript-long-running

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/typescript.go:208 (aggregate error at 227)`.
- Trigger: A method ExportNotes returns google.longrunning.Operation with operation_info.

## Message expected

```text
--sdk_out: sdk: typescript:
  acme.notes.v1.NoteService.ExportNotes is long-running; the TypeScript backend does not support google.longrunning yet. Leave it out:
    methods:
      acme.notes.v1.NoteService.ExportNotes: {exclude: true}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
