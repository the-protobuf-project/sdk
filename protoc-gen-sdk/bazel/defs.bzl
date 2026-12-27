"""Bazel rules for protoc-gen-sdk.

sdk_compile runs protoc-gen-sdk under kiln on proto files, as a build action,
and declares the files it writes. Load it with:

    load("@tpp_sdk//protoc-gen-sdk/bazel:defs.bzl", "sdk_compile")
"""

def sdk_compile(
        name,
        srcs,
        config,
        outs,
        params = {},
        root = None,
        out_dir = "",
        plugin = "@tpp_sdk//protoc-gen-sdk",
        kiln = "@tpp_sdk//protoc-gen-sdk/bazel:kiln",
        **kwargs):
    """Runs kiln --emit=sdk=DIR on srcs, with protoc-gen-sdk as the plugin.

    kiln has the google/api protos built in, so srcs need no proto_library.

    Args:
      name: the name of the target.
      srcs: the .proto files to generate for (and their imports, if they are
        not built into kiln).
      config: the sdk.yaml file, passed as the plugin's config parameter.
      outs: every file the plugin writes that the target declares, relative to
        out_dir; the action fails when one is missing.
      params: the plugin's other parameters, such as {"lang": "go", "gapic": "off"}.
      root: the import root, the directory the proto paths are relative to
        (default: the package of this target).
      out_dir: a directory below this package to write into (default: the package).
      plugin: the protoc-gen-sdk program.
      kiln: the kiln program (default: the kiln of the registered toolchain,
        see toolchain.bzl; pass a label to use another one for this target).
      **kwargs: for the genrule (visibility, tags, testonly).
    """
    root = root or native.package_name() or "."
    out_dir = out_dir.rstrip("/")
    flags = " ".join(["-C sdk.{}={}".format(k, v) for k, v in sorted(params.items())])
    native.genrule(
        name = name,
        srcs = srcs + [config],
        outs = [out_dir + "/" + o if out_dir else o for o in outs],
        tools = [plugin, kiln],
        # The plugin is found on PATH by its name, protoc-gen-sdk, as kiln does.
        # The caches are off: an action may not write outside its outputs.
        cmd = " && ".join([
            "export PATH=$$PWD/$$(dirname $(execpath {plugin})):$$PATH".format(plugin = plugin),
            "export KILN_PLUGIN_CACHE=off KILN_LINT_CACHE=off HOME=$$PWD",
            "$$PWD/$(execpath {kiln}) -I {root} --emit=sdk=$(RULEDIR)/{out} -C sdk.config=$(execpath {config}) {flags} {srcs}".format(
                kiln = kiln,
                root = root,
                out = out_dir or ".",
                config = config,
                flags = flags,
                srcs = " ".join(["$(execpath {})".format(s) for s in srcs]),
            ),
        ]),
        message = "Running protoc-gen-sdk under kiln",
        **kwargs
    )
