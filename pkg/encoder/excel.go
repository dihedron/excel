package encoder

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"sort"

	"github.com/xuri/excelize/v2"
)

type ExcelEncoder struct {
	path    string
	excel   *excelize.File
	sheet   string
	headers bool
	current int
}

func WithFile(file string, options ...excelize.Options) Option {
	return func(e Encoder) error {
		if ex, ok := e.(*ExcelEncoder); ok {
			ex.path = file
			ex.excel = excelize.NewFile(options...)
		}
		// silently ignore invalid type error
		return nil
	}
}

func WithSheet(sheet string) Option {
	return func(e Encoder) error {
		if ex, ok := e.(*ExcelEncoder); ok {
			ex.sheet = sheet
			ex.excel.NewSheet(sheet)
		}
		// silently ignore invalid type error
		return nil
	}
}

func WithHeaders() Option {
	return func(e Encoder) error {
		if ex, ok := e.(*ExcelEncoder); ok {
			ex.headers = true
		}
		// silently ignore invalid type error
		return nil
	}
}

func (e *ExcelEncoder) Encode(w io.Writer, data any) error {

	var (
		entity map[string]any
		ok     bool
	)
	if entity, ok = data.(map[string]any); !ok {
		return fmt.Errorf("invalid data type, expected map[string]any got %t", data)
	}

	//slog.Debug("entity ready to be encoded", "entity", entity)

	// extract and sort map keys to establish consistent columns
	var headers []string
	for key := range entity {
		headers = append(headers, key)
	}
	// sorting ensures the columns always appear in the same order
	sort.Strings(headers)

	if e.headers {
		// write the header row only the first time
		for index, header := range headers {
			// convert column index (0, 1, 2) to Excel column name (A, B, C)
			cell, err := excelize.CoordinatesToCellName(index+1, 1)
			if err != nil {
				slog.Error("failed to get cell name", "column", index+1, "row", e.current+1, "error", err)
				return err
			}
			//fmt.Printf("header %s: %s\n", cell, header)
			slog.Debug("setting header cell", "sheet", e.sheet, "cell", cell, "header", header)
			e.excel.SetCellValue(e.sheet, cell, header)
		}
		// don't write the headers anymore
		e.headers = false
		e.current++
	}

	//e.current++ //:= rowIdx + 2 // Rows in Excel are 1-indexed, and row 1 is the header

	for index, header := range headers {
		cell, err := excelize.CoordinatesToCellName(index+1, e.current+1)
		if err != nil {
			slog.Error("failed to get cell name", "column", index+1, "row", e.current+1, "error", err)
		}

		// Fetch value from the map using the header key
		value := entity[header]
		slog.Debug("setting value cell", "sheet", e.sheet, "cell", cell, "header", header, "value", value)
		if err := e.excel.SetCellValue(e.sheet, cell, value); err != nil {
			slog.Debug("failed to set cell value", "sheet", e.sheet, "cell", cell, "header", header, "value", value, "error", err)
		}

	}

	e.current++
	return nil
}

func (e *ExcelEncoder) Close() error {
	if e.excel != nil {
		if err := e.excel.SaveAs(e.path); err != nil {
			slog.Error("failed to save file", "path", e.path, "error", err)
		}
		fmt.Fprintf(os.Stderr, "OK: data exported to %s\n", e.path)
		return e.excel.Close()
	}
	return nil
}
