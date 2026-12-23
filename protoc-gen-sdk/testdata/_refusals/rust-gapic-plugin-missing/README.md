# rust-gapic-plugin-missing

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `params` (the case has a `params` file; the script runs it once).
- Error site: `plugin/backend/rust/rust.go:99`.
- Trigger: params: gapic= names a program that is not on PATH. Run mode "params" only (the other modes override gapic=).

## Message expected

```text
--sdk_out: sdk: rust: librarian "librarian-not-installed" not found: exec: "librarian-not-installed": executable file not found in $PATH
install it (brew install the-protobuf-project/tap/librarian, or the rs-v0.53.0 release of
the-protobuf-project/gapic), or set languages.rust.gapic.plugin / the gapic= parameter
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
