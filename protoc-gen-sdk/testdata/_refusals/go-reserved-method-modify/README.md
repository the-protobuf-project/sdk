# go-reserved-method-modify

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/golang.go:232 (aggregate error at 265)`.
- Trigger: `methods:` renames GetNote to Modify, a name the Go SDK uses itself.

## Message expected

```text
--sdk_out: sdk: go:
  acme.notes.v1.NoteService.GetNote becomes Notes.Modify, a name the Go SDK uses itself; rename it:
    methods:
      acme.notes.v1.NoteService.GetNote: {name: <Verb>}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
