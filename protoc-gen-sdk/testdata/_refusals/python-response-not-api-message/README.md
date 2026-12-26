# python-response-not-api-message

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-off`.
- Error site: `plugin/backend/python/view.go:384`.
- Trigger: A method Ping returns google.protobuf.Any, a message outside the API.

## Message expected

```text
--sdk_out: sdk: python: acme.notes.v1.NoteService.Ping: response google.protobuf.Any is not an API message
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
