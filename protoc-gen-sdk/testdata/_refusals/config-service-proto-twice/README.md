# config-service-proto-twice

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:613`
- Triggered by: the same service is selected twice.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-service-proto-twice/sdk.yaml: invalid sdk.yaml:
  services[1].proto: acme.notes.v1.NoteService is selected twice
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
