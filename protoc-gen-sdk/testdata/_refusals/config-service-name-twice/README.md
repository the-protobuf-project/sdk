# config-service-name-twice

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:621`
- Triggered by: two services take name: Stock.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-service-name-twice/sdk.yaml: invalid sdk.yaml:
  services[1].name: Stock names two services
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
