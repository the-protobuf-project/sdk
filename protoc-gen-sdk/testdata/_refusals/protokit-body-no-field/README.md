# protokit-body-no-field

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/body.go:29 (message of resolve.go:33)`
- Triggered by: the rule is `post: "/v1/notes" body: "nosuch"`.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (POST /v1/notes): body "nosuch": message acme.notes.v1.GetNoteRequest has no field "nosuch"
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
