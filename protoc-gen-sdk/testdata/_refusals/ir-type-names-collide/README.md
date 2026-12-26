# ir-type-names-collide

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:521`
- Triggered by: two packages declare Note and GetNoteRequest; the SDK puts them in one namespace (lang=ir, python, typescript, rust; Go keeps one package each and does not fail).

## Message expected (ERROR.txt)

Modes ir, python-off, python-gapic, typescript-off, typescript-gapic, rust-off, rust-gapic:

```
--sdk_out: sdk: type names collide in the SDK's one namespace:
  GetNoteRequest is declared by acme.memo.v1.GetNoteRequest, acme.notes.v1.GetNoteRequest
  Note is declared by acme.memo.v1.Note, acme.notes.v1.Note
resolve each in sdk.yaml, either with a prefix for one package's colliding names:
  naming:
    collisions:
      - {package: <proto package>, prefix: <Prefix>}
or by renaming one type:
  naming:
    rename:
      <full name>: <NewName>
```

Modes go-off, go-gapic:

```
--sdk_out: sdk: services acme.notes.v1.NoteService and acme.memo.v1.MemoService both take the client field Notes; set name: on one in sdk.yaml
```

The modes differ as shown: the check applies only where the backend flattens the namespace or reserves the name.
