# typescript-gapic-no-inner-call

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-gapic`.
- Error site: `plugin/backend/typescript/gapic.go:358`.
- Trigger: Same proto as go-gapic-pages-map-items: GAPIC TypeScript does not page ListRates and its client has no inner call for it.
Needs the real GAPIC program of the prefix.

## Message expected

```text
--sdk_out: sdk: typescript: GAPIC's client NoteServiceClient has no inner call for acme.notes.v1.NoteService.ListRates
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
