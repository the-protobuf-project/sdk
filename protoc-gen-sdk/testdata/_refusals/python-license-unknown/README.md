# python-license-unknown

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-off`.
- Error site: `plugin/backend/python/render.go:619`.
- Trigger: license.spdx is Zlib, which has no built-in text, and license.file is not set.

## Message expected

```text
--sdk_out: sdk: license: no built-in text for Zlib; set license.file
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
