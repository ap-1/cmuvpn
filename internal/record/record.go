package record

import (
	"fmt"
	"strings"
)

func Encode(fields ...string) []byte {
	var b strings.Builder
	for _, f := range fields {
		b.WriteString(f)
		b.WriteByte(0)
	}

	return []byte(b.String())
}

func Decode(b []byte, n int) ([]string, error) {
	fields := strings.Split(string(b), "\x00")
	if len(fields) > 0 && fields[len(fields)-1] == "" {
		fields = fields[:len(fields)-1]
	}

	if len(fields) != n {
		return nil, fmt.Errorf("expected %d NUL-separated fields, got %d", n, len(fields))
	}

	return fields, nil
}
