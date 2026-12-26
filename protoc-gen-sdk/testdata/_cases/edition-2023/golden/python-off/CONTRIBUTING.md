# Contributing

This repository is generated: everything in it except `api/` is written by
[protoc-gen-sdk](https://github.com/the-protobuf-project/sdk) from the API's
protos and `api/sdk.yaml`, with Google's GAPIC generator for Python
underneath. Changes to generated files are overwritten by the next
regeneration.

- To change the SDK's shape (names, services, docs, options), edit
  `api/sdk.yaml` and regenerate.
- To change the API, change its protos; the regenerate workflow picks up the
  new release.

## Develop

```sh
python -m venv .venv && . .venv/bin/activate
pip install -e '.[dev]'
pytest && ruff check . && mypy
```

## Regenerate locally

```sh
pip install gapic-generator==1.43.1 pypandoc_binary  # protoc-gen-python_gapic (and pandoc)
brew install --cask the-protobuf-project/tap/kiln@0.4.4
go install github.com/the-protobuf-project/sdk/plugin/cmd/protoc-gen-sdk@v0.3.0
bash scripts/generate.sh
```

`scripts/generate.sh` runs `buf generate` in `api/`, then installs the
package and runs the tests, ruff and mypy.

## Release

1. Add a `## [X.Y.Z]` section to `CHANGELOG.md` and merge it.
2. Tag `vX.Y.Z` and push the tag. The release workflow tests, builds the
   sdist and wheel (the version comes from the tag), attests their build
   provenance and SBOM, publishes the GitHub release with the CHANGELOG
   section as notes, and publishes to PyPI by trusted publishing (OIDC; no
   token), with PEP 740 attestations.

PyPI needs a trusted publisher for this repository once: project
`acme-notes`, workflow `release.yaml`, environment `pypi`.
