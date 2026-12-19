package headers

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
)

const CRLF = "\r\n"

type Headers map[string]string

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	index := bytes.Index(data, []byte(CRLF))
	if index == -1 {
		return 0, false, nil
	}
	if index == 0 {
		return 2, true, nil
	}
	parts := strings.SplitN(string(data)[:index], ":", 2)
	if len(parts) < 2 {
		return 0, false, nil
	}
	if parts[0][0] == ' ' || parts[0][len(parts[0])-1] == ' ' {
		return 0, false, fmt.Errorf("whitespace before or after the header key")
	}
	for _, r := range parts[0] {
		if !unicode.IsLetter(r) && !strings.ContainsRune("!#$%&'*+-.^_`|~", r) {
			return 0, false, fmt.Errorf("invalid character in header")
		}
	}
	lower := bytes.ToLower([]byte(parts[0]))
	trimmed := strings.Trim(parts[1], " ")
	if _, ok := h[string(lower)]; ok {
		h[string(lower)] += fmt.Sprintf(",%s", parts[1])
	} else {
		h[string(lower)] = trimmed
	}

	total := len(data[:index]) + 2 // 2 for the 2 bytes \r, \n
	return total, false, nil
}

func (h Headers) Get(key string) (string, error) {
	if value, ok := h[key]; ok {
		return value, nil
	} else {
		return "", fmt.Errorf("header not in headers list")
	}
}

func (h Headers) Set(key, value string) error {
	if _, ok := h[key]; !ok {
		return fmt.Errorf("header does not exist")
	}
	h[key] = value
	return nil
}

func (h Headers) Remove(key string) error {
	if _, ok := h[key]; ok {
		delete(h, key)
		return nil
	}
	return fmt.Errorf("key does not exist")
}

func (h Headers) Add(key, value string) error {
	if _, ok := h[key]; !ok {
		h[key] = value
		return nil
	}

	return fmt.Errorf("header already exists")
}

func (h Headers) Clear() {
	for key := range h {
		delete(h, key)
	}
}
