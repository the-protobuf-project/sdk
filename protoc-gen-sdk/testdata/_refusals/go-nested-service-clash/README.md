# go-nested-service-clash

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/golang.go:237 and 242 (aggregate error at 265)`.
- Trigger: NoteService nests ArchiveService (`nest: [Archive]`, `name: Archive`) and `methods:` renames GetNote to Archive, so one service has a method and a nested service of the same name.

## Message expected

```text
--sdk_out: sdk: go:
  Notes has both a method and a nested service named Archive
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
