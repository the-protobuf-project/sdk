// Copyright 2026 The Protobuf Project authors.
// SPDX-License-Identifier: Apache-2.0

package pipeline

import (
	"fmt"
	"sort"
	"strings"

	"github.com/the-protobuf-project/sdk/plugin/config"
)

// ComposePath is where the sandbox compose file is copied in a repository.
const ComposePath = "sandbox/compose.yaml"

// Sandbox is the CI job running the examples against the sandbox server,
// as YAML under jobs: (indented two spaces). setup is the language's steps
// before the examples run (checkout is included), as YAML list items
// indented six spaces; run is the shell script that runs the examples. It
// is "" when sdk.yaml has no sandbox.
func Sandbox(sb *config.Sandbox, setup, run string) string {
	if sb == nil {
		return ""
	}
	var env []string
	keys := make([]string, 0, len(sb.Env))
	for k := range sb.Env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		env = append(env, fmt.Sprintf("      %s: %q", k, sb.Env[k]))
	}
	var b strings.Builder
	b.WriteString(`  sandbox:
    name: Examples against the API server (sandbox)
    runs-on: ubuntu-latest
    # The server is the release sandbox/compose.yaml pins; Dependabot opens
    # a pull request for each new one, and this job tests it.
    env:
`)
	b.WriteString(strings.Join(env, "\n") + "\n")
	b.WriteString(`    steps:
      - uses: actions/checkout@v7
`)
	b.WriteString(strings.TrimRight(setup, "\n") + "\n")
	b.WriteString("      - name: Start the sandbox\n        run: docker compose -f " + ComposePath + " up -d\n")
	if sb.Ready != "" {
		fmt.Fprintf(&b, `      - name: Wait until it is ready
        run: |
          for _ in $(seq 90); do
            curl -fsS %q >/dev/null && exit 0
            sleep 2
          done
          echo "::error::the sandbox never answered %s"
          exit 1
`, sb.Ready, sb.Ready)
	}
	b.WriteString("      - name: Run the examples\n        run: |\n")
	for _, l := range strings.Split(strings.TrimRight(run, "\n"), "\n") {
		b.WriteString("          " + l + "\n")
	}
	b.WriteString(`      - name: Sandbox logs
        if: failure()
        run: docker compose -f ` + ComposePath + ` logs --no-color
      - name: Tested against
        if: always()
        run: |
          {
            echo "### Sandbox"
            docker compose -f ` + ComposePath + ` config --images | sed 's/^/- /'
          } >> "$GITHUB_STEP_SUMMARY"
`)
	return b.String()
}

// Dependabot is the sandbox's entry under updates: in dependabot.yaml
// (indented two spaces), so a new server release opens a pull request; ""
// without a sandbox.
func Dependabot(sb *config.Sandbox) string {
	if sb == nil {
		return ""
	}
	return `  # The API server the sandbox runs: each release is a pull request, which
  # CI's sandbox job tests the examples against.
  - package-ecosystem: docker-compose
    directory: /sandbox
    schedule:
      interval: daily
    groups:
      sandbox:
        patterns: ["*"]
`
}
