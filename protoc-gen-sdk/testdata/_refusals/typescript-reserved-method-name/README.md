# typescript-reserved-method-name

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/typescript.go:211 (aggregate error at 227)`.
- Trigger: `methods:` renames GetNote to WithOptions, a name the TypeScript SDK's service type declares itself.

## Message expected

```text
--sdk_out: sdk: typescript:
  acme.notes.v1.NoteService.GetNote becomes Notes.withOptions, a name the TypeScript SDK uses itself; rename it:
    methods:
      acme.notes.v1.NoteService.GetNote: {name: <Verb>}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
