# rust-gapic-proto2-group

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `rust-gapic`.
- Error site: `plugin/backend/rust/gapic.go:102`.
- Trigger: A proto2 file with a group field (`optional group Review = 7`): librarian generates `pub review: ,` and its cargo fmt fails. The message holds cargo output.
Needs the real GAPIC program of the prefix.

## Message expected

```text
--sdk_out: sdk: rust: librarian (<TMP>/shims/_refusals/rust-gapic-proto2-group/rust-gapic/librarian) on acme.notes.v1: exit status 1
librarian: format library "acme-notes-gapic-acme-notes-v1" (rust): <PREFIX>/toolchain/bin/cargo --frozen fmt -p acme-notes-gapic-acme-notes-v1: error: expected type, found `,`
  --> /private<TMPDIR>/protoc-gen-sdk-rust-XXXX/gapic/acme-notes-gapic-acme-notes-v1/src/model.rs:47:17
   |
44 | pub struct Note {
   |            ---- while parsing this struct
...
47 |     pub review: ,
   |                 ^ expected type

Error writing files: failed to resolve mod `model`: cannot parse /private<TMPDIR>/protoc-gen-sdk-rust-XXXX/gapic/acme-notes-gapic-acme-notes-v1/src/model.rs
: exit status 1
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
