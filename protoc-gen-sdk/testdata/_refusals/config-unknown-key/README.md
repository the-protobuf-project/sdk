# config-unknown-key

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:468`
- Triggered by: sdk.yaml has the key nmae (KnownFields is on).

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-unknown-key/sdk.yaml: yaml: unmarshal errors:
  line 3: field nmae not found in type config.SDK
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
