# typescript-gapic-service-config-invalid

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `typescript-gapic`.
- Error site: `plugin/backend/typescript/gapic.go:201`.
- Trigger: Same file as the Go case; GAPIC TypeScript exits with status 1 and a Node stack trace on stderr (the message holds the Node version).
Needs the real GAPIC program of the prefix.

## Message expected

```text
--sdk_out: sdk: typescript: GAPIC (<TMP>/shims/_refusals/typescript-gapic-service-config-invalid/typescript-gapic/protoc-gen-typescript_gapic) on acme.notes.v1: exit status 1
<anonymous_script>:1
{ this is not json
  ^

SyntaxError: Expected property name or '}' in JSON at position 2 (line 1 column 3)
    at JSON.parse (<anonymous>)
    at Generator.readGrpcServiceConfig (file://<PREFIX>/gapic-ts/protoc-gen-typescript_gapic-5.3.0/build/typescript/src/generator.js:108:31)
    at async Generator.initializeFromStdin (file://<PREFIX>/gapic-ts/protoc-gen-typescript_gapic-5.3.0/build/typescript/src/generator.js:229:13)
    at async main (file://<PREFIX>/gapic-ts/protoc-gen-typescript_gapic-5.3.0/build/typescript/src/protoc-plugin.js:18:5)

Node.js v26.15.1
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
