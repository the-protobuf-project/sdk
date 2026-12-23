// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package python

// view.go builds what the templates see from the IR: the client, its
// service tree with Python names, each method's keyword arguments with type
// hints, the exported types, and the error reasons.

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

func (g *gen) view() (*view, error) {
	py, c := g.pyCfg, g.api.Client
	v := &view{
		Name: g.cfg.Name, Title: g.cfg.Title, Description: strings.TrimSpace(g.cfg.Description),
		Module: py.Module, Dist: py.Package, Repository: py.Repository,
		Client: py.Client, AsyncClient: "Async" + py.Client, ErrorBase: py.Client + "Error",
		Version: g.in.Version, PythonVersion: py.PythonVersion,
		Endpoint: c.Endpoint(), TLS: c.TLS, EnvPrefix: c.EnvPrefix,
		EnvEndpoint: c.EnvPrefix + "_ENDPOINT", EnvInsecure: c.EnvPrefix + "_INSECURE", EnvCAFile: c.EnvPrefix + "_CA_FILE",
		Auth: c.Auth, AuthHeader: c.AuthHeader, AuthEnv: c.AuthEnv,
		MaxRetries: c.MaxRetries, Timeout: "None", Codes: grpcCodes,
		Sentinel: g.cfg.Errors.SentinelsEnabled(),
	}
	v.PyTarget = "py" + strings.ReplaceAll(py.PythonVersion, ".", "")
	minor, _ := strconv.Atoi(strings.TrimPrefix(py.PythonVersion, "3."))
	for m := minor; m <= 13; m++ {
		v.PythonVersions = append(v.PythonVersions, fmt.Sprintf("3.%d", m))
	}
	if len(v.PythonVersions) == 0 {
		v.PythonVersions = []string{py.PythonVersion}
	}
	switch c.Auth {
	case config.AuthAPIKey:
		v.AuthParam = "api_key"
	case config.AuthBearer:
		v.AuthParam = "token"
	}
	if c.TimeoutSeconds > 0 {
		v.Timeout = strconv.FormatFloat(c.TimeoutSeconds, 'f', -1, 64)
		if !strings.Contains(v.Timeout, ".") {
			v.Timeout += ".0"
		}
	}
	for k, val := range c.Metadata {
		v.Metadata = append(v.Metadata, [2]string{k, val})
	}
	sort.Slice(v.Metadata, func(i, j int) bool { return v.Metadata[i][0] < v.Metadata[j][0] })

	// Packages: every proto package whose types are part of the API or
	// that declares a selected service, in file order.
	pkgs := g.viewPackages(v)

	// Types.
	g.viewTypes(v)

	// Services.
	if err := g.viewServices(v, pkgs); err != nil {
		return nil, err
	}

	// Errors.
	if err := g.viewErrors(v); err != nil {
		return nil, err
	}
	return v, nil
}
