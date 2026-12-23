# config-rust-client-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/rust.go:65`
- Triggered by: languages.rust.client: acme_client.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rust-client-invalid/sdk.yaml: invalid sdk.yaml:
  languages.rust.client: "acme_client" must be a PascalCase identifier
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
