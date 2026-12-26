# go-gapic-service-config-invalid

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-gapic`.
- Error site: `plugin/backend/golang/gapic.go:123`.
- Trigger: languages.go.gapic.service_config is imports/bad-service-config.json (not JSON; it sits under imports/ only because the script stages proto/, imports/, refs/ and sdk.yaml); GAPIC answers with an error in its response.
Needs the real GAPIC program of the prefix.

## Message expected

```text
--sdk_out: sdk: go: GAPIC on acme.notes.v1: plugin arg "grpc-service-config=<TMP>/stage/_refusals/go-gapic-service-config-invalid/imports/bad-service-config.json" invalid: error parsing gPRC service config: proto: syntax error (line 1:3): invalid value this
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
