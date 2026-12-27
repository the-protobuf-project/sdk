# Developing

protoc-gen-sdk is a kiln plugin written in Go 1.27 on
`github.com/the-protobuf-project/kiln/abi/go`. The program is
[`protoc-gen-sdk/sdkcmd`](../protoc-gen-sdk/sdkcmd); both `protoc-gen-sdk/` and
`plugin/cmd/protoc-gen-sdk/` hold a small `main` that calls it, so `go install`
works at either path. The tests need kiln, at the version of
[`.github/actions/setup-kiln`](../.github/actions/setup-kiln) (the same as
`abi/go` in `go.mod`). This repository has no Justfile: the commands below are
the ones to run.

```sh
export KILN=/path/to/kiln        # 0.4.4; or have it on PATH
go build ./...
go test ./...                    # see testing.md for what each part needs
kiln plugin test protoc-gen-sdk  # the golden cases, run by kiln
bash scripts/check-lines.sh      # prints nothing when every file is within 200 lines
```

## Layout

| Path | What is there |
|---|---|
| [`protoc-gen-sdk/`](../protoc-gen-sdk) | the `main` package; [`sdkcmd/`](../protoc-gen-sdk/sdkcmd) is the program (flags, then the generator under kiln, protoc or buf) |
| [`plugin/generator`](../plugin/generator) | the parameters, the checks before any language runs (editions, descriptors), reference images, and the registry of backends |
| [`plugin/ir`](../plugin/ir) | the IR built from kiln's graph and facts and `sdk.yaml`; the SDK's own rules |
| [`plugin/backend`](../plugin/backend) | `Backend` and one directory per language: `golang`, `python`, `typescript`, `rust`; `pipeline` holds the CI workflow parts every language shares |
| [`plugin/config`](../plugin/config) | `sdk.yaml` (its schema is [`schema/sdk.schema.json`](../schema/sdk.schema.json)) |
| [`plugin/version`](../plugin/version) | the version stamped into generated files, and `KilnVersion` |
| [`internal/testproto`](../internal/testproto) | builds the requests and reference images of the tests through kiln |
| [`examples/acme`](../examples/acme) | the example API |
| [`testdata/`](../testdata) | the older cases (`cases`, `python`, `typescript`, `rust`, `gapic`) with their goldens |
| `protoc-gen-sdk/testdata/` | `_cases/NAME` (the newer cases), `NAME-ir` and `NAME-go` (the kiln plugin test cases, which link to a case), `_refusals/NAME` (inputs the plugin must refuse), `_baseline` (what the old plugin wrote) |
| [`action.yaml`](../action.yaml), [`dispatch/`](../dispatch) | the GitHub Actions of the README |

The import paths stay `plugin/...`.

## Scripts

All are in [`scripts/`](../scripts); each starts with a comment that says what
it needs.

| Script | What it does |
|---|---|
| [`diff-baseline.sh`](../scripts/diff-baseline.sh) `PLUGIN [CASE [MODE]]` | runs the plugin under protoc on each case in each mode and compares what it writes with `_baseline`, below the file header |
| [`same-output.sh`](../scripts/same-output.sh) `PLUGIN [CASE]` | runs each case under protoc, buf and kiln (modes `ir` and `go-off`) and compares the trees below the header; needs `BASELINE_PREFIX` and `WORK` |
| [`install-protoc.sh`](../scripts/install-protoc.sh) `DEST` | installs protoc 37.0 from its release, checked against a sha256 |
| [`baseline-tools.sh`](../scripts/baseline-tools.sh) | builds the tool prefix (`BASELINE_PREFIX`) that captured the baseline: the old plugin, the GAPIC programs at the baseline's versions, formatters; `--check` verifies it |
| [`check-lines.sh`](../scripts/check-lines.sh) | fails when a hand-written Go, Starlark, shell or workflow file passes 200 lines |
| [`set-version.sh`](../scripts/set-version.sh) `VERSION` | stamps the release version into `MODULE.bazel` (`--check VERSION` only verifies it) |
| [`aip.sh`](../scripts/aip.sh) | runs api-linter over the example API, no rule disabled |
| [`scripts/baseline/`](../scripts/baseline) | the parts the baseline scripts source (cases, run, compare, capture, tool steps); [`scripts/action/`](../scripts/action) the steps of [`action.yaml`](../action.yaml) |

