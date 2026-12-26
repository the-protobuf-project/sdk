# ir-protokit-build

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1223`
- Triggered by: the http path of GetNote names {nosuch}, a field GetNoteRequest does not have.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/{nosuch=notes/*}): path variable "nosuch": message acme.notes.v1.GetNoteRequest has no field "nosuch"
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
