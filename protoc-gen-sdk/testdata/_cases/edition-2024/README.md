# edition-2024

Pins an `edition = "2024"` API with features set on the file, on a message and on fields: `features.field_presence = IMPLICIT` on the file and `EXPLICIT` on `subtitle` and `state`; `features.message_encoding = DELIMITED` on `body`; `features.repeated_field_encoding = EXPANDED` on `revisions`; `features.enum_type = CLOSED` on the enum `Note.State` (its field needs explicit presence); `features.json_format = LEGACY_BEST_EFFORT` on the message `Note` (protoc 37.0 accepts no other feature on a message: field_presence, message_encoding, enum_type and repeated_field_encoding are file, field or enum features). What 2024 adds, that 2023 does not accept: `features.default_symbol_visibility` (set to `EXPORT_TOP_LEVEL` on the file), the `export` keyword (on the nested enum `Note.State`) and the `local` keyword (on the top-level `CreateNoteRequest`), and `import option` (`google/api/field_info.proto`, used by `request_id`). `java_multiple_files` is removed in 2024, so the file does not set it. `title` is a plain required field, because kiln warns that required fields are deprecated in 2024. The API is the same as in `edition-2023`.

## Files

- `proto/acme/notes/v1/notes.proto`: the API.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-D warnings` exits 1 with one `core::0191::proto-version` warning: all API protos must use proto3. It is intended; the edition is what the case pins.

## Old plugin (lang=ir)

Refused, by protoc:

```
acme/notes/v1/notes.proto: is an editions file, but code generator protoc-gen-sdk hasn't been updated to support editions yet.  Please ask the owner of this code generator to add support or switch back to proto2/proto3.

See https://protobuf.dev/editions/overview/ for more information.--sdk_out:
```

Under kiln (`kiln --emit=sdk=DIR` with the old binary on PATH): `error[kiln::generator-failed]: protoc-gen-sdk does not support editions, which acme/notes/v1/notes.proto uses`. There is no `ir.json`; the case records the refusal.
