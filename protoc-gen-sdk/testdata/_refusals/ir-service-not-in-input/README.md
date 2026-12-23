# ir-service-not-in-input

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:140`
- Triggered by: services: names acme.notes.v1.GhostService, which no file declares.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: services: acme.notes.v1.GhostService is not in the input; generate its module, or add the module's image under source.references
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
