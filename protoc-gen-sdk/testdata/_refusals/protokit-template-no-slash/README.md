# protokit-template-no-slash

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/httprule/parse.go:35`
- Triggered by: the template is `v1/notes`, with no leading "/".

## Message expected (ERROR.txt)

```text
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET v1/notes): invalid path template: template must begin with "/"
	v1/notes
	^
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
