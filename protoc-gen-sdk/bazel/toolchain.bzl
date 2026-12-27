"""The kiln toolchain: the release binary of kiln that runs on the execution platform.

MODULE.bazel registers one toolchain per release platform (see BUILD.bazel), so a
module that depends on tpp_sdk gets kiln without registering anything. To use
another kiln, register a toolchain of the same type in your own MODULE.bazel:

    load("@tpp_sdk//protoc-gen-sdk/bazel:toolchain.bzl", "kiln_toolchain")

    kiln_toolchain(name = "my_kiln_impl", kiln = "//tools:kiln")

    toolchain(
        name = "my_kiln",
        toolchain = ":my_kiln_impl",
        toolchain_type = "@tpp_sdk//protoc-gen-sdk/bazel:kiln_toolchain_type",
    )

    # MODULE.bazel
    register_toolchains("//:my_kiln")

A toolchain of the root module comes before the ones of tpp_sdk. sdk_compile
(defs.bzl) also takes a kiln= parameter, which skips the toolchain.
"""

KILN_TOOLCHAIN_TYPE = "@tpp_sdk//protoc-gen-sdk/bazel:kiln_toolchain_type"

def _kiln_toolchain_impl(ctx):
    return [platform_common.ToolchainInfo(
        kiln = ctx.file.kiln,
        error = ctx.attr.error,
    )]

kiln_toolchain = rule(
    implementation = _kiln_toolchain_impl,
    attrs = {
        "error": attr.string(
            doc = "When set, the toolchain has no kiln: the targets that need it fail with this message.",
        ),
        "kiln": attr.label(
            allow_single_file = True,
            cfg = "exec",
            doc = "The kiln executable, for the execution platform of the toolchain.",
        ),
    },
    doc = "A kiln executable, as a toolchain of type KILN_TOOLCHAIN_TYPE.",
    provides = [platform_common.ToolchainInfo],
)

def _current_kiln_impl(ctx):
    toolchain = ctx.toolchains[KILN_TOOLCHAIN_TYPE]
    if toolchain.error:
        fail("{}: {}".format(ctx.label, toolchain.error))
    if not toolchain.kiln:
        fail("{}: the kiln toolchain {} has no kiln".format(ctx.label, toolchain))

    # An executable of a rule has to be made by the rule, so the resolved kiln
    # is linked under this target's name.
    kiln = ctx.actions.declare_file(ctx.label.name)
    ctx.actions.symlink(output = kiln, target_file = toolchain.kiln, is_executable = True)
    return [DefaultInfo(
        executable = kiln,
        files = depset([kiln]),
        runfiles = ctx.runfiles(files = [toolchain.kiln]),
    )]

current_kiln_toolchain = rule(
    implementation = _current_kiln_impl,
    toolchains = [KILN_TOOLCHAIN_TYPE],
    executable = True,
    doc = "The kiln of the resolved toolchain, as an executable target.",
)
