# python-gapic-plugin-missing

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `params` (the case has a `params` file; the script runs it once).
- Error site: `plugin/backend/python/python.go:110`.
- Trigger: params: gapic= names a program that is not on PATH. Run mode "params" only (the other modes override gapic=).

## Message expected

```text
--sdk_out: sdk: python: GAPIC plugin "protoc-gen-python_gapic-not-installed" not found: exec: "protoc-gen-python_gapic-not-installed": executable file not found in $PATH
install it (brew install the-protobuf-project/tap/protoc-gen-python-gapic, or
pip install gapic-generator==1.43.1), or set languages.python.gapic.plugin / the gapic= parameter
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
