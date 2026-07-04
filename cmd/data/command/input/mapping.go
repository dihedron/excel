package input

import (
	"regexp"
	"strings"
)

var converters = map[*regexp.Regexp]MakeConverter{}

func WithConverter(pattern string, converter MakeConverter) {
	converters[regexp.MustCompile(pattern)] = converter
}

func WithDefaultConverters() {
	WithConverter(`^int$`, ToInt)
	WithConverter(`^date\(.*\)$`, ToTime)
}

func getConverter(value string) Converter {
	for pattern, converter := range converters {
		if matches := pattern.FindStringSubmatch(value); len(matches) > 0 {
			return converter(matches...)
		}
	}
	return nil
}

type Mapping struct {
	Name      string
	Offset    int
	Value     string
	Converter func(string) (any, error)
}

func (m *Mapping) UnmarshalFlag(value string) error {
	values := strings.Split(value, ":")
	m.Name = values[0]
	if offset, err := getOffset(values[1]); err == nil && offset > -1 {
		m.Offset = offset
		if len(values) > 2 {
			m.Converter = getConverter(values[2])
		}
	} else {
		m.Offset = -1
		m.Value = values[1]
	}
	return nil
}
