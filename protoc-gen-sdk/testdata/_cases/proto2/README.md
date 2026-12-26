# proto2

Pins a `syntax = "proto2"` API: `required string title`, `optional` fields, a default (`page_count` 100, `binding` `BINDING_PAPERBACK`, a group field default `stars` 3), a group (`optional group Review = 7`), a packed repeated field, an extension range with `extend Book { optional string isbn = 100; }`, and an enum (`Binding`, closed in proto2). Standard methods return the resource.

## Files

- `proto/acme/library/v1/library.proto`: the API.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-D warnings` exits 1 with one `core::0191::proto-version` warning: all API protos must use proto3. It is intended; the proto2 syntax is what the case pins.

## Old plugin (lang=ir)

Accepted. Fields of `Book`: `optional: true` for `optional` fields and the group; `title` (`required`) has no `optional` and has the `REQUIRED` behavior, which the IR cannot tell from a proto3 field; `repeated` for `tags` and `ratings`. Not in the IR: default values, the packed option, the extension `isbn` and the extension range, the comment of the group field. The group is a message `acme.library.v1.Book.Review` and a field `review` of type `message`. The enum `Binding` is an ordinary enum; nothing marks it closed.
