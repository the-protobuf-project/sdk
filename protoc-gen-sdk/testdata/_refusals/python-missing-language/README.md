# python-missing-language

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-off`.
- Error site: `plugin/backend/python/python.go:98`.
- Trigger: sdk.yaml has no `languages.python` block (the other three are there), and the plugin is run with lang=python.

## Message expected

```text
--sdk_out: sdk: lang=python needs languages.python in sdk.yaml (at least its package)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
