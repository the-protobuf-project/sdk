# ir-client-field-collide

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:554`
- Triggered by: the primary resources of both services are named Note (plural notes), so both services become the client field Notes; naming.collisions settles the type names so that this check is the one reached.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: services acme.notes.v1.NoteService and acme.memo.v1.MemoService both take the client field Notes; set name: on one in sdk.yaml
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
