# typescript-gapic-plugin-missing

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `params` (the case has a `params` file; the script runs it once).
- Error site: `plugin/backend/typescript/typescript.go:118`.
- Trigger: params: gapic= names a program that is not on PATH. Run mode "params" only (the other modes override gapic=).

## Message expected

```text
--sdk_out: sdk: typescript: GAPIC plugin "protoc-gen-typescript_gapic-not-installed" not found: exec: "protoc-gen-typescript_gapic-not-installed": executable file not found in $PATH
install it (brew install the-protobuf-project/tap/protoc-gen-typescript-gapic, or the
ts-v5.3.0 release of github.com/the-protobuf-project/gapic), or set
languages.typescript.gapic.plugin / the gapic= parameter
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
