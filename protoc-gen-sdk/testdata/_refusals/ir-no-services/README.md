# ir-no-services

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:130`
- Triggered by: the proto declares no service and sdk.yaml has no services:.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: no services: the files generated declare none; list them under services: in sdk.yaml (services of reference images too)
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
