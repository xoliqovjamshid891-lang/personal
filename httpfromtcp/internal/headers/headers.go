package headers

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
)

type Headers struct {
	header map[string]string
}

var rn = []byte("\r\n")

func NewHeader() *Headers {
	return &Headers{
		header: map[string]string{},
	}
}
func isToken(name []byte) bool {
	if len(name) == 0 {
		return false
	}
	for _, ch := range name {
		found := false
		if ch >= 'A' && ch <= 'Z' ||
			ch >= 'a' && ch <= 'z' ||
			ch >= '0' && ch <= '9' {
			found = true
		}
		switch ch {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			found = true
		}
		if !found {
			return false
		}
	}
	return true
}
func (h Headers) Replace(name, value string) {
	m := strings.ToLower(name)

	h.header[m] = fmt.Sprintf("%s,%s", name, value)
}
func (h Headers) Set(name, value string) {
	m := strings.ToLower(name)

	if v, ok := h.header[m]; ok {
		h.header[m] = fmt.Sprintf("%s,%s", v, value)
	} else {
		h.header[m] = value
	}
}
func (h Headers) Get(name string) (string, bool) {
	str, ok := h.header[strings.ToLower(name)]
	return str, ok
}
func headerPars(field []byte) (string, string, error) {
	parts := bytes.SplitN(field, []byte(":"), 2)
	slog.Info("parsHeader", "fileline", string(field))
	if len(parts) != 2 {
		return "", "", fmt.Errorf("malformet field line")
	}
	name := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(name, []byte(" ")) {
		return "", "", fmt.Errorf("malformet field name")
	}
	return string(name), string(value), nil
}
func (h *Headers) Foreach(nv func(n, v string)) {
	for n, v := range h.header {
		nv(n, v)
	}
}
func (h Headers) Parse(data []byte) (int, bool, error) {
	var done = false
	reader := 0
	for {
		idx := bytes.Index(data[reader:], rn)
		if idx == -1 {
			break
		}
		if idx == 0 {
			done = true
			reader += len(rn)
			break
		}
		name, value, err := headerPars(data[reader : reader+idx])
		if err != nil {
			return 0, false, err
		}
		if !isToken([]byte(name)) {
			return 0, false, fmt.Errorf("malformet field line")
		}
		reader += idx + len(rn)
		h.Set(name, value)
	}
	return reader, done, nil
}
