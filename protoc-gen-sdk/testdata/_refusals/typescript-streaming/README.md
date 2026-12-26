# typescript-streaming

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/typescript.go:206 (reported by the aggregate error at 227)`.
- Trigger: GetNote returns `stream Note` (server streaming); no `methods:` exclude in sdk.yaml.

## Message expected

```text
--sdk_out: sdk: typescript:
  acme.notes.v1.NoteService.GetNote is server-streaming; the TypeScript backend generates unary methods only. Leave it out:
    methods:
      acme.notes.v1.NoteService.GetNote: {exclude: true}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
