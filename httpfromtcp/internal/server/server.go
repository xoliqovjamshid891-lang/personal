package server

import (
	"fmt"
	"io"
	"net"
	"personal/httpfromtcp/internal/request"
	"personal/httpfromtcp/internal/respons"
)

type Handler func(w *respons.Writer, req *request.Request)
type Server struct {
	closed  bool
	hendler Handler
}

func runConnrction(s *Server, conn io.ReadWriteCloser) {
	defer conn.Close()
	responsWrite := respons.NewWriter(conn)
	r, err := request.RequestFromReader(conn)
	if err != nil {
		responsWrite.WriteStatusLine(respons.StatusBadRequest)
		responsWrite.WriteHeader(respons.GetDefaultHeader(0))
		return
	}
	s.hendler(responsWrite, r)
}

func runServer(s *Server, listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if s.closed {
			return
		}
		if err != nil {
			return
		}
		go runConnrction(s, conn)
	}

}
func Serve(port uint16, handle Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := &Server{closed: false, hendler: handle}
	go runServer(server, listener)
	return server, nil
}
func (s *Server) Close() error {
	s.closed = true
	return nil
}
