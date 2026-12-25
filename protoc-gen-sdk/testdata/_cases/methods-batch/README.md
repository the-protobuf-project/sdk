# methods-batch

Pins the four batch methods on one top-level resource, `acme.tags.v1.Tag`: BatchGet (`names`), BatchCreate and BatchUpdate (`requests`, each a Create or Update request) and BatchDelete (`names`, returns Empty). The resource is top-level, so the batch requests have no `parent`. Get and List are there so that the resource has the methods AIP-121 wants.

## Files

- `proto/acme/tags/v1/tags.proto`: the API.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-I proto proto` reports nothing. No warning is intended.

## Old plugin (lang=ir)

Classifies them as `batch_get`, `batch_create`, `batch_update` and `batch_delete`, with `required` set to `names` or `requests`. The SDK names BatchCreate `BatchNew`.
