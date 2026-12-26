# ir-endpoint-no-socket-path

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1135`
- Triggered by: client.endpoint: "unix:".

## Message expected (ERROR.txt)

```
--sdk_out: sdk: client.endpoint: no socket path in "unix:" (unix:///abs/path.sock or unix:rel/path.sock)
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
