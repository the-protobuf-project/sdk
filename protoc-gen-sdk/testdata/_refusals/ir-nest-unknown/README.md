# ir-nest-unknown

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:563`
- Triggered by: services[Notes].nest names Ghost, which is no selected service.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: services[Notes].nest: Ghost is not the name of a selected service
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
