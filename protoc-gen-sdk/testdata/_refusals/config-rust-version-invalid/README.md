# config-rust-version-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/rust.go:68`
- Triggered by: languages.rust.rust_version: stable.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rust-version-invalid/sdk.yaml: invalid sdk.yaml:
  languages.rust.rust_version: "stable" is not 1.<minor>
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
