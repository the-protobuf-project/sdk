// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package typescript

import (
	"fmt"
	"regexp"
	"strings"
)

// gapicHeader is Google's license header on GAPIC's files.
var gapicHeader = regexp.MustCompile(`(?s)\A// Copyright \d+ Google LLC\n(//.*?\n)*?// limitations under the License\.\n`)

// rewrites are the path changes the move into src/internal/gapic/<name>/
// needs.
var rewrites = []struct{ from, to string }{
	{`from '../../protos/protos';`, `from '../protos';`},
	{`require('../../protos/protos.json');`, `require('../protos.json');`},
	{`require('../../../package.json')`, `require('../../../../package.json')`},
}

func (g *gen) rewriteClient(name, src string) (string, error) {
	h := g.licenseHeader("//")
	if loc := gapicHeader.FindStringIndex(src); loc != nil {
		src = h + src[loc[1]:]
	} else {
		return "", fmt.Errorf("sdk: typescript: GAPIC's %s has no Google license header to replace; has GAPIC's output changed?", name)
	}
	for _, r := range rewrites {
		if !strings.Contains(src, r.from) {
			return "", fmt.Errorf("sdk: typescript: GAPIC's %s no longer contains %q; protoc-gen-sdk needs updating for this GAPIC version", name, r.from)
		}
		src = strings.ReplaceAll(src, r.from, r.to)
	}
	return src, nil
}
