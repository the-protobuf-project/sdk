# patterns-parents

Pins resource patterns and parents in `acme.workspace.v1`, over three files and three services:

- `Document` (`documents.proto`) has two patterns, `projects/{project}/documents/{document}` and `folders/{folder}/documents/{document}`, so two parents, `Project` and `Folder`. Get and List have an `additional_bindings` entry for the second.
- `Project`, `Dataset`, `Table` (`tree.proto`) are a three-level tree.
- `Region` is a file-level `google.api.resource_definition` with no message; `Cluster` is its child, and `Dataset.region` refers to it.
- `DatasetAlias` (`aliases.proto`, its own service) is a different resource whose pattern has the same shape as `Dataset`: `projects/{proj}/datasets/{alias}`.

## Files

- `proto/acme/workspace/v1/tree.proto`, `documents.proto`, `aliases.proto`: the API.
- `sdk.yaml`: all four languages, the three services in order.

## Lint

kiln 0.4.2 `-I proto proto` reports two warnings, both for `DatasetAlias`, whose pattern is the shape this case pins:

- `core::0123::resource-pattern-plural`: the collection must be `datasetAliases`.
- `core::0123::resource-pattern-singular`: the last segment must include `{dataset_alias}`.

## Old plugin (lang=ir)

Gives `Document` the parents `Folder` and `Project`, and a method keeps only its first binding as `http` with the others in `additional_http`. `Region` has no resource of its own and `Cluster` has it as parent. Because of `DatasetAlias`, the parent of `Table` is recorded as `DatasetAlias` and not `Dataset`, so `Tables` is a top-level node of `Tree` and not below `Projects.Datasets`.
