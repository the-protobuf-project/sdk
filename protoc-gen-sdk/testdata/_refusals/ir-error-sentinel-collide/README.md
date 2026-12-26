# ir-error-sentinel-collide

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1100`
- Triggered by: domains a.acme.example and b.acme.example both have the reason FROZEN, and both become sentinel Frozen; no errors.rename.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: error reasons FROZEN (a.acme.example) and FROZEN (b.acme.example) both become sentinel Frozen; rename one, by domain/reason:
  errors:
    rename:
      b.acme.example/FROZEN: <Name>
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.

The message prints the reason (`FROZEN`) without its enum, and suggests renaming only the second.
