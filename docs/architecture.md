# TCP Chat Server Architecture

## Overview

The TCP Chat Server is a concurrent client-server application built in Go. It allows multiple clients to connect simultaneously, communicate in real time, join chat rooms, and send private messages.

The system uses TCP sockets, goroutines, and channels to manage client communication efficiently.

---

## High-Level Architecture

```text
                    +----------------+
                    |    Client A    |
                    +----------------+
                            |
                            |
                            v

                    +----------------+
                    |    TCP Socket  |
                    +----------------+
                            |
                            |
                            v

+--------------------------------------------------+
|                    Chat Server                   |
|--------------------------------------------------|
|                                                  |
|  +------------------+                            |
|  | Connection Pool  |                            |
|  +------------------+                            |
|                                                  |
|  +------------------+                            |
|  | Client Manager   |                            |
|  +------------------+                            |
|                                                  |
|  +------------------+                            |
|  | Room Manager     |                            |
|  +------------------+                            |
|                                                  |
|  +------------------+                            |
|  | Message Router   |                            |
|  +------------------+                            |
|                                                  |
+--------------------------------------------------+
       |                 |                 |
       v                 v                 v

+-----------+     +-----------+     +-----------+
| Client B  |     | Client C  |     | Client D  |
+-----------+     +-----------+     +-----------+
```

---

## Components

### 1. TCP Listener

Responsible for:

* Listening on port 8080
* Accepting incoming client connections
* Creating a goroutine for each client

Implementation:

```go
net.Listen("tcp", ":8080")
```

---

### 2. Client Manager

Maintains:

```go
Clients map[net.Conn]string
```

Stores:

```text
Connection -> Username
```

Example:

```text
127.0.0.1:54321 -> Anup
127.0.0.1:54322 -> Rahul
```

---

### 3. Room Manager

Maintains:

```go
Rooms map[string]*Room
UserRoom map[string]string
```

Example:

```text
general
os
networking
golang
```

Responsible for:

* Creating rooms
* Joining rooms
* Tracking room members

---

### 4. Message Router

Routes messages:

#### Room Messages

```text
Anup: Hello
```

Delivered only to users in the same room.

#### Private Messages

```text
/ msg Rahul Hello
```

Delivered only to the target user.

---

### 5. Logger

Maintains:

```text
chat.log
```

Stores:

```text
User Join Events
User Leave Events
Private Messages
Server Startup
```

Example:

```text
[CHAT] Server started
[CHAT] Anup joined chat
[CHAT] Rahul joined chat
[CHAT] Anup -> Rahul (private message)
```

---

## Concurrency Model

Each client connection runs in an independent goroutine.

```text
Client A
   |
 Goroutine

Client B
   |
 Goroutine

Client C
   |
 Goroutine
```

Advantages:

* Concurrent client handling
* Non-blocking communication
* Scalable architecture

---

## Communication Flow

### Join Chat

```text
Client Connects
        |
        v
Enter Username
        |
        v
Add To Client Map
        |
        v
Join General Room
        |
        v
Broadcast Join Event
```

---

### Room Message

```text
User Sends Message
        |
        v
Identify Current Room
        |
        v
Broadcast To Room Members
```

---

### Private Message

```text
/msg Rahul Hello
        |
        v
Find Rahul
        |
        v
Send Direct Message
```

---

## Data Structures

### Room

```go
type Room struct {
    Name string
    Members map[string]bool
}
```

### Server

```go
type Server struct {
    Clients map[net.Conn]string
    Rooms map[string]*Room
    UserRoom map[string]string
}
```

---

## Current Features

* Username Authentication
* Multiple Client Support
* Concurrent Connections
* Chat Rooms
* Private Messaging
* User Listing
* Room Listing
* Logging
* TCP Communication

---

## Future Improvements

### Phase 1

* Message History
* Clear History
* User Status

### Phase 2

* Authentication
* Persistent Storage
* File Transfer

### Phase 3

* TLS Encryption
* WebSocket Gateway
* Distributed Chat Servers

---

## Technologies Used

* Go
* TCP/IP
* Goroutines
* Channels
* Linux
* Git
* GitHub

---

## Learning Outcomes

This project demonstrates:

* Network Programming
* Socket Programming
* Concurrent Programming
* Distributed Systems Fundamentals
* Client-Server Architecture
* Real-Time Communication
* Systems Programming in Go
