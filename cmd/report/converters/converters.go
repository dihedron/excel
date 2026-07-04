package converters

import (
	"log/slog"

	"github.com/dihedron/excel/cmd/report/model"
)

func ToSegmento(...string) func(string) (any, error) {
	return func(value string) (any, error) {

		var s model.Segmento
		err := s.UnmarshalText([]byte(value))
		if err != nil {
			slog.Error("failed to parse segment", "value", value, "error", err)
			return nil, err
		}
		return s, nil
	}
}
