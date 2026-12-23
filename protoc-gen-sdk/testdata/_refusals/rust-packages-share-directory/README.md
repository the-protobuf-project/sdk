# rust-packages-share-directory

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/view.go:295`.
- Trigger: Packages acme.notes.v1 and acme.notes.v2 are declared in the same directory acme/notes/v1 (notes.proto and extra.proto).

## Message expected

```text
--sdk_out: sdk: rust: proto packages acme.notes.v1 and acme.notes.v2 share the directory acme/notes/v1; librarian generates one directory per crate
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
