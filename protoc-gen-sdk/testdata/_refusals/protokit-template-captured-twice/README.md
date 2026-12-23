# protokit-template-captured-twice

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/httprule/validate.go:32`
- Triggered by: the template `/v1/{name}/x/{name}` captures one field twice. The caret sits at offset 0 here.

## Message expected (ERROR.txt)

```text
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/{name}/x/{name}): invalid path template: field "name" is captured twice; each field may be bound by at most one variable
	/v1/{name}/x/{name}
	^
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
