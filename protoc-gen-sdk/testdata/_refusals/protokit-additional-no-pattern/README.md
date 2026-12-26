# protokit-additional-no-pattern

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/binding_build.go:47 (message of binding_build.go:76)`
- Triggered by: an additional_bindings entry sets only `body: "*"`; no "binding N" prefix, because flattenRule fails before any binding is built.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: additional_bindings[0]: the rule declares no pattern (get, post, put, patch, delete, or custom)
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
