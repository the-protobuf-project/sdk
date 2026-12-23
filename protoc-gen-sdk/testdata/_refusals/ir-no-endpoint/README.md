# ir-no-endpoint

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1129`
- Triggered by: the service has no google.api.default_host and sdk.yaml has no client.endpoint.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: no endpoint: set client.endpoint in sdk.yaml (no selected service has google.api.default_host)
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
