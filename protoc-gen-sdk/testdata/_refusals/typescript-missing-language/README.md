# typescript-missing-language

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/typescript.go:106`.
- Trigger: sdk.yaml has no `languages.typescript` block (the other three are there), and the plugin is run with lang=typescript.

## Message expected

```text
--sdk_out: sdk: lang=typescript needs languages.typescript in sdk.yaml (at least its package)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
