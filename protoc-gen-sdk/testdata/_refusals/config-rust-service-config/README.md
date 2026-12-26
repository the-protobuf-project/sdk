# config-rust-service-config

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/rust.go:62`
- Triggered by: languages.rust.gapic.service_config is set.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rust-service-config/sdk.yaml: invalid sdk.yaml:
  languages.rust.gapic.service_config: librarian takes no gRPC service config; retries are client.max_retries
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
