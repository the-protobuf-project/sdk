# config-typescript-package-required

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/typescript.go:51`
- Triggered by: languages.typescript has no package.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-typescript-package-required/sdk.yaml: invalid sdk.yaml:
  languages.typescript.package: required
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
