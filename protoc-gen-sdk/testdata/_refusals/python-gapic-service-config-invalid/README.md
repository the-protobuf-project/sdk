# python-gapic-service-config-invalid

Refusal of the old plugin (commit 99c3ceb), recorded as it is, not fixed.

- Mode that shows the error: `python-gapic`.
- Error site: `plugin/backend/python/gapic.go:78`.
- Trigger: Same file; GAPIC Python exits with status 1 and a traceback. The invalid service config fails at json.load in gapic/utils/options.py (JSONDecodeError: Expecting property name enclosed in double quotes), before any pandoc is needed. The traceback holds the Python version (3.15.3, the GAPIC venv's).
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
    return callback(*args, **kwargs)
  File "<PREFIX>/venv-gapic-py/lib/python3.15/site-packages/gapic/cli/generate.py", line 50, in generate
    opts = Options.build(req.parameter)
  File "<PREFIX>/venv-gapic-py/lib/python3.15/site-packages/gapic/utils/options.py", line 153, in build
    retry_cfg = json.load(f)
  File "/opt/homebrew/Cellar/python@3.15/3.15.3/Frameworks/Python.framework/Versions/3.15/lib/python3.15/json/__init__.py", line 306, in load
    return loads(fp.read(),
        cls=cls, object_hook=object_hook,
        parse_float=parse_float, parse_int=parse_int,
        parse_constant=parse_constant, object_pairs_hook=object_pairs_hook,
        array_hook=array_hook, **kw)
  File "/opt/homebrew/Cellar/python@3.15/3.15.3/Frameworks/Python.framework/Versions/3.15/lib/python3.15/json/__init__.py", line 371, in loads
    return _default_decoder.decode(s)
           ~~~~~~~~~~~~~~~~~~~~~~~^^^
  File "/opt/homebrew/Cellar/python@3.15/3.15.3/Frameworks/Python.framework/Versions/3.15/lib/python3.15/json/decoder.py", line 358, in decode
    obj, end = self.raw_decode(s, idx=_w(s, 0).end())
               ~~~~~~~~~~~~~~~^^^^^^^^^^^^^^^^^^^^^^^
  File "/opt/homebrew/Cellar/python@3.15/3.15.3/Frameworks/Python.framework/Versions/3.15/lib/python3.15/json/decoder.py", line 374, in raw_decode
    obj, end = self.scan_once(s, idx)
               ~~~~~~~~~~~~~~^^^^^^^^
json.decoder.JSONDecodeError: Expecting property name enclosed in double quotes: line 1 column 3 (char 2)
```

(Paths are normalised: <TMP>, <PREFIX>.) Base: `methods-standard` with the change above.
