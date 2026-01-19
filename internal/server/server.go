package server

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
	"sync/atomic"

	"github.com/glavona/httpfromtcp/internal/request"
	"github.com/glavona/httpfromtcp/internal/response"
)

type Server struct {
	listener net.Listener
	closed   atomic.Bool
	handler  Handler
}

type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	s := &Server{listener: listener, handler: handler}

	go s.listen()

	return s, nil
}

func (s *Server) listen() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			log.Printf("Error accepting connection: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	req, err := request.RequestFromReader(conn)

	if err != nil {
		fmt.Printf(`error %v`, err)

		return
	}

	var buf bytes.Buffer

	handlerErr := s.handler(&buf, req)

	if handlerErr != nil {
		response.WriteStatusLine(conn, handlerErr.StatusCode)
		body := []byte(handlerErr.Message)
		headers := response.GetDefaultHeaders(len(body))
		response.WriteHeaders(conn, headers)
		conn.Write(body)

		return
	}

	response.WriteStatusLine(conn, 200)
	defHeaders := response.GetDefaultHeaders(0)
	response.WriteHeaders(conn, defHeaders)
	buf.WriteTo(conn)

}

func (s *Server) Close() error {
	s.closed.Store(true)
	return s.listener.Close()
}
