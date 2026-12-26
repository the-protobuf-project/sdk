# protokit-path-map

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/binding_build.go:142`
- Triggered by: the path variable `{labels}` binds a `map<string, string>` field. The type is printed as "map".

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteService.GetNote: binding 0 (GET /v1/{labels}): path variable "labels" binds field "labels" of type map, which cannot be parsed from a path segment
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
