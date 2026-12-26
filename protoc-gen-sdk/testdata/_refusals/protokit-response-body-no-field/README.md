# protokit-response-body-no-field

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/body.go:63 (message of resolve.go:33)`
- Triggered by: response_body names `nosuch`, a field the response message `Note` lacks.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/{name=notes/*}): response_body "nosuch": message acme.notes.v1.Note has no field "nosuch"
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
