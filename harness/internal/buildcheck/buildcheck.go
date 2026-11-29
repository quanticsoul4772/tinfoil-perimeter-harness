// Package buildcheck imports the Perimeter packages the harness calls in-process.
// Building it confirms that the go.work workspace resolves them at f3cbf08
// (specs/002-perimeter-failclosed-harness/research.md R-01, R-09).
package buildcheck

import (
	_ "github.com/tinfoilsh/confidential-agent-monitor/cmd/perimeter/config"
	_ "github.com/tinfoilsh/confidential-agent-monitor/cmd/perimeter/connections"
	_ "github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
	_ "github.com/tinfoilsh/confidential-agent-monitor/connector/web"
	_ "github.com/tinfoilsh/confidential-agent-monitor/core/facts"
)
