# gen-reference-import-missing

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/generator/generator.go:205`
- Triggered by: the reference image imports/other.binpb holds acme/other/v1/other.proto, which imports acme/dep/v1/dep.proto, and the image was built without --include_imports.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: acme/dep/v1/dep.proto is imported but in neither the input nor a reference image
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.

`imports/other.binpb` was built with `protoc -I . --descriptor_set_out=other.binpb acme/other/v1/other.proto`, without `--include_imports`, from `acme/other/v1/other.proto`, which imports `acme/dep/v1/dep.proto` (neither source is in the case). The protoc of BASELINE_PREFIX/toolchain/bin built it.