## The baseline

[`protoc-gen-sdk/testdata/_baseline`](../protoc-gen-sdk/testdata/_baseline)
holds what the old plugin (commit `99c3ceb`, release v0.3.0 and 8 commits) wrote
for every case, in every mode, as file trees, captured with protoc 37.0 and the
tools of the prefix. [`PROVENANCE`](../protoc-gen-sdk/testdata/_baseline/PROVENANCE)
says how, with the checksums of the tools. The new plugin's output must stay the
same below the file header (`scripts/diff-baseline.sh`). Cargo.lock digests in
the REQUESTS of the Rust GAPIC runs are not compared.

A difference is handled in one of two ways, and never by regenerating the
baseline or a golden file:

- It is a fault of the new plugin: fix the plugin.
- It is new behaviour, the old output being a refusal or a fault: the case is
  listed in [`_baseline/NEW_BEHAVIOUR`](../protoc-gen-sdk/testdata/_baseline/NEW_BEHAVIOUR)
  with the reason and the date, and `PROVENANCE` records it. Today these are the
  editions cases (the old plugin was refused by protoc for any editions file),
  the TypeScript editions refusal, and two recaptured cases (below).

## The kiln pin

One kiln release is the one the plugin is tested with: 0.4.4 today. It is
written in `go.mod` (`abi/go`), `plugin/version` (`KilnVersion`),
[`.github/actions/setup-kiln/action.yaml`](../.github/actions/setup-kiln/action.yaml),
[`action.yaml`](../action.yaml) (with the same sha256 of each platform) and
[`.github/release/goreleaser.yaml`](../.github/release/goreleaser.yaml) (the
cask `kiln@VERSION` the protoc-gen-sdk cask depends on); `MODULE.bazel` holds it too (`KILN_VERSION` and the four sha256 of
`KILN_SHA256`). `TestKilnPinsAgree` in `plugin/version/pin_test.go`
fails when they differ. To move it: `go get
github.com/the-protobuf-project/kiln/abi/go@vX.Y.Z` and `go mod tidy`; change
the other places, taking the checksums from `SHA256SUMS` of the kiln release;
run `go test ./plugin/version`, then `kiln plugin test protoc-gen-sdk` and
`scripts/same-output.sh`.

## Adding a language

