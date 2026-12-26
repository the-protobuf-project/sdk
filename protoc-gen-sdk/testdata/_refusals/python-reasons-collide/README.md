# python-reasons-collide

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-off`.
- Error site: `plugin/backend/python/view.go:367`.
- Trigger: `errors.rename` gives BUSY_A the name HTTPError and BUSY_B the name HttpError; the IR accepts both (different names), Python turns both into ErrorReason.HTTP_ERROR. Equal names are refused earlier by ir/build.go:1100 (not a backend site).

## Message expected

```text
--sdk_out: sdk: python: error reasons BUSY_A and BUSY_B both become ErrorReason.HTTP_ERROR; rename one:
    errors:
      rename:
        BUSY_B: <Name>
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
