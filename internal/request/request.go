package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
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
	ParsingBody
)

type Request struct {
	RequestLine RequestLine
	state       RequestState
	Headers     headers.Headers
	Body        []byte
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
			r.state = ParsingBody
		}
		return n, nil
	case ParsingBody:
		if lengthS, _ := r.Headers.Get("content-length"); lengthS != "" {
			r.Body = append(r.Body, data...)
			length, err := strconv.Atoi(lengthS)
			if err != nil {
				return len(r.Body), err
			}
			if len(r.Body) > length {
				return len(r.Body), fmt.Errorf("body longer than content-length")
			}

			if len(r.Body) == length {
				r.state = Done
			}
			return len(data), nil
		} else {
			r.state = Done
			return 0, nil
		}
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
		n, readErr := reader.Read(buf[readToIndex:])
		if readErr != nil && readErr != io.EOF {
			return nil, readErr
		}
		readToIndex += n
		n, err := request.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}
		copy(buf, buf[n:readToIndex])
		readToIndex -= n
		if readErr == io.EOF && request.state != Done {
			return nil, fmt.Errorf("prematurely ended")
		} else if readErr == io.EOF && request.state == Done {
			request.state = Done
			break
		}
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
	}, len(request[:index+2]), nil
}
