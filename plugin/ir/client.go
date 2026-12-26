// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package ir

// client.go builds the client's endpoint and connection settings.

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

func (b *builder) buildClient() error {
	c := b.cfg.Client
	endpoint := c.Endpoint
	if endpoint == "" {
		for _, s := range b.api.Services {
			if s.DefaultHost != "" {
				endpoint = s.DefaultHost
				break
			}
		}
	}
	if endpoint == "" {
		return errors.New("sdk: no endpoint: set client.endpoint in sdk.yaml (no selected service has google.api.default_host)")
	}
	host, port, target := endpoint, 443, ""
	if strings.HasPrefix(endpoint, "unix:") {
		// A Unix socket, as gRPC names it: unix:path or unix:///abs/path.
		if strings.TrimPrefix(strings.TrimPrefix(endpoint, "unix:"), "//") == "" {
			return fmt.Errorf("sdk: client.endpoint: no socket path in %q (unix:///abs/path.sock or unix:rel/path.sock)", endpoint)
		}
		host, port, target = "localhost", 0, endpoint
	} else if h, p, err := net.SplitHostPort(endpoint); err == nil {
		n, err := strconv.Atoi(p)
		if err != nil {
			return fmt.Errorf("sdk: client.endpoint: bad port in %q", endpoint)
		}
		host, port = h, n
	}
	b.api.Client = Client{
		Host: host, Port: port, Target: target, TLS: c.TLSEnabled(), EnvPrefix: c.EnvPrefix,
		Auth: c.Auth.Type, Metadata: c.Metadata, TimeoutSeconds: c.TimeoutDuration().Seconds(),
		MaxRetries: c.Retries(),
	}
	if c.Auth.Type != config.AuthNone {
		b.api.Client.AuthHeader, b.api.Client.AuthEnv = c.Auth.Header, c.Auth.Env
	}
	return nil
}
