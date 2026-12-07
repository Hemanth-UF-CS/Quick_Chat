package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"gochatapp/model"
	"gochatapp/pkg/redisrepo"

	"github.com/gorilla/websocket"
)

const (
	sendQueueSize = 32
	messageLimit  = 64 << 10
	writeTimeout  = 5 * time.Second
)

type Client struct {
	Conn *websocket.Conn
	send chan model.Chat
}

type Message struct {
	Type string     `json:"type"`
	User string     `json:"user,omitempty"`
	Chat model.Chat `json:"chat,omitempty"`
}

type hub struct {
	mu       sync.Mutex
	clients  map[*Client]string
	saveChat func(*model.Chat) (string, error)
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// The local React development server runs on a different port.
	CheckOrigin: func(*http.Request) bool { return true },
}

func (h *hub) serveWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(messageLimit)

	client := &Client{Conn: conn, send: make(chan model.Chat, sendQueueSize)}
	defer conn.Close()
	defer h.remove(client)

	var hello Message
	if err := conn.ReadJSON(&hello); err != nil || hello.Type != "bootup" || hello.User == "" {
		return
	}
	h.mu.Lock()
	h.clients[client] = hello.User
	h.mu.Unlock()
	go client.writeMessages()

	for {
		var incoming Message
		_, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if err := json.Unmarshal(payload, &incoming); err != nil {
			continue
		}
		if incoming.Type != "message" || incoming.Chat.To == "" {
			continue
		}
		chat := incoming.Chat
		chat.From = hello.User
		chat.Timestamp = time.Now().Unix()

		id, err := h.saveChat(&chat)
		if err != nil {
			log.Println("unable to save WebSocket chat")
			return
		}

		chat.ID = id
		h.publish(chat)
	}
}

func (c *Client) writeMessages() {
	defer c.Conn.Close()
	for chat := range c.send {
		if err := c.Conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
			return
		}
		if err := c.Conn.WriteJSON(chat); err != nil {
			return
		}
	}
}

func (h *hub) remove(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, present := h.clients[client]; present {
		delete(h.clients, client)
		close(client.send)
	}
}

func (h *hub) publish(chat model.Chat) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for client, username := range h.clients {
		if username != chat.From && username != chat.To {
			continue
		}
		select {
		case client.send <- chat:
		default:
			delete(h.clients, client)
			close(client.send)
			client.Conn.Close()
		}
	}
}

func StartWebsocketServer() {
	redisClient := redisrepo.InitialiseRedis()
	defer redisClient.Close()

	h := &hub{clients: make(map[*Client]string), saveChat: redisrepo.CreateChat}
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", h.serveWS)
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("Simple Server"))
	})
	server := &http.Server{
		Addr:              ":8081",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Printf("WebSocket server stopped: %v", err)
	}
}
