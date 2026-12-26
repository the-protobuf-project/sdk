# rust-missing-language

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/rust.go:87`.
- Trigger: sdk.yaml has no `languages.rust` block (the other three are there), and the plugin is run with lang=rust.

## Message expected

```text
--sdk_out: sdk: lang=rust needs languages.rust in sdk.yaml (at least its crate)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
