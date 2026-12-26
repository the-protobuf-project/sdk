# go-streaming

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/golang.go:226 (reported by the aggregate error at 265)`.
- Trigger: GetNote returns `stream Note` (server streaming); no `methods:` exclude in sdk.yaml.

## Message expected

```text
--sdk_out: sdk: go:
  acme.notes.v1.NoteService.GetNote is server-streaming; the Go backend generates unary methods only. Leave it out:
    methods:
      acme.notes.v1.NoteService.GetNote: {exclude: true}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
