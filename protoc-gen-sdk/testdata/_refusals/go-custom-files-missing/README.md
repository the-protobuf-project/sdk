# go-custom-files-missing

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `go-off`.
- Error site: `plugin/backend/golang/repo.go:705`.
- Trigger: languages.go.custom_files names a directory (`custom`) that does not exist.

## Message expected

```text
--sdk_out: sdk: custom files: lstat <TMP>/stage/_refusals/go-custom-files-missing/custom: no such file or directory
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
