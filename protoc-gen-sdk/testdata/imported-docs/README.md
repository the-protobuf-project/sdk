# imported-docs

Pins the comments of types that `proto/` uses but does not generate. `imports/acme/common/v1/measures.proto` (package `acme.common.v1`, compiled and not generated) has a commented message `Weight` (several paragraphs, a list, a code span), a message `Weight.Tolerance` nested in it, an enum `Unit` with commented values, two values with a trailing comment only (`UNIT_POUND`) or none (`UNIT_OUNCE`), and a field with a trailing comment. `acme.parcels.v1.Parcel` uses `Weight`, `Unit`, `Weight.Tolerance` and `repeated Weight` as field types.

## Files

- `proto/acme/parcels/v1/parcels.proto`: the API.
- `imports/acme/common/v1/measures.proto`: the imported types.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-D warnings` exits 1 with three `core::0215::foreign-type-reference` warnings, on `weight`, `weight_tolerance` and `item_weights` (the `billing_unit` enum is not reported). They are intended: using a documented type of another package is what the case pins, and no common type or resource name replaces it.

## Old plugin (lang=ir)

The IR holds `acme.common.v1.Weight`, `Weight.Tolerance` and `Unit` among `messages` and `enums`, with the comments of their file (protoc 37.0 sends them): the `Weight` comment keeps its paragraphs, with each line's leading space cut by one; field and enum value comments are there. Trailing comments are dropped (`UNIT_POUND` and `UNIT_OUNCE` have no `doc`; the field with a trailing comment keeps its leading text, including the words `// trailing`). `files` lists the imported file with `package`, and `parcels.proto` lists it in `dependencies`.
