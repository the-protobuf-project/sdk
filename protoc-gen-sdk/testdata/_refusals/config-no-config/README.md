# config-no-config

Refusal of the old plugin (commit 99c3ceb).

- Source: `plugin/config/config.go:460`
- Triggered by: the plugin parameter has no config=.

## Message expected (ERROR.txt)

```
--sdk_out: sdk: no config: pass config=<path to sdk.yaml>
```

This case has a `params` file, so it runs once, in the mode `params`. At the time of writing `scripts/diff-baseline.sh` did not support `params`; the message above was taken by running protoc by hand with the same parameter (`{CONFIG}` replaced by the staged sdk.yaml, no references), so the path part of it is the only thing that can differ.

Parameter (file `params`): `lang=ir`
