# ir-descriptors-conflict

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:51`
- Triggered by: the reference image refs/dup declares acme.notes.v1.Note in a second file, so protodesc.NewFiles finds two declarations.

## Message expected (ERROR.txt)

Modes ir, python-off, python-gapic, typescript-gapic, rust-off:

```
--sdk_out: sdk: descriptors: proto: file "acme/notes/v1/dup.proto" has a name conflict over acme.notes.v1.Note
```

Modes go-off, go-gapic, typescript-off, rust-gapic:

```
--sdk_out: sdk: descriptors: proto: file "acme/notes/v1/notes.proto" has a name conflict over acme.notes.v1.Note
```

The message is NOT deterministic: two runs of the same mode can give either of the two texts above (the old plugin reports whichever of two files protobuf-go meets first; it comes from map order in protodesc/protogen). A comparison with this baseline must accept both.

`refs/dup` is built into an image and handed over as `references=`; the second declaration of `acme.notes.v1.Note` is in its `acme/notes/v1/dup.proto`.
