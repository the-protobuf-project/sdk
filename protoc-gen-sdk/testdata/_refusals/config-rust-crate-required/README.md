# config-rust-crate-required

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/rust.go:57`
- Triggered by: languages.rust has no crate.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rust-crate-required/sdk.yaml: invalid sdk.yaml:
  languages.rust.crate: required
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
