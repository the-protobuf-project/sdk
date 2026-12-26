# typescript-unix-endpoint

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/typescript.go:197 (aggregate error at 227)`.
- Trigger: client.endpoint is unix:///var/run/notes.sock; the TypeScript backend cannot dial Unix sockets.

## Message expected

```text
--sdk_out: sdk: typescript:
  client.endpoint unix:///var/run/notes.sock is a Unix socket, which the TypeScript backend cannot dial (GAPIC's clients take a host and port, and browsers have no sockets); set host:port in sdk.yaml (the Go and Python SDKs take unix: endpoints)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
