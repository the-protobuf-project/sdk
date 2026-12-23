# config-typescript-client-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/typescript.go:56`
- Triggered by: languages.typescript.client: acmeClient.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-typescript-client-invalid/sdk.yaml: invalid sdk.yaml:
  languages.typescript.client: "acmeClient" must be a PascalCase identifier
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
