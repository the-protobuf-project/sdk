# protokit-ambiguous-routes

Refusal of the old plugin (commit 99c3ceb), an error of protokit v1.4.3 passed on by `plugin/ir/build.go:1223`.

- Source: `github.com/the-protobuf-project/protokit@v1.4.3/service/httprule/conflict.go:24 via conflicts.go:28`
- Triggered by: two methods (GetNote, FetchNote) both bind `POST /v1/items`. No "METHOD: " prefix and no binding prefix: the check runs over the whole table after every method built.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: ambiguous routes: POST "/v1/items" (acme.notes.v1.NoteService.GetNote binding 0) and POST "/v1/items" (acme.notes.v1.NoteService.FetchNote binding 0) both match "/v1/items", and neither is more specific
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error: it comes from the IR build, before any backend runs. Recorded in mode ir; one case (template-no-slash) was also run in all nine modes.
