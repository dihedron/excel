package encoder

import "io"

type NullEncoder struct{}

func (e *NullEncoder) Encode(w io.Writer, data any) error {
	return nil
}

func (e *NullEncoder) Close() error {
	return nil
}
