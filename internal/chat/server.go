package chat

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type Server struct {
	Address string

	Clients map[net.Conn]string

	UserRoom map[string]string
	Rooms    map[string]*Room

	Join    chan net.Conn
	Leave   chan net.Conn
	Message chan string
}

func NewServer(addr string) *Server {

	return &Server{
		Address:  addr,
		Clients:  make(map[net.Conn]string),
		UserRoom: make(map[string]string),
		Rooms:    make(map[string]*Room),
		Join:     make(chan net.Conn),
		Leave:    make(chan net.Conn),
		Message:  make(chan string),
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

	username := strings.TrimSpace(reader.Text())

	s.Clients[conn] = username

	/* Default Room */

	s.UserRoom[username] = "general"

	if _, ok := s.Rooms["general"]; !ok {

		s.Rooms["general"] =
			NewRoom("general")
	}

	s.Rooms["general"].
		Members[username] = true

	s.Join <- conn

	defer func() {

		s.Leave <- conn

		conn.Close()
	}()

	for reader.Scan() {

		text := strings.TrimSpace(
			reader.Text(),
		)

		/* Join Room */

		if strings.HasPrefix(
			text,
			"/join ",
		) {

			roomName :=
				strings.TrimSpace(
					text[6:],
				)

			s.joinRoom(
				username,
				roomName,
			)

			fmt.Fprintf(
				conn,
				"[SERVER] Joined room: %s\n",
				roomName,
			)

			continue
		}

		/* Show Rooms */

		if text == "/rooms" {

			s.showRooms(conn)

			continue
		}

		/* Show Users */

		if text == "/users" {

			s.showUsers(conn)

			continue
		}

		msg := fmt.Sprintf(
			"%s: %s",
			username,
			text,
		)

		s.broadcastRoom(
			username,
			msg,
		)
	}
}

func (s *Server) broadcast(message string) {

	for conn := range s.Clients {

		fmt.Fprintln(
			conn,
			message,
		)
	}
}

func (s *Server) joinRoom(
	username string,
	roomName string,
) {

	oldRoom :=
		s.UserRoom[username]

	if room, ok :=
		s.Rooms[oldRoom]; ok {

		delete(
			room.Members,
			username,
		)
	}

	if _, ok :=
		s.Rooms[roomName]; !ok {

		s.Rooms[roomName] =
			NewRoom(roomName)
	}

	s.Rooms[roomName].
		Members[username] = true

	s.UserRoom[username] =
		roomName
}

func (s *Server) showRooms(
	conn net.Conn,
) {

	fmt.Fprintln(
		conn,
		"Rooms:",
	)

	for room :=
		range s.Rooms {

		fmt.Fprintln(
			conn,
			"-",
			room,
		)
	}
}

func (s *Server) showUsers(
	conn net.Conn,
) {

	fmt.Fprintln(
		conn,
		"Users:",
	)

	for _, user :=
		range s.Clients {

		fmt.Fprintln(
			conn,
			"-",
			user,
		)
	}
}

func (s *Server) broadcastRoom(
	username string,
	message string,
) {

	roomName :=
		s.UserRoom[username]

	room :=
		s.Rooms[roomName]

	for conn, user :=
		range s.Clients {

		if room.Members[user] {

			fmt.Fprintln(
				conn,
				message,
			)
		}
	}
}