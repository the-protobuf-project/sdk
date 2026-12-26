# python-reserved-method-name

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-off`.
- Error site: `plugin/backend/python/python.go:198 (aggregate error at 214)`.
- Trigger: `methods:` renames GetNote to WithOptions, a name the Python SDK's service type declares itself.

## Message expected

```text
--sdk_out: sdk: python:
  acme.notes.v1.NoteService.GetNote becomes Notes.with_options, a name the Python SDK uses itself; rename it:
    methods:
      acme.notes.v1.NoteService.GetNote: {name: <Verb>}
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
