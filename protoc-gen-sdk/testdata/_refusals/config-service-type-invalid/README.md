# config-service-type-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:629`
- Triggered by: services[0].type: note_service.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-service-type-invalid/sdk.yaml: invalid sdk.yaml:
  services[0].type: "note_service" must be a PascalCase identifier
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
