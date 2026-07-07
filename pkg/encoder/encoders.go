package encoder

import (
	"errors"
	"io"
)

type Encoder interface {
	Encode(w io.Writer, data any) error
	Close() error
}

type Option func(e Encoder) error

func New(format string, opts ...Option) (Encoder, error) {
	var e Encoder
	switch format {
	case "json":
		e = &JSONEncoder{}
	case "yaml":
		e = &YAMLEncoder{}
	case "text":
		e = &TextEncoder{}
	case "csv":
		e = &CSVEncoder{}
	case "excel":
		e = &ExcelEncoder{}
	case "none":
		e = &NullEncoder{}
	default:
		return nil, errors.New("unsupported format")
	}
	for _, opt := range opts {
		if err := opt(e); err != nil {
			return nil, err
		}
	}
	return e, nil
}
