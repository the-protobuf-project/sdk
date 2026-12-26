# methods-custom

Pins one custom method of each shape, in `acme.docs.v1.DocService` (resources `Folder` and `Doc`):

| Method | Shape |
|---|---|
| `ArchiveDoc` | on a resource: `name` has `resource_reference.type`, path `:archive` |
| `ImportDocs` | on a collection: `parent` has `resource_reference.child_type`, path `.../docs:import` |
| `NormalizeText` | bound to no resource: no name or parent field, path `/v1/text:normalize` |
| `ExportDoc` | a GET binding with an `additional_bindings` POST binding |
| `DuplicateDoc` | no HTTP verb suffix: the path ends in `/duplicate`, not `:duplicate` |

## Files

- `proto/acme/docs/v1/docs.proto`: the API.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-I proto proto` reports one warning, which is the shape `DuplicateDoc` exists to pin:

- `core::0136::http-uri-suffix` on `DuplicateDoc`: the URI has no `:duplicate` suffix.

## Old plugin (lang=ir)

Places `ArchiveDoc`, `ImportDocs`, `ExportDoc` and `DuplicateDoc` under `Folders.Docs` with kind `custom`; `ImportDocs` is there too although it is bound to the parent. `ExportDoc` keeps its second binding in `additional_http`. `NormalizeText` has kind `service`, no resource, and sits on the root `Folders` node. `DuplicateDoc` has no `verb` in its `http`.
