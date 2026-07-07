package encoder

import (
	"fmt"
	"io"
)

type TextEncoder struct{}

func (e *TextEncoder) Encode(w io.Writer, data any) error {
	fmt.Fprintf(w, "%+v\n", data)
	return nil
}

func (e *TextEncoder) Close() error {
	return nil
}
