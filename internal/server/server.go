package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
)

type Server struct {
	Listener  net.Listener
	Handler   Handler
	Is_Closed atomic.Bool
}

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

type Handler func(w *response.Writer, req *request.Request)

func (s *Server) Close() error {
	s.Is_Closed.Store(true)
	err := s.Listener.Close()
	if err != nil {
		return err
	}
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			if s.Is_Closed.Load() {
				return
			}
			log.Printf("accept: error: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	req, err := request.RequestFromReader(conn)
	if err != nil {
		log.Printf("parsing request: error: %v", err)
		message := "parsing request: error"
		_ = response.WriteStatusLine(conn, response.StatusCode400)
		headers := response.GetDefaultHeaders(len(message))
		_ = response.WriteHeaders(conn, headers)
		_, _ = conn.Write([]byte(message))
		return
	}
	writer := response.Writer{Conn: conn, State: response.WriterStateStatusLine}
	s.Handler(&writer, req)
}

func Serve(handler Handler, port int) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{Listener: listener, Handler: handler}

	go server.listen()

	return server, nil
}
