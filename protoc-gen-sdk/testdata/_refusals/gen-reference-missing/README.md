# gen-reference-missing

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/generator/generator.go:181`
- Triggered by: source.references names an image that does not exist.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: reference image: open <TMP>/stage/_refusals/gen-reference-missing/missing.binpb: no such file or directory (build it with buf build <module> -o <TMP>/stage/_refusals/gen-reference-missing/missing.binpb)
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.
