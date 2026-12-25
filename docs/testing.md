# Testing

Everything that reads protos goes through kiln (the version of
`.github/actions/setup-kiln`; `KILN` or `PATH` finds it): the tests never
compile a proto themselves, and `go test` and `kiln plugin test` need none of
`protoc`, `buf` or `BASELINE_PREFIX` (the two scripts below do). The
integration tests need the GAPIC programs on `PATH`, and Node.js with npm,
Python and cargo; each is skipped without its tools, and `go test -short` skips
them.

## Layout

```text
examples/acme/                      the example API (proto/, sdk.yaml)
testdata/cases|python|typescript|rust|gapic/NAME/   the 8 older cases, with their goldens
protoc-gen-sdk/testdata/
  _cases/NAME/                      the 14 newer cases: proto/, sdk.yaml, imports/, refs/;
                                    the editions also hold golden/ (see below)
  NAME-ir/, NAME-go/                kiln plugin test cases: one per case and mode
  _refusals/NAME/                   162 inputs the plugin must refuse
  _baseline/                        what the old plugin wrote: never edited
```

A `kiln plugin test` case is every `testdata/X/proto`, so a case that
`diff-baseline.sh` stages cannot keep its protos at `testdata/NAME/proto`: it
lives in `_cases/NAME`, which `scripts/baseline/cases.sh` lists as `NAME` (with
the legacy cases and `_refusals/NAME`; `NAME-ir` and `NAME-go` are not baseline
cases and are not listed). `NAME-ir` and `NAME-go` hold
symbolic links (`proto`, `imports`) to the case, a `params` line (`lang=ir` or
`lang=go,gapic=off`, then `config=` the sdk.yaml, relative to
`protoc-gen-sdk/`, where the plugin runs) and `golden/`. The goldens of the
four older `ir` cases and of the two editions are links to the golden files
those cases already have. The editions cases keep their other trees under
`protoc-gen-sdk/testdata/_cases/edition-20NN/golden` (README there): `ir`, and `go-off`
is `edition-20NN-go/golden` (one copy), read by `kiln plugin test`; `python-off`,
`rust-off` and `typescript-off` by `TestEditionGoldens`, which writes them with
the version 0.3.0 in the header.

## What runs where

- `kiln plugin test protoc-gen-sdk`: every non-refusal case, in `lang=ir` and in
  `lang=go,gapic=off` (`lro` has no Go: the Go backend refuses long-running
  methods; its refusal is in the Go tests): 43 cases. kiln runs each twice and
  once more with no Context attached (the way protoc and buf run a plugin: the
  plugin runs kiln itself), and the three outputs must be equal. The Go goldens are written by a build with no version, so their header
  says `dev` (and `@main`, `@latest` where a version is named); they equal the
  baseline otherwise, which `scripts/diff-baseline.sh` holds the plugin to.
- `go test ./...`: the older goldens (`TestGolden`, header `test`), Python,
  TypeScript and Rust with `gapic=off` (formatters), the GAPIC integration tests
  (`-short` skips them and the Rust refusals), `gonames` on every case, and
  `TestRefusalsBaseline`: each `_refusals` case in each mode that has an
  `ERROR.txt` under `_baseline/_refusals`, with the text the compare reads
  (paths as `<TMP>`, `<KILN>`; from the first line that names the tool prefix,
  nothing). `typescript-editions-file` holds the new behaviour: the old plugin
  refused editions; two cases name one of two files by map order and match
  either.
- `scripts/diff-baseline.sh PLUGIN [CASE [MODE]]`: the plugin under protoc,
  against the stored baseline of the old plugin (181 cases; needs the prefix of
  `scripts/baseline-tools.sh` as `BASELINE_PREFIX`). A difference is never
  settled by recapturing: see [developing.md](developing.md#the-baseline).
- `scripts/same-output.sh PLUGIN [CASE]`: every case that is not a refusal, in
  `ir` and `go-off`, under protoc, buf and kiln; the trees must be equal below
  the file header. Needs `BASELINE_PREFIX` with `toolchain/bin` (protoc, buf,
  go, gofmt) and `include`, and `WORK`. CI runs it in
  [`same-output.yaml`](../.github/workflows/same-output.yaml) with protoc 37.0,
  which `scripts/install-protoc.sh DEST` installs from its release, checked
  against a sha256.
- `bash scripts/check-lines.sh` prints nothing when every file is within 200 lines.
- `TestRefsImageIsCurrent`: `refs-two-modules/billing.binpb` (read by its
  `sdk.yaml`, built by kiln) is current.

## Add a case

1. `protoc-gen-sdk/testdata/_cases/NAME/{proto,sdk.yaml}` (`imports/` for what is
   only imported), and
   `NAME-ir`, `NAME-go` as above. A case's `imports/` belongs to the baseline input
   (the scripts pass it as `-I`); a kiln plugin test case links its own, never the
   case's (`errors-ir/imports` points at `testdata/cases/acme/imports`).
2. Capture the old plugin's output for it (`scripts/diff-baseline.sh`) or, for a
   new behaviour, say why in the case's README.
3. `kiln plugin test --update` writes goldens of every case: run it in a copy
   with only the new `NAME-*` directories, read the files, copy `golden/` back,
   then `kiln plugin test protoc-gen-sdk` without `--update`.
4. A refusal is `_refusals/NAME/{proto,sdk.yaml}` with its text in `_baseline`.
