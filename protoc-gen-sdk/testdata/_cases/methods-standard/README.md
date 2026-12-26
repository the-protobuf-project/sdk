# methods-standard

Pins the six standard methods on one top-level resource, `acme.notes.v1.Note`: Get, List, Create, Update, Delete and Undelete. Delete is a soft delete, so it returns the resource, and Undelete is the AIP-164 custom method `:undelete`. The resource has an etag and the four AIP-164 times.

## Files

- `proto/acme/notes/v1/notes.proto`: the API.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-I proto proto` reports nothing. No warning is intended.

## Old plugin (lang=ir)

Classifies the methods as `get`, `list`, `create`, `update`, `delete` and `undelete`, all on `notes.acme.example/Note`. Create is named `New` in the SDK. List has paging, Create has `id_field`, Update has `update_mask_field`, Delete has `etag_field`. Undelete has no signature.
