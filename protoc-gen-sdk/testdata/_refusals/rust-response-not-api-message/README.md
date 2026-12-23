# rust-response-not-api-message

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/view.go:479`.
- Trigger: A method Ping returns google.protobuf.Any, a message outside the API.

## Message expected

```text
--sdk_out: sdk: rust: acme.notes.v1.NoteService.Ping: response google.protobuf.Any is not an API message
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
