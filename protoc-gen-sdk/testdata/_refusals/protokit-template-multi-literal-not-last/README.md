# protokit-template-multi-literal-not-last

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/httprule/validate.go:42`
- Triggered by: the template is `/v1/**/x` ("**" not last, outside a variable).

## Message expected (ERROR.txt)

```text
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/**/x): invalid path template: "**" must be the final segment, but 1 more follow it
	/v1/**/x
	^
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
