# ir-error-code-unknown

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1052`
- Triggered by: (service.v1.error_reason) code: "GONE" is no google.rpc.Code name.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme.notes.v1.NOTE_ERROR_GONE: code "GONE" is not a google.rpc.Code name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
