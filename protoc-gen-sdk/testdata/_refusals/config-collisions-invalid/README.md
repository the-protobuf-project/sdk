# config-collisions-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:642`
- Triggered by: naming.collisions[0] has a package and no prefix.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-collisions-invalid/sdk.yaml: invalid sdk.yaml:
  naming.collisions[0]: needs a package and a PascalCase prefix
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
