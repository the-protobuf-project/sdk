<p align="center">
  <img src="docs/assets/logo.svg" alt="sdk" width="140">
</p>

<h1 align="center">sdk</h1>

<p align="center">
  A complete SDK repository from a protobuf API.<br>
  One API and one config file in; Go, Python, TypeScript and Rust out.
</p>

<p align="center">
  <a href="https://github.com/the-protobuf-project/sdk/releases/latest"><img src="https://img.shields.io/github/v/release/the-protobuf-project/sdk?label=release" alt="Latest release"></a>
  <a href="https://github.com/the-protobuf-project/sdk/actions/workflows/test.yaml"><img src="https://github.com/the-protobuf-project/sdk/actions/workflows/test.yaml/badge.svg" alt="Test"></a>
  <a href="https://github.com/the-protobuf-project/sdk/actions/workflows/lint.yaml"><img src="https://github.com/the-protobuf-project/sdk/actions/workflows/lint.yaml/badge.svg" alt="Lint"></a>
  <a href="https://github.com/the-protobuf-project/sdk/actions/workflows/bazel.yaml"><img src="https://github.com/the-protobuf-project/sdk/actions/workflows/bazel.yaml/badge.svg" alt="Bazel"></a>
  <a href="https://pkg.go.dev/github.com/the-protobuf-project/sdk"><img src="https://pkg.go.dev/badge/github.com/the-protobuf-project/sdk.svg" alt="Go reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="License"></a>
</p>

