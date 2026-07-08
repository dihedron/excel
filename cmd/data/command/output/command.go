package output

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/dihedron/excel/internal/command/base"
	"github.com/dihedron/excel/pkg/encoder"
	"github.com/fatih/color"
	"github.com/jmoiron/sqlx"
	"github.com/mattn/go-isatty"
	_ "github.com/mattn/go-sqlite3"
)

type Export struct {
	base.Command
	File       string `short:"f" long:"file" description:"The Excel file to write." required:"false"`
	Sheet      string `short:"s" long:"sheet" description:"The sheet to write." required:"false"`
	Headers    bool   `short:"h" long:"headers" description:"Whether to add the header." optional:"true"`
	Positional struct {
		Statement string `positional-arg-name:"statement" description:"The SQL statement to execute." required:"yes"`
	} `positional-args:"yes" required:"yes"`
}

func (cmd *Export) Execute(args []string) error {
	slog.Debug("exporting data")
	if cmd.Format == "excel" && (!strings.HasSuffix(strings.ToLower(cmd.File), ".xlsx") || cmd.Sheet == "") {
		slog.Error("invalid output file and sheet name")
		return fmt.Errorf("when exporting in excel format, a file and a sheet name must be specified")
	}
	// connect using sqlx (wraps standard database/sql)
	db, err := sqlx.Connect("sqlite3", cmd.DB)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		return err
	}
	defer db.Close()

	if strings.HasPrefix(strings.TrimSpace(strings.ToLower(cmd.Positional.Statement)), "select") {

		slog.Debug("read-only query", "statement", cmd.Positional.Statement)

		rows, err := db.Query(cmd.Positional.Statement)
		if err != nil {
			slog.Error("failed to query database", "query", cmd.Positional.Statement, "error", err)
			return err
		}
		defer rows.Close()

		// 1. get the column names from the query result
		columns, err := rows.Columns()
		if err != nil {
			slog.Error("failed to retrieve table metadata", "error", err)
			return err
		}

		var entities []map[string]any

		for rows.Next() {
			// 2. create a slice of any's to represent each column
			values := make([]any, len(columns))

			// 3. create a second slice to contain pointers to each item in the values slice
			pointers := make([]any, len(columns))
			for i := range values {
				pointers[i] = &values[i]
			}

			// 4. scan the result into the column pointers using variadic expansion
			if err := rows.Scan(pointers...); err != nil {
				slog.Error("error scanning values into pointers", "error", err)
				return err
			}

			// 5. build the map for this specific row
			entity := make(map[string]any)
			for i, column := range columns {
				// dereference the pointer to get the actual value
				val := pointers[i].(*any)

				// handle NULL values from the database
				if *val == nil {
					entity[column] = nil
					continue
				}

				// type assertion: many drivers return strings/varchars as []byte;;
				// we convert them to standard Go strings for easier use
				if b, ok := (*val).([]byte); ok {
					entity[column] = string(b)
					// if strings.Contains(column, "decorr") {
					// 	fmt.Printf("[1] %s: %s\n", column, entity[column])
					// }
				} else {
					entity[column] = *val
					// if strings.Contains(column, "decorr") {
					// 	fmt.Printf("[2] %s: %s\n", column, *val)
					// }
				}
			}

			slog.Debug("entity ready", "entity", entity)

			entities = append(entities, entity)
		}

		// check for errors encountered during iteration
		if err := rows.Err(); err != nil {
			slog.Error("there were errors retrieving results", "error", err)
			return err
		}

		// entities ready
		var options []encoder.Option
		if cmd.Format == "yaml" {
			options = append(options, encoder.WithIndentation())
		}
		if cmd.Format == "excel" {
			options = append(options, encoder.WithFile(cmd.File), encoder.WithSheet(cmd.Sheet))
			if cmd.Headers {
				options = append(options, encoder.WithHeaders())
			}
		}
		e, err := encoder.New(cmd.Format, options...)
		if err != nil {
			slog.Error("failed to create encoder", "format", cmd.Format, "error", err)
			return err
		}
		defer e.Close()

		//fmt.Fprintf(os.Stdout, "[")
		for _, entity := range entities {
			// if i != 0 {
			// 	fmt.Fprintf(os.Stdout, ",")
			// }
			slog.Debug("encoding entity to output", "entity", entity, "format", cmd.Format)
			if err := e.Encode(os.Stdout, entity); err != nil {
				slog.Error("failed to encode entity", "error", err)
				return err
			}
		}

		if isatty.IsTerminal(os.Stderr.Fd()) {
			green := color.New(color.FgGreen).SprintfFunc()
			blue := color.New(color.FgBlue).SprintfFunc()
			fmt.Fprintf(os.Stderr, "COMMAND: %s\n", blue(strings.ReplaceAll(cmd.Positional.Statement, `%`, `%%`)))
			fmt.Fprintf(os.Stderr, " RESULT: %s rows exported\n", green(fmt.Sprintf("%d", len(entities))))
		} else {
			fmt.Fprintf(os.Stderr, "COMMAND: %s\n", strings.ReplaceAll(cmd.Positional.Statement, `%`, `%%`))
			fmt.Fprintf(os.Stderr, " RESULT: %d rows exported\n", len(entities))
		}
	} else {
		slog.Error("invalid export operation", "query", cmd.Positional.Statement)
		return fmt.Errorf("invalid statement: %s", cmd.Positional.Statement)
	}
	return nil
}
