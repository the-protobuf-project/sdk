# ir-error-reason-no-code

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1048`
- Triggered by: a value of an error_domain enum has no (service.v1.error_reason).

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NOTE_ERROR_GONE: every reason of an error_domain enum needs (service.v1.error_reason) with a code
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
