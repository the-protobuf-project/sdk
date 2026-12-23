# ir-error-domain-empty

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1033`
- Triggered by: an enum has (service.v1.error_domain) = {} with no domain.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NoteError: (service.v1.error_domain) has no domain
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
