# go-missing-language

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/golang.go:92`.
- Trigger: sdk.yaml has no `languages.go` block (the other three are there), and the plugin is run with lang=go.

## Message expected

```text
--sdk_out: sdk: lang=go needs languages.go in sdk.yaml (at least its module)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
