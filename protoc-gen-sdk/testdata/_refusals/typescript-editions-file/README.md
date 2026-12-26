# typescript-editions-file

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/protos.go:123`.
- Trigger: The proto file is editions 2023 (copy of testdata/edition-2023). protoc also prints its "is an editions file" notice, which is part of ERROR.txt because protoc exits non-zero.

## Message expected

```text
acme/notes/v1/notes.proto: is an editions file, but code generator protoc-gen-sdk hasn't been updated to support editions yet.  Please ask the owner of this code generator to add support or switch back to proto2/proto3.

See https://protobuf.dev/editions/overview/ for more information.--sdk_out: sdk: typescript: acme.notes.v1.CreateNoteRequest is declared in acme/notes/v1/notes.proto, an editions file; the TypeScript backend supports proto2 and proto3 files only
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
