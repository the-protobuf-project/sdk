# rust-page-item-not-api-message

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/view.go:507`.
- Trigger: ListTimes is paged (page_size, page_token, next_page_token) and its repeated field is google.protobuf.Timestamp, a message outside the API.

## Message expected

```text
--sdk_out: sdk: rust: acme.notes.v1.NoteService.ListTimes: page item google.protobuf.Timestamp is not an API message
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
