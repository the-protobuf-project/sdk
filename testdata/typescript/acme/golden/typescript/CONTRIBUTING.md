# Contributing

This repository is generated: everything in it except `api/` is written by
[protoc-gen-sdk](https://github.com/the-protobuf-project/sdk) from the API's
protos and `api/sdk.yaml`. Changes to generated files are overwritten by the
next regeneration.

- To change the SDK's shape (names, services, docs, options), edit
  `api/sdk.yaml` and regenerate.
- To change the API, change its protos; the regenerate workflow picks up the
  new release.

## Develop

```sh
npm ci
npm run typecheck
npm run lint
npm test            # against fake gRPC and REST servers, plus the browser bundle
npm run build       # dist/: ESM, CommonJS, browser bundle, .d.ts
```

## Regenerate locally

```sh
brew install bufbuild/buf/buf the-protobuf-project/tap/protoc-gen-typescript-gapic
brew install --cask the-protobuf-project/tap/kiln@0.4.3
go install github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@latest
bash scripts/generate.sh
```

`scripts/generate.sh` builds the reference images, runs `buf generate` in
`api/`, then `npm install`, type-checks, lints, tests and builds.

## Release

1. Add a `## [X.Y.Z]` section to `CHANGELOG.md` and set `version` in
   `package.json` to `X.Y.Z`.
2. Merge, then tag `vX.Y.Z` and push the tag. The release workflow tests,
   builds, publishes to npm with provenance (trusted publishing, no token),
   and creates the GitHub release with the CHANGELOG section, an SBOM and
   build provenance attestations.
