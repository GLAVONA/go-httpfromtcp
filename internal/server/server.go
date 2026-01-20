package server

import (
	"fmt"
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

type Handler func(w *response.Writer, req *request.Request)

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

	w := response.NewWriter(conn)
	s.handler(w, req)
}

func (s *Server) Close() error {
	s.closed.Store(true)
	return s.listener.Close()
}
