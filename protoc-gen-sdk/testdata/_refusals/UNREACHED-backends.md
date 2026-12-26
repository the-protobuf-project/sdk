# Error sites no input reaches (backend directories)

Sites of `Errorf("sdk: ...")` in plugin/backend (golang, python, typescript, rust, pipeline, backend.go) at 99c3ceb that no case reaches, with the reason. Paths are relative to plugin/backend. The ones marked "tried" were tried with a case that was then removed.

## Internal errors (the generator's own templates or output)

- golang/render.go:65, 71, 97, 110, 194: Go template fails to parse or run, writes no package clause, or renders invalid Go. Templates are embedded; no input found that breaks them.
- golang/aliases.go:33, 103: the generated service package does not parse or format.
- golang/names.go:105: generated resource_names.go does not format.
- golang/types.go:162: a file to generate is missing from the plugin's own request.
- python/render.go:124, 137: Python template fails.
- typescript/render.go:36, 106: TypeScript template fails.
- rust/render.go:100, 120: Rust template fails.
- rust/format.go:52, 58: rustfmt rejects generated Rust (or a snippet in Markdown). No input found that makes the generated Rust invalid.

## Needs a descriptor that protoc would not produce, or an inconsistent request

- golang/facade.go:440: "no message INPUT". Tried: a method whose request is google.protobuf.Empty (a message outside the API); the Go backend accepts it (g.message finds it). Python and Rust refuse the same proto at python/view.go:377 and rust/view.go:470 (cases python-request-not-api-message, rust-request-not-api-message).
- golang/types.go:132: protogen.New fails. Tried: a non-API import with go_package "not a valid;;path"; the error is raised earlier by ir/build.go:51 or :1219 ("sdk: descriptors: ...", not a backend site). Another one (two API files with the same base name in one package) fails in generator/generator.go:147 ("internal error ... generated twice"). Both belong to the ir-/gen- workers.
- golang/types.go:170: protoc-gen-go answers with an error. No input found.
- python/view.go (fieldHint, line 504 is not an "sdk:" error; its wrapper at 399): "type X is in no file of the request" cannot happen, protoc sends every file.
- typescript/types.go:82: protodesc.NewFiles fails (AllowUnresolvable is true, protoc sends consistent files).
- typescript/types.go:130, typescript/protos.go:220: an API message or service is not in the descriptors. Cannot happen.
- typescript/view.go:229: no GAPIC client for a service. Cannot happen after a successful GAPIC run (gapic.go:232-256 stops first) or with gapic=off (clients are computed).
- rust/view.go:458: two reasons with the same variant name. The IR refuses equal names first (ir/build.go:1100), and Rust uses the IR name unchanged, so the check cannot fire (Python's const is a transform of the name, and is reached: python-reasons-collide).

## GAPIC output wrong or changed (the program is the real one from the prefix, which behaves)

- golang/gapic.go:116, 120, 135, 155, 204, 232: GAPIC exits non-zero without an error answer, answers with garbage, writes an insertion point, writes outside the package directory, writes Go that does not parse, or no client. The real GAPIC never does these for a valid request (123 is reached: go-gapic-service-config-invalid).
- python/gapic.go:82, 85, 95, 180, 185, 195: the same for Python (78 is reached). When these cases were written, python-gapic could not run on this machine at all: the pandoc bundled in pypandoc_binary is x86_64 ("Bad CPU type in executable") and every python-gapic run ended at python/gapic.go:78. That is no longer true: the prefix now has an arm64 pandoc 3.9 (PYPANDOC_PANDOC points at it) and python-gapic runs; the baseline holds python-gapic trees. Sites 180, 185 and 195 (GAPIC output without a class, a method or a type) were NOT tried after the fix, so they are still unreached for lack of a case, not for lack of a tool; they would fire only if the GAPIC output lacked those.
- typescript/gapic.go:205, 208, 214, 241, 256, 310, 314, 335, 338, 343: GAPIC TypeScript answers with garbage or an error, writes an insertion point, writes no client or config file, or its output no longer has the license header, a replaced text, the client class, settings, the stub list. Reached: 201 and 358. Not reached by any input tried; most are for another GAPIC version.
- rust/gapic.go:134, 379, 383, 399: reading librarian's output fails (file system), or the output has no client, method or type the facade needs. 102 is reached (rust-gapic-proto2-group). No valid proto found that makes librarian omit a client or method.

## Missing tool or file system

- rust/gapic.go:134 (above) and all os.ReadFile errors (license.file, custom files tree) other than the ones the cases show: a missing file or directory is covered (custom-files-missing, service-config-missing); permission errors are not tried.
- The "GAPIC plugin not found" sites are reached with a params file (`*-gapic-plugin-missing`); the "not installed" half of the message depends on PATH inside the script (bin of the prefix, toolchain/bin, /usr/bin, /bin).

## Not an "sdk:" site of the backends, but seen on the way

- plugin/config/config.go:474 (sandbox compose file missing) refuses before the backend; pipeline/pipeline.go:211 is reached only by a directory (backend-sandbox-compose-directory).
- plugin/config/rust.go:62 refuses languages.rust.gapic.service_config, so no Rust service-config case exists.
- backend/backend.go has no "sdk:" error site.
