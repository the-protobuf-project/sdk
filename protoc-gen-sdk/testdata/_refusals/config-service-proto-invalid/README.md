# config-service-proto-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:610`
- Triggered by: services[0].proto is NoteService, with no package.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-service-proto-invalid/sdk.yaml: invalid sdk.yaml:
  services[0].proto: "NoteService" is not a full proto service name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
