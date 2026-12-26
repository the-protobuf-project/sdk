# config-rust-crate-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/rust.go:59`
- Triggered by: languages.rust.crate: Acme_Notes.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-rust-crate-invalid/sdk.yaml: invalid sdk.yaml:
  languages.rust.crate: "Acme_Notes" is not a crates.io crate name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
