# ir-method-name-collide

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:720`
- Triggered by: methods: renames the custom method FetchNote to Get, the name the standard Get method GetNote already has.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote and acme.notes.v1.NoteService.FetchNote both become Notes.Get; rename one in sdk.yaml:
  methods:
    acme.notes.v1.NoteService.FetchNote: {name: <Verb>}
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
