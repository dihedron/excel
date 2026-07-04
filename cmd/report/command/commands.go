package command

import (
	"github.com/dihedron/excel/cmd/report/command/reports"
	"github.com/dihedron/excel/internal/command/version"
)

// Commands is the set of root command groups.
type Commands struct {
	// Reports is the command that generates reports.
	Reports reports.Reports `command:"reports" alias:"r" description:"Generate reports."`
	// Version prints overlay version information and exits.
	Version version.Version `command:"version" alias:"v" description:"Show the command version and exit."`
}
