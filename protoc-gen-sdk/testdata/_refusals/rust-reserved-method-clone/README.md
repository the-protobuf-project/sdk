# rust-reserved-method-clone

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/rust.go:192 (aggregate error at 208)`.
- Trigger: `methods:` renames GetNote to Clone, which becomes the Rust name `clone`.

## Message expected

```text
--sdk_out: sdk: rust:
  acme.notes.v1.NoteService.GetNote becomes Notes.clone, a name the Rust SDK uses itself; rename it:
    methods:
      acme.notes.v1.NoteService.GetNote: {name: <Verb>}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
