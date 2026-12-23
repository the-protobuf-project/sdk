# config-auth-type

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:602`
- Triggered by: client.auth.type: oauth.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: <TMP>/stage/_refusals/config-auth-type/sdk.yaml: invalid sdk.yaml:
  client.auth.type: "oauth" is not one of none, bearer, api_key
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
