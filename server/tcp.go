package server

import (
	"errors"
	"log"
	"net"
	"time"

	"microsus/view"
)

// RequestHandler processa uma requisição HTTP já parseada e escreve a resposta na conexão.
type RequestHandler interface {
	Handle(conn net.Conn, req *Request) error
}

// TCPServer é um servidor HTTP/1.1 sequencial construído sobre sockets TCP.
type TCPServer struct {
	addr        string
	handler     RequestHandler
	readTimeout time.Duration
	listener    net.Listener
}

func NewTCPServer(addr string, handler RequestHandler) *TCPServer {
	return &TCPServer{
		addr:        addr,
		handler:     handler,
		readTimeout: 10 * time.Second,
	}
}

func (s *TCPServer) Start() (string, error) {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return "", err
	}
	s.listener = ln
	return ln.Addr().String(), nil
}

func (s *TCPServer) Serve() error {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		s.handleConnection(conn)
	}
}

func (s *TCPServer) Close() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

func (s *TCPServer) handleConnection(conn net.Conn) {
	defer conn.Close()

	if s.readTimeout > 0 {
		_ = conn.SetReadDeadline(time.Now().Add(s.readTimeout))
	}

	req, err := ReadRequest(conn)
	if err != nil {
		view.JSONErro(conn, 400, "Requisição HTTP inválida: "+err.Error())
		return
	}

	if err := s.handler.Handle(conn, req); err != nil {
		log.Printf("erro ao responder %s %s: %v", req.Method, req.Path, err)
	}
}
