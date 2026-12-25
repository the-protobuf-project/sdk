# edition-2023 golden output

New goldens: the output of protoc-gen-sdk 0.3.0 (this repository, `go build -ldflags "-X github.com/the-protobuf-project/sdk/plugin/version.Version=0.3.0"`) on this case under protoc 37.0, one directory per mode, reviewed by reading, not regenerated from the old plugin (which refused the case). Each mode is generated twice and is byte-identical. The mode names are those of `_baseline`.

Command, from the case directory, with `BASELINE_PREFIX` the pinned tools (`bin`, `include`) and `PATH` limited to its `bin` and `toolchain/bin`, and kiln 0.4.3 in `KILN`:

```
protoc -I proto -I $BASELINE_PREFIX/include --plugin=protoc-gen-sdk=BIN --sdk_opt=PARAMS,config=$PWD/sdk.yaml --sdk_out=OUT acme/notes/v1/notes.proto
```

| Directory | PARAMS | Files |
| --- | --- | --- |
| `ir` | `lang=ir` | 1 |
| `go-off` | `lang=go,gapic=off` | 31 |
| `python-off` | `lang=python,gapic=off` | 30 |
| `rust-off` | `lang=rust,gapic=off` | 26 |
| `typescript-off` | `lang=typescript,gapic=off` | `ERROR.txt`: the TypeScript backend refuses editions files |

There is no `*-gapic` directory: no GAPIC program takes the edition end to end (docs/editions.md). With GAPIC the SDK refuses before the program runs (TestEditionsRefusedBeforeGAPIC).
