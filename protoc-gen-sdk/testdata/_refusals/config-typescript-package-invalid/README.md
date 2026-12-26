# config-typescript-package-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/typescript.go:53`
- Triggered by: languages.typescript.package: Acme Notes.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-typescript-package-invalid/sdk.yaml: invalid sdk.yaml:
  languages.typescript.package: "Acme Notes" is not an npm package name
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
