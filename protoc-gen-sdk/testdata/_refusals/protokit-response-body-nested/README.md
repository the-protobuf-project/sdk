# protokit-response-body-nested

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/body.go:78`
- Triggered by: response_body is `a.b` (dotted); this is checked before the field lookup.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/{name=notes/*}): response_body "a.b" names a nested field; response_body must name a top-level field of the message, or "*"
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
