# go-gapic-plugin-missing

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `params` (the case has a `params` file; the script runs it once).
- Error site: `plugin/backend/golang/golang.go:105`.
- Trigger: params: gapic= names a program that is not on PATH. Run mode "params" only (the other modes override gapic=).

## Message expected

```text
--sdk_out: sdk: go: GAPIC plugin "protoc-gen-go_gapic-not-installed" not found: exec: "protoc-gen-go_gapic-not-installed": executable file not found in $PATH
install it (brew install the-protobuf-project/tap/protoc-gen-go-gapic, or
go install github.com/googleapis/gapic-generator-go/cmd/protoc-gen-go_gapic@v0.65.0),
or set languages.go.gapic.plugin / the gapic= parameter
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
