# protokit-template-nested-variable

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/httprule/parser.go:57`
- Triggered by: the template is `/v1/{name={x}}` (variable inside a variable).

## Message expected (ERROR.txt)

```text
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/{name={x}}): invalid path template: a variable may not contain another variable
	/v1/{name={x}}
	          ^
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
