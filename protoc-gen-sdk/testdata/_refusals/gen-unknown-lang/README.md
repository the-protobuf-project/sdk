# gen-unknown-lang

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/generator/generator.go:117`
- Triggered by: lang=cobol names no backend.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: lang=cobol: no such backend; one of go, python, rust, typescript, ir
```

This case has a `params` file, so it runs once, in the mode `params`. At the time of writing `scripts/diff-baseline.sh` did not support `params`; the message above was taken by running protoc by hand with the same parameter (`{CONFIG}` replaced by the staged sdk.yaml, no references), so the path part of it is the only thing that can differ.

Parameter (file `params`): `lang=cobol,config={CONFIG}`
