# QuickChat — Instant Messaging Platform

A local real-time chat demo built with Go and React. One WebSocket server delivers
messages to connected participants, while Redis stores users, contact lists, and chat history.

Based on the tutorial [*Create a chat application in Golang with Redis and ReactJS*](https://levelup.gitconnected.com/create-a-chat-application-in-golang-with-redis-and-reactjs-c75611717f84).

![QuickChat screenshot](QuickChat.png)

## Architecture

```
Browser ── WebSocket :8081 ── Go socket hub ── Redis
   │                                             ▲
   └────── REST :8080 ─────── Go HTTP API ────────┘
```

## Tech stack

| Layer | Technology |
|---|---|
| Backend HTTP | Go · Gorilla Mux |
| Backend WebSocket | Go · Gorilla WebSocket |
| Live message fanout | In-process WebSocket hub |
| History store | Redis (string values and sorted sets) |
| Frontend | React |
| CORS | rs/cors |

## Local setup

**Prerequisites:** Go 1.22+, Node.js 16+, Redis running on `localhost:6379`

```bash
git clone https://github.com/Hemanth-UF-CS/Quick_Chat.git
cd Quick_Chat
```

Copy the example env file and configure:
```bash
cat > .env <<'EOF'
REDIS_CONNECTION_STRING=localhost:6379
REDIS_PASSWORD=
EOF
```

Install Go dependencies:
```bash
go mod download
```

Install frontend dependencies:
```bash
cd client && npm install && cd ..
```

**Run (3 terminals):**

```bash
# Terminal 1 — HTTP API server
go run main.go --server=http

# Terminal 2 — WebSocket server
go run main.go --server=websocket

# Terminal 3 — React frontend
cd client && npm start
```

App is live at **http://localhost:3000**

## Tests

```bash
go test -race ./...                             # unit and loopback WebSocket tests
REDIS_CONNECTION_STRING=localhost:6379 \
  go test -tags integration ./pkg/redisrepo     # against a live Redis instance
```

## Key design decisions

The hub protects connection membership with a mutex. Each registered connection
has one writer and a bounded queue. A saturated connection is closed, so it cannot
block delivery to other clients. Accepted messages are persisted before fanout.

Cross-instance fanout, reconnect with history reconciliation, and authenticated
WebSocket sessions remain future work. Use the app on a trusted local development
network. The demo uses client-asserted socket identities and has no server-issued sessions.
