# ir-service-type-collide

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1185`
- Triggered by: two services take the type name Shared (services[].type).

## Message expected (ERROR.txt)

```
--sdk_out: sdk: service Memos (acme.memo.v1.MemoService) takes the type name Shared, already service Notes; set type: for it in sdk.yaml
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
