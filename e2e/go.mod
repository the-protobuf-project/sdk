// e2e is a Bazel module of its own (MODULE.bazel) that depends on tpp_sdk as a
// user's module would; bazel test builds it. Its test imports rules_go's
// runfiles library, which exists only under Bazel, so this file keeps the
// directory out of the root Go module.
module github.com/the-protobuf-project/sdk/e2e

go 1.27.0
