package chat

import (
	"bufio"
	"fmt"
	"net"
)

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

		go s.handleClient(conn)
	}
}

func (s *Server) handleChannels() {
	for {
		select {

		case conn := <-s.Join:

			username := s.Clients[conn]

			s.broadcast(
				fmt.Sprintf(
					"[SERVER] %s joined chat",
					username,
				),
			)

		case conn := <-s.Leave:

			username := s.Clients[conn]

			delete(s.Clients, conn)

			s.broadcast(
				fmt.Sprintf(
					"[SERVER] %s left chat",
					username,
				),
			)

		case msg := <-s.Message:
			s.broadcast(msg)
		}
	}
}

func (s *Server) handleClient(conn net.Conn) {

	reader := bufio.NewScanner(conn)

	fmt.Fprintln(conn, "Enter username:")

	if !reader.Scan() {
		conn.Close()
		return
	}

	username := reader.Text()

	s.Clients[conn] = username

	s.Join <- conn

	defer func() {
		s.Leave <- conn
		conn.Close()
	}()

	for reader.Scan() {

		text := reader.Text()

		msg := fmt.Sprintf(
			"%s: %s",
			username,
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