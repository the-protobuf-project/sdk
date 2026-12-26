# Error sites of protokit that no input reaches

Sites of protokit v1.4.3 (`github.com/the-protobuf-project/protokit@v1.4.3`) that `service.Build(plugin, service.Options{})` has, at the old plugin's commit 99c3ceb, and that no proto protoc accepts reaches. Every other error site of `service/` and `service/httprule/` has a case `protokit-*` here.

Cases: the 34 `protokit-*` directories plus `ir-protokit-build` (path variable naming a missing field, `binding_build.go:137` with `resolve.go:33`) and `ir-protokit-descriptors`.

## Errors

- `service/resolve.go:17` (`no message to resolve against`): `resolveFieldPath` gets `method.Input` or the response message, both made by `b.message`, which never returns nil.
- `service/resolve.go:20` (`empty field path`): the callers pass a capture's field (the template parser needs at least one identifier) or a body or response_body that is not empty.
- `service/body.go:55` (`response_body ...: the response message is not resolvable`): `responseMessage` is set to the method's output, never nil, before `bindResponseBody` runs.
- `service/httprule/route.go:58` (`Compile`): it always returns a nil error, so the `return nil, err` after it (`binding_build.go:99`) never runs.
- `service/resource.go:76-120` (the `ParsePattern` errors): the only caller, `resource_build.go:33`, turns them into a Diagnostic (below), not an error of Build.
- `service/httprule/decode.go` (`ErrNoMatch`, the segment errors): request-time errors of the runtime, not of Build.
- `service/httprule/parser.go:34` / `parse.go:23`: only the wrapper for the messages that have a case; `parse.go:23` adds the template and the caret line.

## Warnings (protokit Diagnostic)

`service.Build` collects non-fatal findings in `IR.Diags` and, with `Options{}` (Strict empty), never turns one into an error. The old plugin reads `ir.Services` only (`plugin/ir/build.go:1226-1230`); it never reads `ir.Diags`. So both kinds are dropped without a word:

- Shadowed route (`service/conflicts.go:34`, rule "route"): a route that a more specific one always wins, for example `GET /v1/{name=notes/*}` beside `GET /v1/notes/top`.
- Resource pattern that does not parse (`service/resource_build.go:33`, rule "aip"): for example `pattern: "/bad/{note}"` (leading slash).

Tried (not recorded as cases, because the run succeeds): a proto with both gave no ERROR.txt and no STDERR.txt in mode ir, and the ir.json has no trace of either. Nothing of them reaches the output of any backend.
