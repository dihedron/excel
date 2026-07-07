package encoder

import (
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

type YAMLEncoder struct{}

func (e *YAMLEncoder) Encode(w io.Writer, data any) error {
	result, err := yaml.Marshal(data)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "---\n%s", string(result))
	return nil
}

func (e *YAMLEncoder) Close() error {
	return nil
}
