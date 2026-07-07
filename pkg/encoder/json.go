package encoder

import (
	"encoding/json"
	"fmt"
	"io"
)

type JSONEncoder struct {
	indent bool
}

func WithIndentation() Option {
	return func(e Encoder) error {
		if je, ok := e.(*JSONEncoder); ok {
			je.indent = true
		}
		return nil
	}
}

func (e *JSONEncoder) Encode(w io.Writer, data any) error {
	var (
		result []byte
		err    error
	)
	if e.indent {
		result, err = json.MarshalIndent(data, "", "  ")
	} else {
		result, err = json.Marshal(data)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%s\n", string(result))
	return nil
}

func (e *JSONEncoder) Close() error {
	return nil
}
