# ir-service-not-a-service

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:144`
- Triggered by: services: names acme.notes.v1.Note, a message.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: services: acme.notes.v1.Note is not a service
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
