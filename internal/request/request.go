package request

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode"

	"httpfromtcp/internal/headers"
)

const bufferSize = 8

type RequestState int

const (
	Initialised = iota
	Done
	ParsingHeaders
)

type Request struct {
	RequestLine RequestLine
	state       RequestState
	Headers     headers.Headers
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.state != Done {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		if n == 0 {
			break
		}
		totalBytesParsed += n
	}

	return totalBytesParsed, nil
}

func (r *Request) parseSingle(data []byte) (int, error) {
	switch r.state {
	case Initialised:
		request_line, n, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if n == 0 {
			return 0, nil
		}

		r.RequestLine = request_line
		r.state = ParsingHeaders
		return n, nil
	case ParsingHeaders:
		n, done, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}
		if done {
			r.state = Done
		}
		return n, nil
	case Done:
		return 0, fmt.Errorf("error: trying to read data in a done state")
	default:
		return 0, fmt.Errorf("error: unknown state")
	}
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize, bufferSize)
	readToIndex := 0
	request := Request{state: Initialised, Headers: headers.NewHeaders()}
	for request.state != Done {
		if readToIndex >= len(buf) {
			new_buf := make([]byte, len(buf)*2, len(buf)*2)
			copy(new_buf, buf)
			buf = new_buf
		}
		n, err := reader.Read(buf[readToIndex:])
		if err == io.EOF {
			request.state = Done
			break
		} else if err != nil {
			return nil, err
		}
		readToIndex += n
		n, err = request.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[n:readToIndex])
		readToIndex -= n
	}

	return &request, nil
}

func parseRequestLine(request []byte) (RequestLine, int, error) {
	index := bytes.Index(request, []byte("\r\n"))
	request_split := strings.Split(string(request), "\r\n")
	if len(request_split) < 2 {
		return RequestLine{}, 0, nil
	}
	request_line := strings.Split(request_split[0], " ")
	if len(request_line) != 3 {
		return RequestLine{}, 0, fmt.Errorf("invalid request line")
	}

	for _, char := range request_line[0] {
		if !unicode.IsUpper(char) {
			return RequestLine{}, 0, fmt.Errorf("error: method is not fully uppercase")
		}
	}

	if request_line[2] != "HTTP/1.1" {
		return RequestLine{}, 0, fmt.Errorf("error: unsupported HTTP verison")
	}

	return RequestLine{
		HttpVersion:   strings.Split(request_line[2], "/")[1],
		RequestTarget: request_line[1],
		Method:        request_line[0],
	}, len(request[:index + 2]), nil
}
