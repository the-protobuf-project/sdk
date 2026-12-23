# go-service-config-missing

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/repo.go:269`.
- Trigger: languages.go.gapic.service_config names a file that does not exist. Shown in the "-off" mode; the file is read for the repository's api/ directory.

## Message expected

```text
--sdk_out: sdk: languages.go.gapic.service_config: open <TMP>/stage/_refusals/go-service-config-missing/missing-service-config.json: no such file or directory
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
