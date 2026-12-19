package response

import (
	"fmt"
	"io"
	"strconv"

	"httpfromtcp/internal/headers"
)

type StatusCode int

const (
	StatusCode200 = iota
	StatusCode400
	StatusCode500
)

type WriterState int

const (
	WriterStateStatusLine = iota
	WriterStateHeaders
	WriterStateBody
	WriterStateTrailer
	WriterStateDone
)

type Writer struct {
	Conn  io.Writer
	State WriterState
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.State != WriterStateStatusLine {
		return fmt.Errorf("incorrect writer state")
	}

	switch statusCode {
	case StatusCode200:
		_, err := w.Conn.Write([]byte("HTTP/1.1 200 OK\r\n"))
		if err != nil {
			return err
		}
	case StatusCode400:
		_, err := w.Conn.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		if err != nil {
			return err
		}
	case StatusCode500:
		_, err := w.Conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		if err != nil {
			return err
		}
	}

	w.State = WriterStateHeaders
	return nil
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.State != WriterStateHeaders {
		return fmt.Errorf("incorrect writer state")
	}

	for key, value := range headers {
		string := fmt.Sprintf("%s: %s\r\n", key, value)
		_, err := w.Conn.Write([]byte(string))
		if err != nil {
			return err
		}
	}
	_, err := w.Conn.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	w.State = WriterStateBody
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.State != WriterStateBody {
		return 0, fmt.Errorf("incorrect writer state")
	}

	n, err := w.Conn.Write(p)
	if err != nil {
		return 0, err
	}
	w.State = WriterStateDone
	return n, nil
}

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.State != WriterStateBody {
		return 0, fmt.Errorf("incorrect writer state: %d", w.State)
	}

	total := 0
	length := len(p)
	hexstring := fmt.Sprintf("%x\r\n", length)

	n, err := w.Conn.Write([]byte(hexstring))
	total += n
	if err != nil {
		return total, err
	}
	n, err = w.Conn.Write(p)
	total += n
	if err != nil {
		return total, err
	}
	n, err = w.Conn.Write([]byte("\r\n"))
	total += n
	if err != nil {
		return total, err
	}

	return total, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	n, err := w.Conn.Write([]byte("0\r\n"))
	if err != nil {
		return 0, err
	}
	w.State = WriterStateTrailer
	return n, nil
}

func (w *Writer) WriteTrailers(headers headers.Headers) error {
	if w.State != WriterStateTrailer {
		return fmt.Errorf("incorrect state: %d", w.State)
	}

	for key, value := range headers {
		string := fmt.Sprintf("%s: %s\r\n", key, value)
		_, err := w.Conn.Write([]byte(string))
		if err != nil {
			return err
		}
	}
	_, err := w.Conn.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	w.State = WriterStateDone
	return nil
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	switch statusCode {
	case StatusCode200:
		_, err := w.Write([]byte("HTTP/1.1 200 OK\r\n"))
		if err != nil {
			return err
		}
	case StatusCode400:
		_, err := w.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
		if err != nil {
			return err
		}
	case StatusCode500:
		_, err := w.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
		if err != nil {
			return err
		}
	}

	return nil
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for key, value := range headers {
		string := fmt.Sprintf("%s: %s\r\n", key, value)
		_, err := w.Write([]byte(string))
		if err != nil {
			return err
		}
	}
	_, err := w.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	return nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	headers := headers.NewHeaders()
	headers["content-length"] = strconv.Itoa(contentLen)
	headers["connection"] = "close"
	headers["content-type"] = "text/plain"
	return headers
}
