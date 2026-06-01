package chat

import (
	"bufio"
	"fmt"
	"net"
)

type Client struct {
	Conn net.Conn
	Name string
}

type Server struct {
	Address string
	Clients map[net.Conn]string
	Join    chan net.Conn
	Leave   chan net.Conn
	Message chan string
}

func NewServer(addr string) *Server {
	return &Server{
		Address: addr,
		Clients: make(map[net.Conn]string),
		Join:    make(chan net.Conn),
		Leave:   make(chan net.Conn),
		Message: make(chan string),
	}
}

func (s *Server) Start() {
	listener, err := net.Listen("tcp", s.Address)

	if err != nil {
		panic(err)
	}

	defer listener.Close()

	go s.handleChannels()

	for {
		conn, err := listener.Accept()

		if err != nil {
			continue
		}

		s.Join <- conn

		go s.handleClient(conn)
	}
}

func (s *Server) handleChannels() {
	for {
		select {

		case conn := <-s.Join:
			s.Clients[conn] = conn.RemoteAddr().String()

			s.broadcast(
				fmt.Sprintf(
					"[SERVER] %s joined",
					conn.RemoteAddr().String(),
				),
			)

		case conn := <-s.Leave:
			delete(s.Clients, conn)

			s.broadcast(
				fmt.Sprintf(
					"[SERVER] %s left",
					conn.RemoteAddr().String(),
				),
			)

		case msg := <-s.Message:
			s.broadcast(msg)
		}
	}
}

func (s *Server) handleClient(conn net.Conn) {
	defer func() {
		s.Leave <- conn
		conn.Close()
	}()

	reader := bufio.NewScanner(conn)

	for reader.Scan() {
		text := reader.Text()

		msg := fmt.Sprintf(
			"%s: %s",
			conn.RemoteAddr().String(),
			text,
		)

		s.Message <- msg
	}
}

func (s *Server) broadcast(message string) {
	for conn := range s.Clients {
		fmt.Fprintln(conn, message)
	}
}