# config-rust-version-old

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/rust.go:70`
- Triggered by: languages.rust.rust_version: 1.80.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rust-version-old/sdk.yaml: invalid sdk.yaml:
  languages.rust.rust_version: 1.80 is older than 1.91, the oldest the GAPIC crates support
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
