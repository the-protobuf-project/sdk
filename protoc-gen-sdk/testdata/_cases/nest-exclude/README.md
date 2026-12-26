# nest-exclude

Pins the `sdk.yaml` keys `services[].nest`, `methods[].exclude` and `methods[].name` over two services of `acme.nest.v1` (`CatalogService` with `Item`, `ReportService` with `Report`):

- `services[0].nest: [Reports]` makes the Reports service a field of Catalog as well as of the client; services are named by their client field, here `name: Catalog` and `name: Reports`.
- `methods.acme.nest.v1.CatalogService.PreviewItem` and `methods.acme.nest.v1.ReportService.PruneReports` have `exclude: true`.
- `methods.acme.nest.v1.CatalogService.ArchiveItem` has `name: Retire`.

## Files

- `proto/acme/nest/v1/catalog.proto`, `reports.proto`: the API.
- `sdk.yaml`: all four languages and the three keys above.

## Lint

kiln 0.4.2 `-I proto proto` reports nothing. No warning is intended.

## Old plugin (lang=ir)

`Catalog` has `nested: [Reports]`. The excluded methods are absent from `ir.json`. `ArchiveItem` is named `Retire`, kind `custom`.
