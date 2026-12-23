# go-long-running

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/golang.go:228 (aggregate error at 265)`.
- Trigger: A method ExportNotes returns google.longrunning.Operation with operation_info.

## Message expected

```text
--sdk_out: sdk: go:
  acme.notes.v1.NoteService.ExportNotes is long-running; the Go backend does not support google.longrunning yet. Leave it out:
    methods:
      acme.notes.v1.NoteService.ExportNotes: {exclude: true}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
