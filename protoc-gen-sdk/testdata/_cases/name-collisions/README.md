# name-collisions

Pins names that three packages share. `acme.catalog.v1`, `acme.warehouse.v1` and `acme.shipping.v1` each declare `ItemService`, the resource message `Item` with a nested enum `Item.Kind` and a nested message `Item.Detail`, the message `Label`, the enum `Tier`, and `CreateItemRequest`, `GetItemRequest`, `ListItemsRequest` and `ListItemsResponse`. Each resource sits under its own parent (`catalogs/*`, `warehouses/*`, `carriers/*`) so that the routes differ. `sdk.yaml` has `naming.collisions` (`acme.warehouse.v1` with prefix `Warehouse`; `acme.shipping.v1` with prefix `Shipping` and `all: true`), `naming.rename` (`acme.catalog.v1.Tier` to `ProductTier`), and service names `Stock` and `Parcels` for the two services that would otherwise be `Items` too.

## Files

- `proto/acme/catalog/v1/catalog.proto`, `proto/acme/warehouse/v1/warehouse.proto`, `proto/acme/shipping/v1/shipping.proto`: the three packages.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-D warnings` reports nothing. No warning is intended. An earlier draft gave the three resources the same collection (`items/{item}`, `/v1/items`); the old plugin refused it (see below), and it was a real design fault (the routes were ambiguous), so the resources have parents.

## Old plugin (lang=ir)

- Message and enum names: catalog keeps `Item`, `Label`; warehouse becomes `WarehouseItem`, `WarehouseLabel`, `WarehouseTier`, `WarehouseCreateItemRequest`; shipping `Shipping...`; `acme.catalog.v1.Tier` is `ProductTier`. Nested types take the parent's SDK name in `name` (`Item.Detail` of warehouse has `name` `WarehouseItem`, `proto_name` `Detail`, `path` `[Detail]`).
- Services: `Items` / `ItemService`, `Stock` / `StockService`, `Parcels` / `ParcelService`.
- Oddity, recorded and not fixed: `resources` has one entry, `catalog.acme.example/Item`, and all three services, and every method of them, have `resource: catalog.acme.example/Item`, although the `Item` messages of warehouse and shipping carry their own resource types.
- Refusal of the draft with equal routes: `sdk: ambiguous routes: POST "/v1/items" (acme.catalog.v1.ItemService.CreateItem binding 0) and POST "/v1/items" (acme.shipping.v1.ItemService.CreateItem binding 0) both match "/v1/items", and neither is more specific`.
