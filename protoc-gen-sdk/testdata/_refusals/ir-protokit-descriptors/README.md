# ir-protokit-descriptors

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1219`
- Triggered by: two selected services live in files of one Go import path whose go_package names differ (...;notesv1 and ...;other), which protogen refuses.

## Message expected (ERROR.txt)

Modes go-gapic, python-gapic, typescript-off, typescript-gapic, rust-off:

```
--sdk_out: sdk: descriptors: Go package "example.com/acme/notes/v1" has inconsistent names other (acme/notes/v1/extra.proto) and notesv1 (acme/notes/v1/notes.proto)
```

Modes ir, go-off, python-off, rust-gapic:

```
--sdk_out: sdk: descriptors: Go package "example.com/acme/notes/v1" has inconsistent names notesv1 (acme/notes/v1/notes.proto) and other (acme/notes/v1/extra.proto)
```

The message is NOT deterministic: two runs of the same mode can give either of the two texts above (the old plugin reports whichever of two files protobuf-go meets first; it comes from map order in protodesc/protogen). A comparison with this baseline must accept both.
