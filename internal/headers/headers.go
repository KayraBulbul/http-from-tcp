package headers

import (
	"bytes"
	"fmt"
	"strings"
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
		return 0, true, nil
	}
	parts := strings.SplitN(string(data)[:index], ":", 2)
	if len(parts) < 2 {
		return 0, false, fmt.Errorf("invalid header")
	}
	if parts[0][0] == ' ' || parts[0][len(parts[0])-1] == ' ' {
		return 0, false, fmt.Errorf("invalid header")
	}
	trimmed := strings.Trim(parts[1], " ")
	h[parts[0]] = trimmed

	total := len(data[:index]) + 2 // 2 for the 2 bytes \r, \n
	return total, false, nil
}
