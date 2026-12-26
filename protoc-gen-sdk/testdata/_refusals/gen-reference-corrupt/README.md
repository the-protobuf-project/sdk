# gen-reference-corrupt

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/generator/generator.go:185`
- Triggered by: source.references names imports/bad.binpb, which is text, not a descriptor set.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: reference image <TMP>/stage/_refusals/gen-reference-corrupt/imports/bad.binpb: proto: cannot parse invalid wire-format data
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.

`imports/bad.binpb` is a text file. protoc ignores it (it is not a .proto file).
