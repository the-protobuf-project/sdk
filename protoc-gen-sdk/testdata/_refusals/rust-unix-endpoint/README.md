# rust-unix-endpoint

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/rust.go:175 (aggregate error at 208)`.
- Trigger: client.endpoint is unix:///var/run/notes.sock; the Rust backend cannot dial Unix sockets.

## Message expected

```text
--sdk_out: sdk: rust:
  client.endpoint unix:///var/run/notes.sock is a Unix socket, which the Rust backend cannot dial (its GAPIC clients reach the API over HTTP); set host:port in sdk.yaml (the Go and Python SDKs take unix: endpoints)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
