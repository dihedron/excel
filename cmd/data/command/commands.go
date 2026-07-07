package command

import (
	"github.com/dihedron/excel/cmd/data/command/input"
	"github.com/dihedron/excel/cmd/data/command/output"
	"github.com/dihedron/excel/cmd/data/command/query"
	"github.com/dihedron/excel/internal/command/version"
)

// Commands is the set of root command groups.
type Commands struct {
	// Load is the command that loads an Excel file into the database.
	Import input.Import `command:"import" alias:"i" description:"Import data from an Excel file into the database."`
	// Query is the command that queries the database.
	Query query.Query `command:"query" alias:"q" description:"Query the database."`
	// Load is the command that loads an Excel file into the database.
	Export output.Export `command:"export" alias:"e" description:"Export data from the database into an eXcel file."`
	// Version prints overlay version information and exits.
	Version version.Version `command:"version" alias:"v" description:"Show the command version and exit."`
}
