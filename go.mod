// protoc-gen-sdk: Stainless-style SDKs (one client, resource services, typed
// errors, auto-paging) generated from protobuf/AIP APIs on top of Google's
// GAPIC generators.
module github.com/the-protobuf-project/sdk

go 1.27.0

toolchain go1.27.5

require (
	github.com/iancoleman/strcase v0.3.0
	github.com/the-protobuf-project/kiln/abi/go v0.4.4
	google.golang.org/genproto/googleapis/api v0.0.0-20261019180522-ce908d29299b
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
)
