# protokit-template-empty-variable

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/httprule/parser.go:140`
- Triggered by: the template is `/v1/{}` (variable without a field name).

## Message expected (ERROR.txt)

```text
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/{}): invalid path template: expected a field name, found '}'
	/v1/{}
	     ^
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
