# pagination-nonaip

Pins List methods whose paging is not AIP-158 in `acme.catalog.v1.CatalogService`. Each has its own resource and a Get:

| Method | Paging |
|---|---|
| `ListProducts` | the control: `page_size`, `page_token`, `next_page_token`, one repeated field |
| `ListOrders` | `max_results` in place of `page_size` |
| `ListInvoices` | `page_size` is `uint32` |
| `ListRates` | the items are a map, `map<string, Rate>` |
| `ListEvents` | two repeated fields, `events` and `alerts` |

## Files

- `proto/acme/catalog/v1/catalog.proto`: the API.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-I proto proto` reports seven warnings, all of them the shapes this case pins:

- `core::0158::request-page-size-field` on `ListOrdersRequest` (no `page_size`).
- `core::0132::request-unknown-fields` on `max_results`.
- `core::0141::forbidden-types` on the `uint32` page size.
- `core::0158::request-page-size-field` on the `uint32` page size (must be a singular int32).
- `core::0158::response-repeated-first-field` on the map `rates`.
- `core::0121::resource-must-support-list` for `Rate`: kiln does not take `ListRates` for a List method, as its items are a map.
- `core::0132::response-unknown-fields` on `alerts`.

## Old plugin (lang=ir)

Pages `ListOrders` by `max_results` and `ListInvoices` by `page_size` (the `uint32` is not refused). For `ListEvents` it takes the first repeated field, `events`, as the items and ignores `alerts`. For `ListRates` it sets no `pagination` at all, though the kind is `list`.
