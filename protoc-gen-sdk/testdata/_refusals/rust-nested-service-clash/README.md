# rust-nested-service-clash

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/rust.go:197 and 202 (aggregate error at 208)`.
- Trigger: NoteService nests ArchiveService (`nest: [Archive]`, `name: Archive`) and `methods:` renames GetNote to Archive, so one service has a method and a nested service of the same name.

## Message expected

```text
--sdk_out: sdk: rust:
  Notes has both a method and a nested service named archive
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
