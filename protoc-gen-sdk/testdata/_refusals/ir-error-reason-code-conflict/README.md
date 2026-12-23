# ir-error-reason-code-conflict

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/ir/build.go:1059`
- Triggered by: enums NoteA and NoteB of one domain both have the reason FROZEN, with codes ABORTED and INTERNAL.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: reason FROZEN of domain notes.acme.example has code ABORTED in acme.notes.v1 and INTERNAL in acme.notes.v1
```

Every mode (ir, go, python, typescript, rust, off and gapic) gives this one error.

The message names the same package twice (`in acme.notes.v1 and ... in acme.notes.v1`): the conflict is between two enums of one package, which the message does not tell apart. Recorded as is.
