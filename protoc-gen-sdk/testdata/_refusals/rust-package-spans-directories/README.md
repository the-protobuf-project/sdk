# rust-package-spans-directories

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-off`.
- Error site: `plugin/backend/rust/view.go:284`.
- Trigger: Package acme.notes.v1 has files in two directories: acme/notes/v1/notes.proto and acme/notes/extra.proto (Note has a field of type Extra).

## Message expected

```text
--sdk_out: sdk: rust: proto package acme.notes.v1 spans the directories acme/notes and acme/notes/v1; librarian generates one directory per crate
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