A language is a `backend.Backend` ([Writing a backend](../README.md#writing-a-backend)):
a directory under `plugin/backend`, registered in
[`sdkcmd/main.go`](../protoc-gen-sdk/sdkcmd/main.go). It is done when:

- it is given a GAPIC program or does the wire layer itself, and if the program
  does not take editions, its limit is in `gapicLimits` of
  [`plugin/generator/editions.go`](../plugin/generator/editions.go) with the
  observation that justifies it ([editions.md](editions.md));
- it has `NAME-ir`-style golden cases with `gapic=off`, and a case in the
  baseline if the old plugin could write it;
- it has an integration test that builds the generated repository with the
  language's own tools, skipped when they are not installed;
- the README has a section for it, and [`plugin.yaml`](../plugin.yaml) lists its program.

## Decisions

These were decided by the coordinator on the maintainer's delegation, each with its reason.

- **Reference images (`references=`).** With none, the plugin uses the Context
  kiln attached or made. With them, it merges the image files into the request
  and asks kiln again (`plugin.NewGen` on the merged request). Reason: the graph
  must cover the merged files; kiln's Context covers only what the driver sent.
- **How far to use kiln.** kiln's members are used directly where kiln has them:
  `HttpRule.variables` and the facts `aip.method_class`, `aip.custom_verb`,
  `aip.resource`, `aip.pagination`, `aip.parents`. The SDK's own rules stay in
  `plugin/ir`: the `service` kind, `list` for a List without paging,
  `max_results`, `uint32` and map paging, role fields, naming, ordering, the
  API-file closure, and decoding the `service.v1` error options (fields 53004,
  53005) from option bytes. Reason: they are the SDK's product rules, not AIP
  facts, and the output stays byte-identical.
- **Generated repositories.** `scripts/generate.sh` and `CONTRIBUTING.md` of a
  generated SDK name kiln as a prerequisite, with the versioned cask
  `kiln@VERSION`. Reason: regenerating the SDK now needs kiln. The goldens were
  edited by hand to exactly those lines.
- **Editions.** The plugin declares proto2 to edition 2024 (the old plugin was
  refused by protoc for any editions file). TypeScript keeps refusing editions
  files, decided from kiln's resolved features; Go GAPIC, Python GAPIC and
  librarian refuse them by the SDK's gate ([editions.md](editions.md)); with
  `gapic=off` Go, Python and Rust generate.
- **HTTP rule checks.** The SDK's checks and their texts stay SDK code on
  kiln's graph (`plugin/ir/bindings.go`, with `abi/go/httprule`). kiln issue
  [116](https://github.com/the-protobuf-project/kiln/issues/116) asks kiln to do
  them; nothing changes when kiln ships it unless the maintainer says so. The
  nested `additional_bindings` refusal carries kiln's text, because kiln rejects
  it first.
- **A kiln older than the minimum is refused.** The minimum is
  `version.MinKilnVersion` (0.4.3), not the pin (0.4.4): the two are the same
  program. The plugin stops with `sdk: kiln 0.3.0 is older than 0.4.3, which
  this plugin needs: install kiln 0.4.4 ...` (`plugin/generator/kilnversion.go`);
  0.4.3 and a newer kiln are accepted, and
  so is an empty or unparsable version (a development build, `kiln plugin
  test`). Reason: `abi/go` compares only the IR and facts formats, which did
  not change while members the plugin reads (`HttpRule.variables`,
  `aip.pagination`, `aip.parents`) were added, so an older kiln would give empty
  members and a different output without any error. A kiln issue asking for a
  member-level check is written, not yet filed.
- **"Go package has inconsistent names"** is refused in every language
  (`plugin/generator/descriptors.go`), as before.
- **.pb.go headers.** The compiler version is cleared for protoc-gen-go's part
  (`plugin/backend/golang/types.go`), so that buf and kiln write
  `protoc (unknown)`, as protoc would without it. The request handed to
  the GAPIC program keeps the driver's `compiler_version`. So under every
  driver (protoc, buf, kiln) the `.pb.go` header says `protoc (unknown)`
  (checked with `examples/acme`, protoc 37.0 and a build of this plugin passed
  by full path). The old plugin wrote `protoc v7.37.0` under protoc.
  `scripts/baseline/compare.sh` folds that one header line (`fold_protoc`)
  on both sides; the rest of the header is skipped by the comparisons.
- **Two faults of the old plugin are fixed and the baseline recaptured:**
  `patterns-parents` (a resource with two parents got one at random; now it is
  deterministic) and `name-collisions` (services of other packages were bound
  to the first package's resource of the same type name).
- **TEMPORARY: `plugin/ir/resources.go` reads `google.api.resource`
  `name_field` from the descriptor.** kiln's `Resource` has no `name_field`: see
  kiln issue [115](https://github.com/the-protobuf-project/kiln/issues/115). It
  comes out when a kiln release has it.
- **Kept as it was:** the package import paths (`plugin/...`) and the header text
  of generated files.
- **The browser stub of the TypeScript build script** (`google-auth-library`)
  is a bug fix that predates the port: one commit, which can be dropped.

## Before releasing

- **Bazel and the BCR: see below** ([Bazel](#bazel)).
- **The kiln pin.** The cask of the plugin depends on `kiln@0.4.4`; check
  that `TestKilnPinsAgree` passes and that the release binaries of kiln's
  checksums in `setup-kiln` and `action.yaml` are those of that release.
- **The decisions.** Check that kiln issues 115 and 116 above are still open or
  that their items are done.
- **The version.** `scripts/set-version.sh X.Y.Z`
  ([script](../scripts/set-version.sh)) stamps the release version into
  `MODULE.bazel`; the `verify` job of `release.yaml` runs it with `--check`
  and refuses a tag that is not stamped. Release binaries get the version from
  the `-X` flag of goreleaser.
- **The kiln pin places.** They now include `MODULE.bazel`: `KILN_VERSION` and
  the four sha256 of `KILN_SHA256`.
- **The secrets and variables.** The release reads these and nothing else:
  - `GITHUB_TOKEN` (automatic).
  - `WALLE_CLIENT_ID` (variable) and `WALLE_PRIVATE_KEY` (secret), for the
    cask job: it commits `Casks/protoc-gen-sdk.rb` to
    `the-protobuf-project/homebrew-tap` as the walle GitHub App, after the
    release is published. The app needs write access to `homebrew-tap`.
    Without them the job uses `HOMEBREW_TAP_GITHUB_TOKEN` (secret of this
    repository; a token that can write to `homebrew-tap`), and fails with a
    clear error if neither is set. Organization secrets and variables do not
    reach a private repository on GitHub's Free plan, so while this repository
    is private the walle and BCR ones are not visible to its workflows (the BCR
    job is then skipped; the cask job uses `HOMEBREW_TAP_GITHUB_TOKEN`).
  - `BCR_PUBLISH_TOKEN` (secret, optional: the BCR job is skipped without it;
    a classic token of walle's machine account with `repo` and `workflow`
    scopes), `WALLE_BOT_NAME` and `WALLE_BOT_EMAIL` (variables; required when
    the token is set, and the account must have signed Google's CLA) and
    `BCR_FORK` (variable; the fork the pull request comes from, default
    `the-protobuf-project/bazel-central-registry`; it must exist).

- **The workflows.** [`release.yaml`](../.github/workflows/release.yaml) calls
  [`release-bcr.yaml`](../.github/workflows/release-bcr.yaml),
  [`release-finalize.yaml`](../.github/workflows/release-finalize.yaml) and
  [`release-cask.yaml`](../.github/workflows/release-cask.yaml). The jobs run
  in this order: `verify`, then `release` (a draft with the source archive and
  provenance), then `goreleaser` (the binaries into the draft; the cask is
  written, not pushed), then `bcr`, then `finalize` (publishes the release and
  moves the major tag), then `cask` (walle, else the tap token, commits it; not for a pre-release).
  The release notes come from
  [`.github/workflows/release_prep.sh`](../.github/workflows/release_prep.sh),
  not from GoReleaser's changelog (`changelog: disable: true`).
- **The first BCR entry.** `tpp_sdk` is not in the registry yet. The
  documentation of publish-to-bcr (v1.7.0, the workflow `release-bcr.yaml`
  calls) does not say that the module must be in the registry already: its
  setup is the template files of [`.bcr/`](../.bcr), and it says to leave
  `versions` in `metadata.template.json` empty, "as this will be filled
  automatically". Its source (`src/domain/create-entry.ts`, not its
  documentation) writes `metadata.json` from the template when the registry has
  none. So the first version is probably made by the publish job itself. This
  has not been exercised for `tpp_sdk`; until it is, a pull request to
  `bazelbuild/bazel-central-registry` opened by hand, with the files of
  `.bcr/`, is the fallback. `tpp_kiln.abi` 0.4.4 is already in the BCR.
- **The checks.** `go test ./...`, `kiln plugin test protoc-gen-sdk`,
  `scripts/diff-baseline.sh`, `scripts/same-output.sh` and
  `scripts/check-lines.sh`.

## Bazel

The module is `tpp_sdk` ([`MODULE.bazel`](../MODULE.bazel)); its version is
the release version of the whole repository.

- **Dependencies.** `rules_go` 0.66.0, `gazelle` 0.55.0, `protobuf` 37.0,
  `platforms` 1.1.0, and `tpp_kiln.abi` 0.4.4 from the BCR, with no override
  (it is the kiln helpers, `@tpp_kiln.abi//go/plugin` and the rest, at the
  version of `plugin/version.KilnVersion`). The Go modules of `go.mod` come
  through gazelle's `go_deps`.
- **Go 1.27.5.** `go_sdk.download(version = "1.27.5")` is declared because
  `go.mod` says `go 1.27.0` (and `tpp_kiln.abi` imports `encoding/json/v2`)
  while rules_go 0.66.0 defaults to Go 1.26.7: without it gazelle's `go_deps`
  stops with "go version is 1.27.0, but Bazel is using 1.26.7". It is not a
  dev dependency, so a module that depends on `tpp_sdk` builds the plugin
  without declaring an SDK; one that declares its own must use Go 1.27 or newer.
- **kiln.** kiln is not a Bazel module as a program, so the release binaries
  stay, as a toolchain (the BCR prefers that to binary targets).
  `MODULE.bazel` declares the release binary of each platform (darwin and
  linux, amd64 and arm64) with `http_archive`, pinned by sha256, and
  registers one toolchain of type `kiln_toolchain_type` for each
  ([`BUILD.bazel`](../protoc-gen-sdk/bazel/BUILD.bazel); the rules are in
  [`toolchain.bzl`](../protoc-gen-sdk/bazel/toolchain.bzl)). Bazel resolves
  the one for the execution platform, and only that archive is downloaded.
  A last toolchain, for any other platform (Windows), fails at analysis with
  "kiln has no release binary for this execution platform".
  [`@tpp_sdk//protoc-gen-sdk/bazel:kiln`](../protoc-gen-sdk/bazel/BUILD.bazel)
  is the kiln of the resolved toolchain, as an executable target. The Go tests
  that run kiln find it through `KILN`, which their targets set from that label.
  A module that wants its own kiln registers a toolchain of the same type in its
  `MODULE.bazel` (the root module's come first), or passes `kiln =` to
  `sdk_compile`.
- **`sdk_compile`.** [`defs.bzl`](../protoc-gen-sdk/bazel/defs.bzl) holds the rule:
  a genrule macro that runs `kiln --emit=sdk=DIR -C sdk.config=... -C sdk.KEY=VALUE`
  on the sources with the plugin on `PATH`, and declares the files it writes
  (`outs`; the action fails when one is missing). Its arguments are `srcs`,
  `config` (the `sdk.yaml`), `outs`, `params`, `root`, `out_dir`, `plugin` and `kiln`.
  kiln has `google/api` built in, so the sources need no `proto_library`.
- **BUILD files.** They are gazelle's (`bazel run //:gazelle` leaves no diff;
  CI runs it with `-mode=diff`), except [`e2e/`](../e2e), which gazelle
  excludes (as it does `examples` and `**/testdata`).
- **`bazel test //...`** runs the tests of `plugin/ir`, `plugin/backend/python`,
  `plugin/backend/golang`, `plugin/generator` (with `-test.short`) and
  `plugin/version` (the pin test, which reads the files of the `kiln_pins` group).
- **Left out of Bazel**, all still run by `go test` in `test.yaml`:
  `sdkcmd_test` (tagged `manual`: its `TestMain` runs `go build`);
  `TestRustGolden`, `TestRustDeterminism` and `TestRustDependencyOverride`
  (need rustfmt); `TestReadmeSnippetsFormatted` (ruff, prettier and rustfmt);
  `TestIntegration*` (the GAPIC programs, Node, Python, cargo and the network);
  and the `rust-gapic` mode of `TestRefusalsBaseline` (cargo).
- **e2e.** [`e2e/`](../e2e) is a module of its own (`tpp_sdk.e2e`) that depends
  on `tpp_sdk` as a user would (a `local_path_override` to `..`; the BCR
  presubmit points it at the release): `sdk_compile` with `lang=ir` and with
  `lang=go,gapic=off`, and a Go test that reads the files. Run it with
  `cd e2e && bazel test //...`.
- **Bazel versions.** [`bazel.yaml`](../.github/workflows/bazel.yaml) runs
  Bazel 8.x and 9.x (through `USE_BAZEL_VERSION`); `.bazelversion` says 9.4.0,
  and the lockfiles are written by 9.4.0. The BCR presubmit
  ([`.bcr/presubmit.yml`](../.bcr/presubmit.yml)) runs both on debian13,
  ubuntu2204, macos and macos_arm64.
