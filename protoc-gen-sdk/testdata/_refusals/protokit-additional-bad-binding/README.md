# protokit-additional-bad-binding

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/build.go:139 (message of binding_build.go:137)`
- Triggered by: the additional binding (index 1) names {nosuch}, which the request lacks; the prefix says binding 1 and its method and template.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 1 (GET /v1/{nosuch}): path variable "nosuch": message acme.notes.v1.GetNoteRequest has no field "nosuch"
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
