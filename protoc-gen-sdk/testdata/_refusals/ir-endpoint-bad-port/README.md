# ir-endpoint-bad-port

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1141`
- Triggered by: client.endpoint: notes.acme.example:https.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: client.endpoint: bad port in "notes.acme.example:https"
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
