# refs-two-modules

Pins an SDK over two modules: `acme.orders.v1.OrderService` is in `proto/` (the module being generated), `acme.billing.v1.InvoiceService` (standard methods and the custom method `PayInvoice`) is in `refs/billing/` and is read from a reference image. `sdk.yaml` lists both services. `Order.total` is a `google.type.Money`, a type that is in the request and also in the billing image (built with `--include_imports`), so the plugin must merge the two copies. `Order.invoice` is a resource reference to `billing.acme.example/Invoice`, a type only the image defines.

## Files

- `proto/acme/orders/v1/orders.proto`: the module being generated.
- `refs/billing/acme/billing/v1/billing.proto`: the second module. The capture script builds it into a descriptor-set image, `protoc -I refs/billing -I <include> --include_imports --descriptor_set_out=billing.binpb`, and passes it as `references=`. `sdk.yaml`'s `source.references` names the same image (`billing.binpb`, which is not in the repository).
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 reports nothing on `proto/` and nothing on `refs/billing/`. No warning is intended. `proto/` does not import any billing file, so `protoc -I proto -I include` compiles it alone; the billing types reach the plugin only through the image.

## Old plugin (lang=ir)

With `references=<image>` the IR has both services (`Orders`: New, Get, List; `Invoices`: New, Get, List, Pay with kind `custom`), both resources, and both files in `files`. `google.type.Money` is not in `messages`. Comments of the billing types are in the IR only if the image was built with `--include_source_info`; without it `Invoice` and its service have no `doc` (checked both ways).
