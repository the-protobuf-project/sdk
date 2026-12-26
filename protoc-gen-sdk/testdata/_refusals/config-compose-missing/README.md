# config-compose-missing

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:474`
- Triggered by: publish.sandbox.compose names a file that is not beside sdk.yaml.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-compose-missing/sdk.yaml: publish.sandbox.compose: stat <TMP>/stage/_refusals/config-compose-missing/sandbox/compose.yaml: no such file or directory
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
