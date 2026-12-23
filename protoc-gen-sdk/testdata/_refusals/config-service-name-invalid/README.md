# config-service-name-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:618`
- Triggered by: services[0].name: notes_api.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-service-name-invalid/sdk.yaml: invalid sdk.yaml:
  services[0].name: "notes_api" must be a PascalCase identifier
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
