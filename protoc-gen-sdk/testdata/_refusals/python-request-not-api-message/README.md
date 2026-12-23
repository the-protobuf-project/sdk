# python-request-not-api-message

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-off`.
- Error site: `plugin/backend/python/view.go:377`.
- Trigger: A method Ping takes google.protobuf.Empty as its request, a message outside the API. (The Go and TypeScript backends accept the same proto.)

## Message expected

```text
--sdk_out: sdk: python: acme.notes.v1.NoteService.Ping: request google.protobuf.Empty is not an API message
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
