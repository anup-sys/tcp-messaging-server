# TCP Chat Server

A concurrent TCP Chat Server built in Go that enables multiple clients to communicate in real time using TCP sockets. The project demonstrates networking, concurrency, goroutines, chat rooms, private messaging, and client-server architecture.

## Features

### Multi-Client Support

Multiple clients can connect simultaneously.

```text
Client A
Client B
Client C
Client D
```

### Usernames

Users choose a username when joining.

```text
Enter username:
Anup
```

### Chat Rooms

Create and join rooms dynamically.

```text
/ join general
/ join os
/ join networking
```

### Private Messaging

Send direct messages to specific users.

```text
/ msg Rahul Hello
```

Output:

```text
[Private] Anup: Hello
```

### User Information

```text
/ whoami
```

Output:

```text
You are: Anup
Current Room: os
```

### List Active Rooms

```text
/ rooms
```

Output:

```text
Rooms:
- general
- os
- networking
```

### List Connected Users

```text
/ users
```

Output:

```text
Users:
- Anup
- Rahul
- Priya
```

### Logging

Server events are stored in:

```text
chat.log
```

Example:

```text
[CHAT] Server started
[CHAT] Anup joined chat
[CHAT] Rahul joined chat
[CHAT] Anup -> Rahul (private message)
```

---

## Project Structure

```text
tcp-chat-server-go/
│
├── README.md
├── LICENSE
├── go.mod
│
├── server/
│   └── main.go
│
├── client/
│   └── main.go
│
├── internal/
│   ├── chat/
│   │   ├── server.go
│   │   ├── room.go
│   │   └── client.go
│   │
│   └── utils/
│       └── logger.go
│
├── docs/
│   └── architecture.md
│
└── examples/
    └── demo.txt
```

---

## Technologies Used

* Go
* TCP/IP
* Goroutines
* Concurrent Programming
* Socket Programming
* Linux
* Git & GitHub

---

## Architecture

```text
          +-----------+
          | Client A  |
          +-----------+
                 |
                 |
                 v

         +---------------+
         | TCP Listener  |
         +---------------+
                 |
                 v

      +----------------------+
      |      Chat Server     |
      +----------------------+
         |      |      |
         |      |      |
         v      v      v

    Client B Client C Client D
```

---

## Build

Initialize module:

```bash
go mod tidy
```

Run Server:

```bash
go run server/main.go
```

Run Client:

```bash
go run client/main.go
```

Open multiple terminals and run multiple clients.

---

## Example Session

Client 1:

```text
Enter username:
Anup
```

Client 2:

```text
Enter username:
Rahul
```

Client 1:

```text
Hello Everyone
```

Client 2:

```text
Anup: Hello Everyone
```

Private Message:

```text
/ msg Rahul Hi
```

Output:

```text
[Private] Anup: Hi
```

---

## Commands

| Command                 | Description                    |
| ----------------------- | ------------------------------ |
| `/whoami`               | Show current username and room |
| `/users`                | List connected users           |
| `/rooms`                | List available rooms           |
| `/join room_name`       | Join a room                    |
| `/msg username message` | Send private message           |

---

## Learning Outcomes

This project demonstrates:

* Network Programming
* TCP Socket Communication
* Concurrent Programming with Goroutines
* Client-Server Architecture
* Room-Based Message Routing
* Real-Time Messaging Systems
* Systems Programming in Go

---

## Future Improvements

* Message History
* User Authentication
* Persistent Storage
* File Transfer
* TLS Encryption
* WebSocket Support
* Distributed Chat Architecture

---

## Author

**Anup Kumar**

Built to explore networking, concurrency, distributed systems, and systems programming using Go.
