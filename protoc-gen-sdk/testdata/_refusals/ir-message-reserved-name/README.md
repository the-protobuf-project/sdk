# ir-message-reserved-name

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1166`
- Triggered by: a message ErrorReason (reachable from the service, as a field of Note) takes a name the SDK itself declares. Only python and rust refuse it; lang=ir has no reserved names, Go keeps packages apart, and TypeScript does not reserve ErrorReason.

## Message expected (ERROR.txt)

Modes ir, go-off, go-gapic, typescript-off, typescript-gapic:

```
(no error)
```

Modes python-off, python-gapic, rust-off, rust-gapic:

```
--sdk_out: sdk: message acme.notes.v1.ErrorReason takes the name ErrorReason, already a name the SDK itself declares; rename it in sdk.yaml:
  naming:
    rename:
      acme.notes.v1.ErrorReason: <NewName>
```

The modes differ as shown: the check applies only where the backend flattens the namespace or reserves the name.
