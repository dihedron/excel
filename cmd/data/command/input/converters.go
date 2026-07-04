package input

import (
	"log/slog"
	"strconv"
	"time"
)

type Converter func(value string) (any, error)

type MakeConverter func(matches ...string) Converter

func ToInt(...string) Converter {
	return func(value string) (any, error) {
		return strconv.Atoi(value)
	}
}

const DefaultDateFormat = "02/01/2006"

func ToTime(values ...string) Converter {
	// create the closure
	var formats []string
	if len(values) >= 2 {
		slog.Debug("initialising converter with custom date formats", "formats", values[1:])
		formats = values[1:]
	} else {
		slog.Debug("initialising converter with default date format", "format", "02/01/2006")
		formats = []string{DefaultDateFormat}
	}
	return func(value string) (any, error) {
		var (
			t   time.Time
			err error
		)
		// loop over the closure value
		for _, format := range formats {
			slog.Debug("parsing value against pattern", "value", value, "pattern", format)
			t, err = time.Parse(format, value)
			if err == nil {
				slog.Debug("value matches pattern")
				break
			}
		}
		return t, err
	}
}
