package encoder

import (
	"encoding/csv"
	"errors"
	"io"
)

type CSVEncoder struct {
	writer *csv.Writer
	mapper func(data any) ([]string, error)
}

func WithDataMapper(mapper func(data any) ([]string, error)) Option {
	return func(e Encoder) error {
		if ce, ok := e.(*CSVEncoder); ok {
			ce.mapper = mapper
		}
		return nil
	}
}

func (e *CSVEncoder) Encode(w io.Writer, data any) error {
	if e.writer == nil {
		e.writer = csv.NewWriter(w)
	}

	var (
		record []string
		err    error
	)
	if e.mapper != nil {
		record, err = e.mapper(data)
		if err != nil {
			return err
		}
	} else {
		return errors.New("no mapper function provided")
	}
	e.writer.Write(record)
	return nil
}

func (e *CSVEncoder) Close() error {
	e.writer.Flush()
	return nil
}
