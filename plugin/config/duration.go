// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package config

import "time"

func parseDuration(s string) (time.Duration, error) { return time.ParseDuration(s) }

// TimeoutDuration is client.timeout parsed; zero when unset.
func (c Client) TimeoutDuration() time.Duration {
	d, _ := parseDuration(c.Timeout)
	return d
}
