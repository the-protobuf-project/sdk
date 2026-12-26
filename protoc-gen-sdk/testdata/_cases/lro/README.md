# lro

Pins methods that return `google.longrunning.Operation` with `operation_info` in `acme.jobs.v1.JobService`: CreateJob and UpdateJob (response `Job`), DeleteJob (response `google.protobuf.Empty`) and the custom method RunJob (response `RunJobResponse`, which is not the resource; its own metadata `RunJobMetadata`). GetJob and ListJobs return at once, for contrast. `google.protobuf.Empty` is named in `operation_info` only, so the file does not import it.

## Files

- `proto/acme/jobs/v1/jobs.proto`: the API.
- `sdk.yaml`: all four languages.

## Lint

kiln 0.4.2 `-I proto proto` reports nothing. No warning is intended.

## Old plugin (lang=ir)

Sets `lro: true` on the four methods and keeps their kind (`create`, `update`, `delete`, `custom`). The output type is `google.longrunning.Operation`; the IR carries neither the response type nor the metadata type from `operation_info`.
