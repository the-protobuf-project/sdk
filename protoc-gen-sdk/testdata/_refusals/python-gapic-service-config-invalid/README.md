# python-gapic-service-config-invalid

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-gapic`.
- Error site: `plugin/backend/python/gapic.go:78`.
- Trigger: Same file; GAPIC Python exits with status 1 and a traceback. Note: on this machine every python-gapic run fails at 78 whatever the case, because the GAPIC venv ships an x86 pandoc ("Bad CPU type in executable"); this case fails at json.load before that, so its message is the invalid config. The traceback holds the Python version.
Needs the real GAPIC program of the prefix.

## Message expected

```text
--sdk_out: sdk: python: GAPIC (<TMP>/shims/_refusals/python-gapic-service-config-invalid/python-gapic/protoc-gen-python_gapic) on acme.notes.v1: exit status 1
Traceback (most recent call last):
  File "<PREFIX>/venv-gapic-py/bin/protoc-gen-python_gapic", line 6, in <module>
    sys.exit(generate())
             ~~~~~~~~^^
  File "<PREFIX>/venv-gapic-py/lib/python3.15/site-packages/click/core.py", line 1653, in __call__
    return self.main(*args, **kwargs)
           ~~~~~~~~~^^^^^^^^^^^^^^^^^
  File "<PREFIX>/venv-gapic-py/lib/python3.15/site-packages/click/core.py", line 1560, in main
    rv = self.invoke(ctx)
  File "<PREFIX>/venv-gapic-py/lib/python3.15/site-packages/click/core.py", line 1414, in invoke
    return ctx.invoke(self.callback, **ctx.params)
           ~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  File "<PREFIX>/venv-gapic-py/lib/python3.15/site-packages/click/core.py", line 911, in invoke
... (21 more lines)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
