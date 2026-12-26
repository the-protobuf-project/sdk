# ir-nest-self

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:566`
- Triggered by: services[Notes].nest names Notes, the service itself.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: services[Notes].nest: a service cannot nest itself
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
