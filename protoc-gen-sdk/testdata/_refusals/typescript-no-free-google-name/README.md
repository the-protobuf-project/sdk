# typescript-no-free-google-name

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-off`.
- Error site: `plugin/backend/typescript/types.go:151`.
- Trigger: The API declares messages Timestamp, GoogleTimestamp and GoogleProtobufTimestamp and uses them as fields of Note, so google.protobuf.Timestamp finds no free name.

## Message expected

```text
--sdk_out: sdk: typescript: no free name for google.protobuf.Timestamp (Timestamp and GoogleTimestamp are taken)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