sdk generates a complete SDK repository per language from a protobuf/AIP API
and one config file, `sdk.yaml`. It works the way Stainless generates SDKs
from OpenAPI, with Google's GAPIC generators as the engine underneath. The
plugin is `protoc-gen-sdk`, a [kiln](https://github.com/the-protobuf-project/kiln)
plugin that runs under kiln, protoc and buf. One `buf generate` writes the
whole repository: the client, its docs with diagrams, examples, tests, a
CHANGELOG, the license, and CI/CD that tests, releases and regenerates it.

## Install

```sh
brew install the-protobuf-project/tap/protoc-gen-sdk
brew install the-protobuf-project/tap/protoc-gen-go-gapic   # the Go engine
brew install the-protobuf-project/tap/protoc-gen-python-gapic   # the Python engine (or: pip install gapic-generator==1.43.1 pypandoc_binary)
brew install the-protobuf-project/tap/protoc-gen-typescript-gapic   # the TypeScript engine (needs Node.js)
brew install the-protobuf-project/tap/librarian taplo   # the Rust engine (needs cargo and rustfmt)
# or
go install github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@latest
go install github.com/googleapis/gapic-generator-go/cmd/protoc-gen-go_gapic@v0.65.0
```

protoc-gen-sdk is a [kiln](https://github.com/the-protobuf-project/kiln)
plugin (kiln 0.4.4, `abi/go` v0.4.4) and reads the API graph and facts from
kiln. **kiln must be installed** in every case, on `PATH` or named by the
`KILN` environment variable, whether the plugin runs under kiln, protoc or
buf: under kiln they come with the request; under protoc and buf the plugin
runs kiln itself, once per request. Install it with the cask
(`brew install --cask the-protobuf-project/tap/kiln`; the protoc-gen-sdk cask
depends on `kiln@0.4.4`), or take a release binary from
[kiln's releases](https://github.com/the-protobuf-project/kiln/releases) and set
`KILN=/path/to/kiln`. The [GitHub Action](#github-action) installs kiln
itself, by sha256. A kiln older than 0.4.3 is refused (0.4.3 and newer are
accepted; 0.4.4 is the one tested); see below. Without kiln the plugin stops with:

```text
--sdk_out: this plugin reads the API graph and facts from kiln, which is not installed: install it ("brew install --cask the-protobuf-project/tap/kiln", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path
```

With a kiln older than 0.4.3 it stops with the text below (here for kiln 0.3.0),
because the older kiln does not fill in members the plugin reads:

```text
sdk: kiln 0.3.0 is older than 0.4.3, which this plugin needs: install kiln 0.4.4 ("brew install --cask the-protobuf-project/tap/kiln@0.4.4", or see https://github.com/the-protobuf-project/kiln), or set KILN to its path
```

Building from source needs Go 1.27 (`abi/go` requires it).

### Bazel

`tpp_sdk` is not in the Bazel Central Registry yet. Once it is:

```starlark
bazel_dep(name = "tpp_sdk", version = "X.Y.Z")
```

| Label | What it is |
|---|---|
| `@tpp_sdk//protoc-gen-sdk` | the plugin (a `go_binary`) |
| `@tpp_sdk//protoc-gen-sdk/bazel:kiln` | the kiln the plugin runs (the one of the toolchain) |
| `@tpp_sdk//protoc-gen-sdk/bazel:kiln_toolchain_type` | the toolchain type of kiln |
| `@tpp_sdk//protoc-gen-sdk/bazel:defs.bzl` | `sdk_compile` |

kiln is a prebuilt release binary, registered as a toolchain: `tpp_sdk` registers
one for linux and macOS on amd64 and arm64, so you register nothing, and only
the binary for your platform is downloaded. To use your own kiln, register a
toolchain of `kiln_toolchain_type` in your `MODULE.bazel` (an example is in
[`toolchain.bzl`](protoc-gen-sdk/bazel/toolchain.bzl)), or pass `kiln =` to
`sdk_compile`.

[`e2e/`](e2e) is a worked example: a module that depends on `tpp_sdk` and runs
`sdk_compile` on a small API. How the module is built and tested is in
[docs/developing.md](docs/developing.md#bazel).

## Stability

v0.4.0 is the latest release. The plugin is still 0.x, so check the release
notes when you move between versions. What is in place today:

| | State |
| --- | --- |
| Languages | Go, Python, TypeScript and Rust each generate a full repository. Each has a golden repository and an integration test that builds and tests it with its GAPIC generator ([Development](#development)). |
| Output | The same input gives the same bytes: `TestDeterminism` and the per-language determinism tests generate each case twice. |
| Config | `sdk.yaml` is `version: 1`. Unknown keys are errors. |
| kiln | 0.4.3 or newer is accepted; 0.4.4 is the one tested. |
| Bazel | `tpp_sdk` is not in the Bazel Central Registry yet; see [Bazel](#bazel). |

sdk is part of [The Protobuf Project](https://github.com/the-protobuf-project).

## Contents

- [Install](#install)
- [Stability](#stability)
- [What you get](#what-you-get)
- [How it works](#how-it-works)
- [Use](#use)
- [GitHub Action](#github-action)
- [sdk.yaml](#sdkyaml)
- [What the Go backend generates](#what-the-go-backend-generates)
- [What the Python backend generates](#what-the-python-backend-generates)
- [What the TypeScript backend generates](#what-the-typescript-backend-generates)
- [What the Rust backend generates](#what-the-rust-backend-generates)
- [The IR](#the-ir)
- [Why GAPIC runs as a subprocess](#why-gapic-runs-as-a-subprocess)
- [Writing a backend](#writing-a-backend)
- [Development](#development)
- [Release](#release)
- [License](#license)

## What you get

One `buf generate` writes a repository per language. The same API, called
from the Go, Python, TypeScript and Rust SDKs it generates. Go:

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"example.com/acme-go"
	"example.com/acme-go/option"
	"example.com/acme-go/pb/shoppb"
)

func main() {
	ctx := context.Background()

	// One client for every service.
	client, err := acme.NewClient(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// Create a shelf: the request is the API's own message.
	shelf, err := client.Shelves.New(ctx, &shoppb.CreateShelfRequest{
		Shelf: &shoppb.Shelf{Theme: "poetry"},
	})
	if err != nil {
		log.Fatal(err)
	}

	// List its books; the next page is fetched when one runs out.
	books := client.Shelves.Books.ListAutoPaging(ctx, &shoppb.ListBooksRequest{
		Parent: shelf.GetName(),
	})
	for book, err := range books.All() {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(book.GetTitle())
	}

	// Lend a book; the API's error reasons are sentinels.
	_, err = client.Shelves.Books.Lend(ctx, &shoppb.LendBookRequest{
		Name:     shelf.GetName() + "/books/moby-dick",
		Borrower: "ann",
	})
	if errors.Is(err, acme.ErrBookLent) {
		fmt.Println("already lent")
	}

	// Options for one service: a copy that shares the connection.
	fast := client.Shelves.WithOptions(option.WithTimeout(5 * time.Second))
	if _, err := fast.Get(ctx, &shoppb.GetShelfRequest{Name: shelf.GetName()}); err != nil {
		log.Fatal(err)
	}
}
```

All four backends build on the same language-neutral IR. Python ([below](#what-the-python-backend-generates)):

```python
from acme import Acme, ErrorReason, FailedPreconditionError, Shelf

with Acme() as client:
    # One client for every service; methods take the request's fields.
    shelf = client.shelves.create(shelf=Shelf(theme="poetry"))

    # List its books; the next page is fetched when one runs out.
    for book in client.shelves.books.list(parent=shelf.name):
        print(book.title)

    # Lend a book; errors carry the API's reasons.
    try:
        client.shelves.books.lend(
            name=f"{shelf.name}/books/moby-dick",
            borrower="ann",
        )
    except FailedPreconditionError as err:
        if err.is_reason(ErrorReason.BOOK_LENT):
            print("already lent")

    # Options for one service: a copy that shares the channel.
    fast = client.shelves.with_options(timeout=5.0)
    fast.get(name=shelf.name)
```

TypeScript ([below](#what-the-typescript-backend-generates)), gRPC in
Node.js and REST/JSON over fetch in browsers:

```ts
import { Acme, isBookLent } from '@acme/shop';

// One client for every service.
const client = new Acme({
  endpoint: 'shop.acme.example:443',
  apiKey: process.env.ACME_API_KEY,
});

// Create a shelf: the request is the API's own message.
const shelf = await client.shelves.create({ shelf: { theme: 'poetry' } });

// List its books; the next page is fetched when one runs out.
for await (const book of client.shelves.books.list({ parent: shelf.name })) {
  console.log(book.title);
}

// Lend a book; errors carry the API's reasons.
try {
  await client.shelves.books.lend({
    name: `${shelf.name}/books/moby-dick`,
    borrower: 'ann',
  });
} catch (err) {
  if (isBookLent(err)) {
    console.log('already lent');
  }
}

// Options for one service: a copy that shares the connection.
const fast = client.shelves.withOptions({ timeout: 5_000 });
await fast.get({ name: shelf.name });
```

Rust ([below](#what-the-rust-backend-generates)), on Google's Rust GAPIC
generator (librarian), over gRPC:

```rust
use std::time::Duration;

use acme_shop::{
    Acme, CreateShelfRequest, ErrorReason, GetShelfRequest, LendBookRequest, ListBooksRequest,
    Shelf,
};

#[tokio::main]
async fn main() -> acme_shop::Result<()> {
    // One client for every service.
    let client = Acme::new().await?;

    // Create a shelf: the request is the API's own message.
    let request = CreateShelfRequest::new().set_shelf(Shelf::new().set_theme("poetry"));
    let shelf = client.shelves().create(request).await?;

    // List its books; the next page is fetched when one runs out.
    let request = ListBooksRequest::new().set_parent(&shelf.name);
    let mut books = client.shelves().books().list_auto_paging(request);
    while let Some(book) = books.next().await {
        println!("{}", book?.title);
    }

    // Lend a book; errors carry the API's reasons.
    let request = LendBookRequest::new()
        .set_name(format!("{}/books/moby-dick", shelf.name))
        .set_borrower("ann");
    match client.shelves().books().lend(request).await {
        Err(err) if err.is_reason(ErrorReason::BookLent) => println!("already lent"),
        result => {
            result?;
        }
    }

    // Options for one service: a copy that shares the connection.
    let fast = client.shelves().with_timeout(Duration::from_secs(5));
    let request = GetShelfRequest::new().set_name(&shelf.name);
    fast.get(request).await?;
    Ok(())
}
```

## How it works

<p align="center">
  <img src="docs/assets/how.svg" alt="The API module and sdk.yaml go through buf generate into protoc-gen-sdk, which builds the IR for the Go backend; the backend runs protoc-gen-go and protoc-gen-go_gapic and writes the facade, and all three land in the acme-go repository." width="900">
</p>

The API module and `sdk.yaml` go through the plugin and the Go backend into
the `acme-go` repository.

1. buf compiles the API module and hands the plugin every file
   (`strategy: all`). Services of other modules (an API that also serves a
   shared module's services) come in as reference images: buf runs a plugin
   once per input.
2. `plugin/ir` builds the IR from kiln's API graph and facts (the plugin
   reads them from kiln; see [Install](#install)) and `sdk.yaml`. kiln's
   members are used where kiln has them: the HTTP rule's variables and the
   facts for method class, custom verb, resource, pagination and parents.
   The rules that are the SDK's own stay in `plugin/ir`: the `service`
   kind, paging by `max_results`, role fields, naming, ordering, and the
   decoding of the `service.v1` error options. The IR refuses
   what it cannot express with a message naming the `sdk.yaml` key that fixes
   it.
3. A backend renders the repository. The Go backend generates the protobuf
   packages with protoc-gen-go (in process), runs GAPIC per proto package,
   reads back the client types and paging GAPIC produced, and generates the
   facade on top.

## Use

Next to the API's `buf.yaml`, an `sdk.yaml` and a `buf.gen.yaml`
([examples/acme](examples/acme) is a complete one, api-linter clean):

```yaml
# buf.gen.yaml
version: v2
plugins:
  - local: protoc-gen-sdk
    out: out/acme-go
    strategy: all
    opt: [lang=go, config=sdk.yaml]
```

```sh
buf generate && (cd out/acme-go && go mod tidy && go test ./...)
```

Every file of the module is generated; with no `services:` in `sdk.yaml`,
every service it declares is in the client. An SDK that also covers
services of another module lists that module as a reference image:

```yaml
source:
  input: buf.build/acme/shop:v1.2.0
  references:
    - module: buf.build/acme/common:v1.0.0
      image: common.binpb           # buf build buf.build/acme/common:v1.0.0 -o common.binpb
```

kiln can also drive the plugin (`protoc-gen-sdk` on `PATH`): one
`-C sdk.KEY=VALUE` for each parameter, and `-I` for the dependencies kiln does
not have built in (`google/api` is built in; export the rest, here
`buf export buf.build/the-protobuf-project/service -o third_party`).
It writes the same files as `buf generate`, below the file header:

```sh
kiln -I proto -I third_party --emit=sdk=out/acme-go -C sdk.lang=go -C sdk.config=sdk.yaml proto
```

Plugin parameters: `lang` (`go`, `typescript`, `python`, `rust`, or `ir` to write the IR as `ir.json`),
`config` (path to `sdk.yaml`), `references` (images, colon-separated, in
place of `source.references`), and for Go, Python and Rust `gapic=<path>`
(the GAPIC executable; for Rust, librarian) or `gapic=off` (golden tests
only).

Editions: the plugin reads proto2, proto3 and editions 2023 and 2024. The GAPIC
programs do not all take editions, so with GAPIC an editions file is refused
for a language whose program cannot take it, with a message that says so; what
each language does is in [docs/editions.md](docs/editions.md), with its known
limits.

## GitHub Action

Once an SDK repository exists, a bot keeps it current: the API's release
tells each SDK repository, and each regenerates itself, builds and tests,
and opens a pull request.

<p align="center">
  <img src="docs/assets/action.svg" alt="An API release dispatches to each SDK repository (shop-go, shop-node, shop-python); each regenerates, builds and tests, and opens a pull request." width="900">
</p>

An API release dispatches (`repository_dispatch api-release`) to each SDK
repository, which regenerates and opens a pull request.

In the API's release workflow, after `buf push`:

```yaml
- uses: actions/create-github-app-token@v3
  id: minerva
  with:
    app-id: ${{ vars.MINERVA_APP_ID }}
    private-key: ${{ secrets.MINERVA_PRIVATE_KEY }}
    owner: acme
    repositories: shop-go,shop-node,shop-python
- uses: the-protobuf-project/sdk/dispatch@v0
  with:
    module: buf.build/acme/shop
    commit: ${{ github.ref_name }}            # a BSR label, or the pushed commit
    repositories: acme/shop-go acme/shop-node acme/shop-python
    token: ${{ steps.minerva.outputs.token }}
```

Each generated repository already has `.github/workflows/regenerate.yaml`,
which runs the action on that dispatch, weekly, and by hand:

```yaml
- uses: the-protobuf-project/sdk@v0
  with:
    language: go                              # go, typescript, python or rust
    module: ${{ github.event.client_payload.module }}
    commit: ${{ github.event.client_payload.commit }}
    token: ${{ steps.minerva.outputs.token || github.token }}
```

The action installs buf, kiln (0.4.4, checked against its sha256),
protoc-gen-sdk (the release matching the action's
tag, or the action's own source at a branch or commit) and the language's
GAPIC generator (the version `api/sdk.yaml` sets: `protoc-gen-sdk
--gapic-version <language>` prints it), moves the released module's pins
in `api/`, runs `scripts/generate.sh`, and opens or updates the pull
request. Inputs: `language`, `version`, `gapic-version`, `module`,
`commit`, `test`, `pull-request`, `token`, `directory`, `branch`,
`title`.

The bot is Minerva, a GitHub App installed on the SDK repositories. Use
its token (repository variable `MINERVA_APP_ID`, secret
`MINERVA_PRIVATE_KEY`; the App needs contents and pull requests write):
GitHub does not start CI on a pull request opened with `GITHUB_TOKEN`.

The first version of a repository is generated by hand (see [Use](#use)),
then committed; from then on the bot keeps it.

## sdk.yaml

[schema/sdk.schema.json](schema/sdk.schema.json) describes it for editors
(`# yaml-language-server: $schema=…`). Unknown keys are errors. The full
format, with defaults in comments:

```yaml
version: 1
name: acme                           # package/client names derive from it
title: Acme Shop                     # README title stem
description: Shelves, books and stock.
organization: acme
homepage: https://shop.acme.example

license:
  spdx: Apache-2.0                   # Apache-2.0 | MIT | BSD-3-Clause built in; else file:
  copyright: 2026 Acme
  notice: true                       # NOTICE file
  header: true                       # SPDX header on generated sources

client:
  endpoint: shop.acme.example:443    # default: first service's google.api.default_host:443
                                     # or unix:///run/acme.sock (Go and Python)
  tls: true
  env_prefix: ACME                   # ACME_ENDPOINT, _INSECURE, _CA_FILE, credential
  auth:
    type: api_key                    # none | bearer | api_key
    header: x-api-key                # api_key only
    env: ACME_API_KEY                # default <PREFIX>_API_KEY / <PREFIX>_TOKEN
  metadata: {x-sdk: acme-go}         # sent with every call
  timeout: 30s                       # default per-call timeout; none if empty
  max_retries: 2                     # retries of UNAVAILABLE

source:                              # what the generated repo regenerates from (api/)
  input: buf.build/acme/shop:v1.2.0
  references:                        # other modules' services, as images
    - module: buf.build/acme/common:v1.0.0
      image: common.binpb            # buf build buf.build/acme/common:v1.0.0 -o common.binpb
  plugin: github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@v0.3.0

services:                            # the client's fields, in order (default: every service of the input)
  - proto: acme.shop.v1.ShelfService # -> client.Shelves, client.Shelves.Books
  - proto: acme.inventory.v1.Inventory
    name: Stock                      # client field; default resource plural / service name
    key: stock                       # option.WithService key; default snake_case(name)
    type: StockService               # facade type; default singular(name)+Service
    nest: []                         # other services also reachable as fields of this one
    hidden: false
    doc: Override of the proto comment.
  - proto: acme.common.v1.Locations  # from the reference image

resources:                           # naming overrides, by resource type
  shop.acme.example/Shelf: {singular: shelf, plural: shelves}

methods:                             # by full method name
  acme.shop.v1.ShelfService.LendBook: {name: Lend}
  acme.shop.v1.ShelfService.WatchShelf: {exclude: true}  # facades are unary; stubs keep it
  # A service with every method excluded (one that only streams) keeps its
  # types and gRPC stub, and gets no facade, docs or README section.

naming:                              # for languages that flatten packages into one namespace
  rename:
    acme.inventory.v1.Label: StockLabel
  collisions:                        # applied in order to names two packages declare
    - {package: acme.inventory.v1, prefix: Inventory, all: false}

errors:
  sentinels: true                    # one per (service.v1.error_reason)
  rename: {BOOK_LENT: BookOut}       # -> ErrBookOut; key domain/REASON for one domain's only
  domains: [shop.acme.example]       # default: all

docs:
  title: Acme Shop Go SDK
  intro: Markdown under the README title.
  footer: Markdown at the end of README and docs.
  resources: true                    # docs/<service>.md
  recipes:
    - title: Lending a book
      body: Markdown section.

publish:
  changelog: true
  regenerate:
    event: api-release               # repository_dispatch type
    schedule: "0 6 * * 1"

languages:
  go:
    module: github.com/acme/acme-go
    package: acme
    repository: acme/acme-go
    go_version: "1.26"
    output: sdk                      # types | grpc | sdk (each includes the one before)
    gapic: {plugin: protoc-gen-go_gapic, version: 0.65.0, service_config: retry.json}
    dependencies: {google.golang.org/grpc: v1.84.0}
    custom_files: custom             # copied verbatim; wins over a generated file of the same path
    examples: true
    lint: latest
  typescript:
    package: "@acme/shop"            # the npm package
    repository: acme/acme-typescript # default <organization>/<name>-typescript
    client: Acme                     # the client class (errors: AcmeError); default PascalCase(name)
    node_version: "22"               # CI and engines floor
    gapic: {plugin: protoc-gen-typescript_gapic, version: 5.3.0, service_config: retry.json}
    dependencies: {google-gax: ^6.13.0}  # package.json versions, over the defaults
    custom_files: custom-ts          # copied verbatim; wins over a generated file of the same path
    examples: true
  python:
    package: acme-shop               # the PyPI distribution
    module: acme                     # import name; default package with - as _
    repository: acme/acme-python     # default <organization>/<name>-python
    client: Acme                     # client classes Acme, AsyncAcme; default PascalCase(name)
    python_version: "3.10"           # the oldest supported (3.10+); CI tests it through 3.13
    gapic: {plugin: protoc-gen-python_gapic, version: 1.43.1, service_config: retry.json}
    dependencies: {grpcio: ">=1.70,<2"}  # pyproject.toml specifiers, over the defaults
    custom_files: custom-python      # copied verbatim; wins over a generated file of the same path
    examples: true
  rust:
    crate: acme-shop                 # the crate on crates.io (its GAPIC crates: acme-shop-gapic-<package>)
    repository: acme/acme-rust       # default <organization>/<name>-rust
    client: Acme                     # the client type; default PascalCase(name)
    rust_version: "1.91"             # Cargo.toml rust-version (MSRV); CI tests it and stable
    gapic: {plugin: librarian, version: 0.53.0}  # the-protobuf-project/gapic rs-v<version>
    dependencies: {google-cloud-gax: 1.15.0}     # workspace dependency versions, over the defaults
    custom_files: custom-rust        # copied verbatim; wins over a generated file of the same path
    examples: true
```

## What the Go backend generates

`languages.go.output` picks how much, each level including the one before:

| Output | Generates | Needs GAPIC |
|---|---|---|
| `types` | `pb/<name>pb`: the messages and enums, as protoc-gen-go writes them; go.mod, README, LICENSE | no |
| `grpc` | plus `*_grpc.pb.go` gRPC client stubs: a plain gRPC client library | no |
| `sdk` (default) | plus GAPIC, the client, options, errors, paging, tests, docs, examples, CI | yes |

The templates follow the same layers (`plugin/backend/golang/templates/`):

| Directory | Layer |
|---|---|
| `types/` | protobuf and gRPC: the stubs beside protoc-gen-go's messages |
| `transport/` | connection and call configuration: `option`, `internal/requestconfig`, the GAPIC dial options |
| `client/` | the facade: `Client`, services, errors, paging, its tests |
| `repo/`, `ci/`, `examples/` | README and docs, go.mod and the rest; workflows and regeneration; example skeletons |

For `sdk`:

| Path | What | Generated by |
|---|---|---|
| `*.go` at the root | `Client`/`NewClient`, one facade type per service node (`ShelfService`, `ShelfBookService`), `Error` and sentinels, `AutoPager` | protoc-gen-sdk |
| `option/` | `RequestOption` and its constructors | protoc-gen-sdk |
| `pb/<name>pb/` | messages and enums (`*.pb.go`), gRPC client stubs (`*_grpc.pb.go`) with every method, streaming and excluded ones too | protoc-gen-go (in process), protoc-gen-sdk |
| `internal/gapic/<name>/` | the GAPIC clients, as GAPIC writes them | protoc-gen-go_gapic |
| `internal/requestconfig/` | what options build up | protoc-gen-sdk |
| `client_test.go` | every method against an in-process fake gRPC server; errors, metadata, options, timeouts, retries, paging | protoc-gen-sdk |
| `README.md`, `docs/<service>.md` | install, quick start, configuration, services, errors, pagination, etags; Mermaid diagrams of the layers, the resource tree and each service | protoc-gen-sdk |
| `examples/<service>/` | runnable skeletons (plus `custom_files` examples) | protoc-gen-sdk |
| `CHANGELOG.md`, `LICENSE`, `NOTICE`, `CONTRIBUTING.md` | | protoc-gen-sdk |
| `.github/workflows/{ci,release,regenerate}.yaml` | CI with concurrency, govulncheck and OSV-Scanner; release on tag with the CHANGELOG section as notes, an SPDX SBOM and a source archive with SLSA build provenance and SBOM attestations, and a module proxy/pkg.go.dev fetch; regenerate on `repository_dispatch` and weekly, opening a PR | protoc-gen-sdk |
| `api/` | `sdk.yaml`, custom files, `buf.gen.yaml` (input + reference images): what the repository regenerates itself from | protoc-gen-sdk |

The API, in AIP terms:

| AIP | SDK |
|---|---|
| `CreateX` | `New` |
| `GetX`, `UpdateX`, `DeleteX`, `UndeleteX`, `BatchGetXs` | `Get`, `Update`, `Delete`, `Undelete`, `BatchGet` |
| `ListXs` (AIP-158) | `List` (one page, the response) + `ListAutoPaging` (`*AutoPager[*xpb.X]`, `Next/Current/Err/All`) |
| custom `:verb` | the verb: `:lend` → `Lend`; without a binding, the name minus the resource (`RotateShelfKey` → `RotateKey`) |
| child resource by pattern | nested service: `client.Shelves.Books.List` |
| etag + Get + Update | `Modify(ctx, name, edit)`: read-modify-write, retried on ABORTED |
| `REQUIRED` fields | checked before the call: `*Error` with InvalidArgument naming the field |
| `(service.v1.error_reason)` | `ErrBookLent`, `ReasonBookLent` |
| `google.protobuf.Empty` result | the method returns only `error` |

Methods take the request message itself as params: the type is real, the
field docs are the proto's, and nothing is copied field by field.

## What the Python backend generates

`lang=python` writes a package in the style of anthropic-sdk-python, on top
of GAPIC Python (`protoc-gen-python_gapic`), over gRPC:

| Path | What | Generated by |
|---|---|---|
| `src/<module>/__init__.py` | `Acme`, `AsyncAcme`, every API message and enum, `AcmeError` and one subclass per status code, `ErrorReason`, `SyncPage`/`AsyncPage`/`AsyncPaginator` | protoc-gen-sdk |
| `src/<module>/resources/<service>.py` | one sync and one asyncio class per service node (`client.shelves`, `client.shelves.books`) | protoc-gen-sdk |
| `src/<module>/_base.py`, `_client.py`, `_exceptions.py`, `pagination.py`, `types.py` | connection, environment, options, retries, error conversion, required fields, pages; the type exports | protoc-gen-sdk |
| `src/<module>/_gapic/<proto package path>/` | GAPIC's proto-plus types, clients and gRPC transports, internal | protoc-gen-python_gapic |
| `tests/` | every method, sync and asyncio, against an in-process fake gRPC server; errors and reasons, required fields, metadata, per-service and per-call options, timeouts, retries, pagination, environment | protoc-gen-sdk |
| `README.md`, `docs/<service>.md`, `examples/<service>.py` | install, quick start (sync and async), configuration, services, types, pagination, errors, retries; per-method docs; runnable skeletons | protoc-gen-sdk |
| `pyproject.toml` | hatchling + hatch-vcs (version from the tag), Python >= 3.10, ruff, mypy `--strict` (GAPIC's code excepted), pytest-asyncio | protoc-gen-sdk |
| `.github/workflows/{ci,release,regenerate}.yaml` | CI with concurrency: ruff, mypy, pytest on 3.10–3.13, build + `twine check`, pip-audit, OSV-Scanner; release on tag: CHANGELOG section as notes, SLSA provenance and SBOM attestations over the sdist and wheel, PyPI by trusted publishing (OIDC, no token) with PEP 740 attestations; regenerate on `repository_dispatch` and weekly, opening a PR | protoc-gen-sdk |

The API, in AIP terms: `CreateX` is `create`, `GetX`/`UpdateX`/`DeleteX`
`get`/`update`/`delete`, `ListXs` `list` (a page that iterates every item
of every page; asyncio: `async for`, or `await` for the first page), a
custom verb its snake_case (`lend`), a child resource a nested attribute,
`REQUIRED` fields are checked before the call, `Empty` returns `None`.
Every method takes the request's fields as keyword arguments (typed from
the proto) or the request message, plus `timeout`, `max_retries` and
`metadata`.

Types: the API's messages are GAPIC's proto-plus classes, exported from the
package root under their collision-free SDK names (`naming:`), so there is
one class per message and no wrapper to convert to or from: keyword
construction, attribute access, `==`, `to_json`/`to_dict`, docstrings from
the proto comments, and annotated fields for type checkers. The backend
flattens (like a TypeScript barrel), so the IR refuses unresolved name
collisions.

GAPIC Python runs once per proto package (its naming refuses mixed
packages), each run told the other packages are proto-plus
(`proto-plus-deps`); its output is kept under `_gapic/` with its absolute
imports re-rooted there, Google's license header replaced, and setup.py,
docs, tests, samples and the unversioned alias package left out. The facade
checks GAPIC's client, transport and type names in its output and fails
loudly if they change. Transport is gRPC only: GAPIC's REST transport needs
only a flag, but the SDK does not expose or test it.

## What the TypeScript backend generates

`lang=typescript` writes an npm package in the style of
anthropic-sdk-typescript, on top of GAPIC TypeScript
(`protoc-gen-typescript_gapic`) and google-gax: native gRPC
(`@grpc/grpc-js`) in Node.js, GAPIC's fallback mode (REST/JSON over
`fetch`, along each method's `google.api.http` binding) in browsers, web
workers and edge runtimes, chosen by environment (`transport: 'grpc' |
'rest'` forces one; `restEndpoint` names the REST gateway when it is not at
`endpoint`).

| Path | What | Generated by |
|---|---|---|
| `src/index.ts` | the package root: `Acme` (also the default export), every API message and enum, `AcmeError` and one subclass per status code, `ErrorReasons` and `is<Reason>` guards, `Page`/`PagePromise`, option types | protoc-gen-sdk |
| `src/client.ts`, `src/resources/<service>.ts` | the client (one property per service) and one class per service node (`client.shelves`, `client.shelves.books`) | protoc-gen-sdk |
| `src/types.ts` | the API's messages as interfaces and enums as string unions with a constant object of values; the google types they use (well-known types with helpers: `Timestamp.fromDate`, `Duration.fromMillis`, `FieldMask.of`, `Struct.fromJSON`) | protoc-gen-sdk |
| `src/core/` | options and environment, transport (GAPIC client per service and connection, retries of UNAVAILABLE, timeouts, `AbortSignal` cancellation, error conversion, required fields), pagination | protoc-gen-sdk |
| `src/internal/gapic/<package>/` | GAPIC's clients and retry configuration, internal | protoc-gen-typescript_gapic |
| `src/internal/gapic/protos.json`, `protos.ts` | the protobuf.js descriptors GAPIC loads (with the HTTP bindings fallback sends along), in place of GAPIC's `compileProtos` build step; the `protos.*.I<Message>` names GAPIC's signatures use | protoc-gen-sdk |
| `test/` | every method over gRPC and over REST against in-process fake gRPC and REST servers; errors, details and reasons, headers, per-service and per-call options, timeouts, retries, cancellation, required fields, pagination; the browser bundle run in a context with only browser globals against the fake REST server | protoc-gen-sdk |
| `scripts/build.mjs`, `package.json`, `tsconfig*.json`, `eslint.config.mjs`, `vitest.config.mts` | `dist/`: ESM (`index.mjs`), CommonJS (`index.js`), the self-contained browser build (`browser.mjs`, google-gax's fallback with Node.js globals shimmed, chosen by the `browser` export condition), `.d.ts`; typecheck, lint, vitest | protoc-gen-sdk |
| `README.md`, `docs/<service>.md`, `examples/<service>.ts` | install, quick start (Node.js and browser), configuration, transports and CORS, services, types, pagination, errors, retries; per-method docs; runnable examples | protoc-gen-sdk |
| `.github/workflows/{ci,release,regenerate}.yaml` | CI with concurrency: typecheck, test and build on two Node.js versions, `npm pack --dry-run`, lint, `npm audit` and signatures, OSV-Scanner; release on tag: version check, CHANGELOG section as notes, SPDX SBOM, SLSA provenance and SBOM attestations over the tarball, `npm publish --provenance` by trusted publishing (OIDC, no token); regenerate on `repository_dispatch` and weekly, opening a PR | protoc-gen-sdk |

The API, in AIP terms: `CreateX` is `create`, `GetX`/`UpdateX`/`DeleteX`/
`UndeleteX`/`BatchGetX` `get`/`update`/`delete`/`undelete`/`batchGet`,
`ListXs` `list` (a `PagePromise`: awaited, the first page; `for await`, every
item of every page), a custom verb its lowerCamelCase (`lend`), a child
resource a nested property, `REQUIRED` fields are checked before the call,
`Empty` returns `Promise<void>`. Every method takes `PartialMessage<Request>`
and `{timeout, maxRetries, headers, signal}`; `withOptions` on the client or
a service, or `services: {<key>: {...}}` in the constructor, scope options.

Types: one interface per message, describing the values google-gax hands
back in both transports (protobuf.js `toObject` with `longs: String, enums:
String, defaults: true, oneofs: true`): lowerCamelCase fields, 64-bit
integers as strings, enums as value names, scalars, lists and maps always
present, unset messages `null`, oneof members only when set. Requests take
`PartialMessage<T>` of the same interface, so there is one type per message,
nothing to convert at the boundary, and no aliases of GAPIC's protobuf.js
types (GAPIC's own signatures see open records). The backend flattens, so
the IR refuses unresolved name collisions.

GAPIC TypeScript runs once per proto package, shown only that package's
selected services (each given the client's host if it has no
`google.api.default_host`); of its output only `<service>_client.ts` and its
retry configuration are kept, with Google's license header replaced and the
paths of the descriptors and package.json adjusted to `src/internal/gapic/`.
The facade reads each client's class, inner call names and paged methods
back from that output and fails loudly if they change. The facade calls
GAPIC's inner calls (not its public methods), which return cancellable
promises, so an `AbortSignal` cancels the call on the wire.

## What the Rust backend generates

`lang=rust` writes a Cargo workspace whose root is the SDK crate, on top of
the GAPIC crates of [librarian](https://github.com/googleapis/librarian),
Google's Rust GAPIC generator (the one behind google-cloud-rust), with its
gRPC transport. Google ships no Rust protoc plugin: librarian is a CLI that
compiles `.proto` sources itself, so the backend runs it in a temporary
monorepo (a `librarian.yaml`, a `google.api.Service` YAML per package, one
library per proto package) with protoc-gen-sdk itself on its PATH as
`protoc`, answering librarian's and prost-build's protoc calls from the
descriptors buf compiled (`plugin/backend/rust/protoc.go`). Generating
needs librarian, cargo, rustfmt and taplo, and the crates.io index.

| Path | What | Generated by |
|---|---|---|
| `src/lib.rs` | the crate root: `Acme`, every API message and enum (the GAPIC crates' own types, re-exported under their collision-free SDK names), `Error`, `Code`, `ErrorReason`, `Pager`, `wkt` | protoc-gen-sdk |
| `src/client.rs` | `Acme` and `ClientBuilder`: endpoint, TLS, API key or token, metadata, timeouts, retries, from the builder or the environment | protoc-gen-sdk |
| `src/<service>.rs` | one type per service node (`client.shelves()`, `client.shelves().books()`) | protoc-gen-sdk |
| `src/error.rs`, `pager.rs`, `options.rs`, `credentials.rs` | errors with the status code and ErrorInfo reason, auto-paging, per-call options, the headers every call sends | protoc-gen-sdk |
| `gapic/<crate>-gapic-<package>/` | the GAPIC client and types of each proto package, as librarian writes them (license header replaced, version from the workspace) | librarian |
| `tests/` | every method against an in-process fake gRPC server; errors and reasons, REQUIRED fields, metadata and credentials, retries, timeouts, auto-paging | protoc-gen-sdk |
| `README.md`, `docs/<service>.md`, `examples/<service>.rs` | install, quick start, configuration, services, types, pagination, errors, retries; per-method docs; runnable examples — every Rust snippet formatted with rustfmt | protoc-gen-sdk |
| `Cargo.toml` | the workspace (the SDK crate and its GAPIC crates), dependency versions, lints; version `0.0.0`, set from the tag at release | protoc-gen-sdk |
| `.github/workflows/{ci,release,regenerate}.yaml` | CI with concurrency: cargo fmt, clippy `-D warnings`, tests on stable and the MSRV, rustdoc `-D warnings`, `cargo package`, cargo-audit, OSV-Scanner; release on tag: CHANGELOG section as notes, SPDX SBOM, SLSA provenance and SBOM attestations over the packaged crates, `cargo publish --workspace` by crates.io trusted publishing (OIDC, no token); regenerate on `repository_dispatch` and weekly, opening a PR | protoc-gen-sdk |

The API, in AIP terms: `CreateX` is `create`, `GetX`/`UpdateX`/`DeleteX`
`get`/`update`/`delete`, `ListXs` `list` (one page) and `list_auto_paging`
(a `Pager` of every item of every page, also a `futures::Stream`), a custom
verb its snake_case (`lend`), a child resource a nested service,
`REQUIRED` fields are checked before the call (`Code::InvalidArgument`),
`Empty` returns `()`. Every method takes the request message, built with
`new()` and the `set_*` methods. Streaming and long-running methods are
refused with the `sdk.yaml` key that leaves them out. The Google packages
the API's messages use (`google.type`, ...) are re-exported as their
published crates (`google_cloud_type`), like the well-known types (`wkt`).

## The IR

`plugin/ir` is language-neutral and serializes to JSON (`lang=ir`; golden in
[testdata/cases/acme/golden/ir/ir.json](testdata/cases/acme/golden/ir/ir.json)).
References are by full proto name.

| Type | Carries |
|---|---|
| `API` | name, title, `Client`, `Services`, `Resources`, `Messages`, `Enums`, `Files`, `Errors`, warnings |
| `Client` | host, port, TLS, env prefix, auth kind/header/env, static metadata, timeout, retries |
| `Service` | field name, option key, facade type name, path from the client, proto service, package, default host, resource, doc, `Methods`, `Children` (nested by pattern), `Nested` (from `nest`) |
| `Method` | SDK verb, RPC, full name, gRPC path, AIP `Kind`, custom verb, input/output, resource, field roles (name, parent, resource, id, update mask, etag), `Required`, `Pagination`, streaming, LRO, `HTTP` (verb, path template, body — for REST/fallback transports), doc |
| `Pagination` | page size/token fields, next-token field, items field and type |
| `Resource` | type, patterns, singular/plural, message, parents, etag field |
| `Message`, `Field`, `Enum` | collision-free SDK name (+ nesting path), fields with type, cardinality, oneof, field behaviors, resource references, docs |
| `ErrorDomain`, `ErrorReason` | domain, enum, reason, sentinel stem, code, description, fix, detail kind, retryable |

## Why GAPIC runs as a subprocess

The Go backend builds a `CodeGeneratorRequest` per proto package and runs
`protoc-gen-go_gapic` itself, instead of documenting a second plugin entry
in `buf.gen.yaml`:

- GAPIC must see each API file with the `go_package` of its `pb/<name>pb`
  package and run once per proto package (each run writes its own
  `helpers.go`/`auxiliary.go`). In `buf.gen.yaml` that is a managed-mode
  override per file and a plugin entry per package, kept in sync with
  `sdk.yaml` by hand.
- The facade must know what GAPIC produced — the client type per service,
  which methods it pages — and only the orchestrating plugin sees GAPIC's
  output. It reads it back with `go/ast` and fails loudly if GAPIC's shape
  changes.
- One plugin entry, one `buf generate`, one repository.

GAPIC's files are kept as GAPIC writes them (only the license header is
replaced, and its example tests are left out).

## Writing a backend

A backend implements `plugin/backend.Backend`: `Name()` (the `lang=`
value), `Flatten()` (whether every package's types share one namespace —
then the IR refuses unresolved name collisions), `Reserved()` and
`Generate(*backend.Input)`. From the IR, a TypeScript or Python backend
needs:

- `Services` (with `Children`/`Nested`) for the client tree and facade
  classes, `Key` for per-service options, `TypeName` for class names;
- per `Method`: `Name`, `Kind`, `Input`/`Output`, `Pagination` (auto-paging),
  `Required` (client-side checks), `HTTP` (verb, path template, body — GAPIC
  fallback/REST in browsers), `GRPCPath`, `Doc`;
- `Messages`/`Enums` with their `Name` (collision-free under `naming`) for a
  flattened types barrel, or `Package`/`File` for per-package modules;
- `Errors` for error classes and reason constants;
- `Client` for defaults, environment variables and auth;
- `Resources` for docs and diagrams.

`backend.Input.Request` is the raw request, for running the language's GAPIC
plugin the way `plugin/backend/golang/gapic.go` does.

## Development

How the repository is laid out, its scripts, the baseline and the decisions
behind the port to kiln are in [docs/developing.md](docs/developing.md); the
tests are in [docs/testing.md](docs/testing.md). The tests need kiln 0.4.4 (0.4.3 also passes them).

```sh
go test ./...                                     # goldens, determinism, refusals, integration
go test ./plugin/generator -run TestGolden -update  # rewrite the goldens
go test -short ./...                              # without the GAPIC integration test
```

- `examples/acme`: a two-package API, api-linter clean (`scripts/aip.sh`, no
  rule disabled): resources, a nested resource, a custom verb, paging, an
  etag, error reasons, a name collision.
- `testdata/cases/acme`: goldens for the IR and the Go repository generated
  from it (`gapic=off`, so goldens do not depend on the installed GAPIC);
  `imports/` stands in for its BSR dependency on service.v1.
- `testdata/cases/acme-streaming`: a service with a method of each streaming
  shape excluded from the facade, and a service that only streams (types
  and stub, no facade); the gRPC stubs keep every method, and the
  integration test builds it with GAPIC.
- `plugin/generator/integration_test.go` generates acme with the real GAPIC
  plugin and runs `go build`, `go vet` and the generated SDK's own tests
  against a fake gRPC server.
- `testdata/python/acme`: the acme example with `languages.python`, and the
  golden Python repository (`gapic=off`); `go test ./plugin/generator -run
  TestPythonGolden -update` rewrites it. `TestIntegrationPythonSDK`
  generates it with `protoc-gen-python_gapic` and runs `pip install -e
  .[dev]`, pytest, ruff and mypy in a virtual environment (Python 3.10+ from
  `python3.x` on PATH or `$SDK_PYTHON`; skipped without the plugin or
  Python).
- `testdata/typescript/acme`: the acme example with `languages.typescript`,
  and the golden TypeScript repository (`gapic=off`); `go test
  ./plugin/generator -run TestGoldenTypeScript -update` rewrites it.
  `TestIntegrationTypeScriptSDK` generates it with
  `protoc-gen-typescript_gapic` (`$PROTOC_GEN_TYPESCRIPT_GAPIC` or PATH) and
  runs `npm install`, `npm ci`, typecheck, lint, `npm test` and `npm run
  build`; skipped without Node.js or the plugin.
- `testdata/rust/acme`: the acme example with `languages.rust`, and the
  golden Rust repository (`gapic=off`, formatted with rustfmt, which it
  needs); `go test ./plugin/generator -run TestRustGolden -update` rewrites
  it. `TestIntegrationRustSDK` generates it with librarian and runs `cargo
  fmt --check`, `cargo test`, clippy and rustdoc on it; skipped without
  librarian, cargo, rustfmt or taplo. `$SDK_CARGO_TARGET` keeps its target
  directory between runs.
- `testdata/gapic/resource-definition`: two packages, one declaring the
  other's resource type with a file-level `google.api.resource_definition`
  (AIP-123); `TestIntegrationPythonResourceDefinition` generates it with
  GAPIC Python.
- `plugin/generator/snippets_test.go` checks every code snippet of the
  golden READMEs and docs with its language's formatter (gofmt, ruff,
  prettier, rustfmt; each skipped when not installed).

Generated files are stamped with the release version (`-ldflags -X
…/plugin/version.Version=`), a tagged `go install` version, or `dev`, never
a VCS pseudo-version.

## Release

Supply chain, on both this repository and the SDKs it generates: SPDX SBOMs
(syft), SLSA build provenance as GitHub artifact attestations (Sigstore,
verifiable with `gh attestation verify`), cosign keyless signatures over the
checksums here, and govulncheck and OSV-Scanner in CI.

1. Merge to `main` with the pull request workflows green: Test, Lint, Bazel,
   Same output and Action.
2. Stamp the version: `scripts/set-version.sh X.Y.Z` writes it into
   `MODULE.bazel`; commit that on `main`. The `verify` job of `release.yaml`
   runs `scripts/set-version.sh --check` and refuses a tag whose version is
   not stamped.
3. Tag `vX.Y.Z` and push the tag. `release.yaml` makes a draft release with the
   source archive, then runs GoReleaser: binaries for linux/darwin/windows ×
   amd64/arm64 (version stamped by ldflags), an SBOM per archive, signed
   checksums and provenance attestations, added to the draft. It then
   publishes the release, and the cask job commits the `protoc-gen-sdk` cask to
   `the-protobuf-project/homebrew-tap` with the walle GitHub App when its
   variable and key reach the repository, else with the repository's
   `HOMEBREW_TAP_GITHUB_TOKEN`. The Bazel Central Registry job runs only when
   `BCR_PUBLISH_TOKEN` is set; the major tag (`v0`) moves to the release, not
   for a pre-release. The notes come from
   `.github/workflows/release_prep.sh`. See
   [docs/developing.md](docs/developing.md#before-releasing).
4. Generated SDK repositories pick the version up through `source.plugin`
   (or `@latest`) on their next regenerate run.

## License

Apache-2.0. See [LICENSE](LICENSE).
