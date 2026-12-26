# config-service-key-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:626`
- Triggered by: services[0].key: Notes-Key.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-service-key-invalid/sdk.yaml: invalid sdk.yaml:
  services[0].key: "Notes-Key" must be snake_case
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
