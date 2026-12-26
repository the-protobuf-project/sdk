# Editions

protoc-gen-sdk reads proto2, proto3 and editions 2023 and 2024. Its response
declares the range `EDITION_PROTO2` to `EDITION_2024` and
`FEATURE_SUPPORTS_EDITIONS` (with `FEATURE_PROTO3_OPTIONAL`), so protoc, buf
and kiln run it on a file of any of them. A backend reads the features of a
field (presence, packed or expanded encoding, delimited messages, closed
enums, JSON format) as kiln's graph resolves them for each element, never from
the file's `syntax` line.

## The GAPIC generators

Each language's client is written by a GAPIC program, run at the version
sdk.yaml pins (the defaults below). What each takes was observed by running it:
the program was given the request protoc builds for
`protoc-gen-sdk/testdata/_cases/edition-2023` and `edition-2024` (a
`CodeGeneratorRequest` with the files and their imports, the case's
parameters), and its response was read: `supported_features`,
`minimum_edition`, `maximum_edition`, `error`, and the files.

| Program | Version | Edition 2023 | Edition 2024 | How it was observed |
| --- | --- | --- | --- | --- |
| protoc-gen-go_gapic | 0.65.0 | no | no | Declares `supported_features` 1 (proto3 optional only) and no editions. It runs and writes 11 files, but with explicit presence (the default of edition 2023, and `optional` fields) the pagination code is `req.PageSize = int32(pageSize)`, which does not compile against `PageSize *int32` of the messages protoc-gen-go writes: it tells explicit presence from implicit only by `proto3_optional`. |
| protoc-gen-python_gapic | 1.43.1 | no | no | Declares `supported_features` 1 and no editions. It runs and writes 53 files, but `types/notes.py` rebuilds the messages as proto3: `subtitle` (explicit presence), `title` (required), `body` (delimited, a group on the wire) and `revisions` (expanded) lose what the edition set, so the client would send other bytes; only `enum_type` is kept (`_pb_options`). |
| protoc-gen-typescript_gapic | 5.3.0 | yes (declared) | no | Declares `supported_features` 3 (proto3 optional, editions), `minimum_edition` 998 (proto2), `maximum_edition` 1000 (2023). It also runs on edition 2024 and writes 21 files, but protoc and kiln would refuse it: 2024 is above its range. The SDK's own TypeScript backend refuses every editions file (below). |
| librarian (Rust) | 0.53.0 | no | no | `librarian generate` stops in prost-build: `unknown syntax: editions` (`prost-build-0.14.6/src/code_generator/syntax.rs`), for both. |

A program that is not on this list, or at another version, is checked by the
same limits: the SDK does not run it to find out.

## What the SDK does

With GAPIC (the default), before it runs any GAPIC program the SDK looks at
the edition of every file to generate. If a file is in an edition the language's
program does not take, the SDK writes nothing and says so, naming the file, the
edition, the program and its version, and what to do:

```text
sdk: editions: acme/notes/v1/notes.proto is in edition 2023, which protoc-gen-python_gapic 1.43.1 does not take: it declares no editions support and rebuilds the messages as proto3, which loses their presence, encoding and required fields. Declare the file in proto2 or proto3, or do not generate this language for this API
```

With `gapic=off` (the golden tests; no GAPIC program runs, so there is
nothing to refuse):

| Language | proto2 and proto3 | Edition 2023 and 2024 |
| --- | --- | --- |
| `lang=ir` | written | written |
| Go | written | written; the `.pb.go` files are protoc-gen-go's own |
| Python | written | written |
| Rust | written | written |
| TypeScript | written | refused: `sdk: typescript: TYPE is declared in FILE, an editions file; the TypeScript backend supports proto2 and proto3 files only` |

The TypeScript refusal is decided from kiln's graph (the file's `syntax` is
`editions`), and names the first type it reaches. It comes with GAPIC too:
the backend builds `protos.json` first, before it looks for or runs
protoc-gen-typescript_gapic (which takes edition 2023, so the SDK's check above
does not run for it), and no outside program has run when it refuses.

With GAPIC, then: proto2 and proto3 in every language; editions in none
today. A language takes an edition when its GAPIC program does: raise the limit
in `plugin/generator/editions.go` with the observation that justifies it.

## Known limits

- In an editions file, the key and value of a map entry are not marked
  optional in the SDK's IR. kiln's graph has no map-entry messages, so the SDK
  rebuilds them with protoc's `XxxEntry` naming, and marks them optional only
  for proto2.
- The SDK's IR does not carry `required`, delimited, expanded (except
  TypeScript's `packed=false` handling), closed enums or `json_format`.
- Go GAPIC refuses every editions file, also one with implicit presence only.
