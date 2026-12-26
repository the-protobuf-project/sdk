# go-gapic-pages-map-items

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-gapic`.
- Error site: `plugin/backend/golang/facade.go:428`.
- Trigger: ListRates returns `map<string, Note>` as its items: the plugin takes it as not paged, but the real GAPIC pages it (request page_size/page_token, response next_page_token).
Needs the real GAPIC program of the prefix.

## Message expected

```text
--sdk_out: sdk: go: GAPIC pages acme.notes.v1.NoteService.ListRates but its request or response lacks AIP-158 paging fields
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
