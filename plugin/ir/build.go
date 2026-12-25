// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// build.go turns kiln's graph and sdk.yaml into an API. Everything that can
// be wrong with the inputs fails here, with a message that names the proto
// element and the sdk.yaml key that fixes it, so backends only render.

import (
	"github.com/the-protobuf-project/kiln/abi/go/irv1"
	"github.com/the-protobuf-project/kiln/abi/go/plugin"
	"github.com/the-protobuf-project/sdk/plugin/config"
)

// Options are what a backend adds to Build.
type Options struct {
	// Reserved are names the backend's root namespace already uses (Client,
	// Error …); a type or service that would take one fails generation.
	Reserved []string
	// Flatten says the backend puts every proto package's types in one
	// namespace (a TypeScript types barrel): type name collisions left after
	// sdk.yaml's naming rules then fail generation, and types must not take
	// a reserved name. A backend that keeps one namespace per proto package
	// (Go: one package each) leaves it false; the IR still carries the
	// resolved names.
	Flatten bool
	// CheckFiles, if set, is called with the paths of the files that declare
	// the selected services, once the services are selected and before
	// anything else is built. It is the driver's check of what only
	// descriptors can tell (protogen's rules); its error ends the build.
	CheckFiles func(paths []string) error
}

// Graph returns the Gen of the request being built: kiln's graph and facts for
// all its files. It is a function so a Gen that has to be made (a request
// with a reference image's files added) is made only when something reads it.
type Graph func() (*plugin.Gen, error)

// Build builds the API from the files to generate and the config. graph gives
// the Gen of the request: kiln's graph and facts, which every step reads.
func Build(graph Graph, toGenerate []string, cfg *config.SDK, opts Options) (*API, error) {
	b := &builder{
		graph: graph,
		cfg:   cfg, opts: opts,
		api: &API{
			Name: cfg.Name, Title: cfg.Title, Description: cfg.Description,
		},
		resources:     map[string]*Resource{},
		resourceByMsg: map[string]string{},
		protoNames:    map[string][2]string{},
	}
	steps := []func() error{
		func() error { return b.selectServices(toGenerate) },
		b.checkFiles,
		b.checkBindings,
		b.collectResources,
		b.collectTypes,
		b.nameTypes,
		b.buildServices,
		b.collectErrors,
		b.buildClient,
		b.checkNames,
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return nil, err
		}
	}
	b.api.Index()
	return b.api, nil
}

type builder struct {
	graph Graph // kiln's graph and facts for the request
	cfg   *config.SDK
	opts  Options
	api   *API

	order    []string // file paths in dependency order
	services []*irv1.Service
	// typeFiles are the files whose types are part of the API.
	typeFiles map[string]bool

	resources     map[string]*Resource
	k             *kiln             // kiln's graph and facts, read on first use
	resourceByMsg map[string]string // message full name -> resource type
	// protoNames are each resource's singular and plural as the API states
	// or implies them, before sdk.yaml's overrides: methods are named after
	// these (CreateOrganizationalUnit), whatever the SDK calls the resource.
	protoNames map[string][2]string
}

// checkFiles hands the files of the selected services to opts.CheckFiles.
func (b *builder) checkFiles() error {
	if b.opts.CheckFiles == nil {
		return nil
	}
	return b.opts.CheckFiles(b.serviceFiles())
}

// serviceFiles are the paths of the files that declare the selected
// services, in the order of the services, each once.
func (b *builder) serviceFiles() []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range b.services {
		if p := b.k.fileOf[s.Name]; !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return out
}
