# typescript-nested-service-clash

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/typescript.go:216 and 221 (aggregate error at 227)`.
- Trigger: NoteService nests ArchiveService (`nest: [Archive]`, `name: Archive`) and `methods:` renames GetNote to Archive, so one service has a method and a nested service of the same name.

## Message expected

```text
--sdk_out: sdk: typescript:
  Notes has both a method and a nested service named archive
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
