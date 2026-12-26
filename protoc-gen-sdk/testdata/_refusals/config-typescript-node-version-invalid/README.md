# config-typescript-node-version-invalid

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/typescript.go:59`
- Triggered by: languages.typescript.node_version: lts.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-typescript-node-version-invalid/sdk.yaml: invalid sdk.yaml:
  languages.typescript.node_version: "lts" must be a Node.js major version ("22")
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
