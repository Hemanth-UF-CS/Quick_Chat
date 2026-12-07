package ws

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"gochatapp/model"

	"github.com/gorilla/websocket"
)

func TestFailedUpgradeReturnsBadRequest(t *testing.T) {
	h := &hub{}
	response := httptest.NewRecorder()
	h.serveWS(response, httptest.NewRequest(http.MethodGet, "/ws", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestConcurrentClientsDeliverAndDisconnect(t *testing.T) {
	var sequence atomic.Int64
	h := &hub{
		clients: make(map[*Client]string),
		saveChat: func(*model.Chat) (string, error) {
			return fmt.Sprint(sequence.Add(1)), nil
		},
	}
	server := httptest.NewServer(http.HandlerFunc(h.serveWS))
	defer server.Close()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	const clientCount = 8
	connections := make([]*websocket.Conn, 0, clientCount)
	for i := 0; i < clientCount; i++ {
		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		connections = append(connections, conn)
		hello := Message{Type: "bootup", User: fmt.Sprint(i)}
		if err := conn.WriteJSON(hello); err != nil {
			t.Fatal(err)
		}
	}
	waitForClients(t, h, clientCount)

	var workers sync.WaitGroup
	for i, conn := range connections {
		workers.Add(1)
		go func(i int, conn *websocket.Conn) {
			defer workers.Done()
			defer conn.Close()

			user := fmt.Sprint(i)
			chat := model.Chat{To: user, Msg: "hello"}
			if err := conn.WriteJSON(Message{Type: "message", Chat: chat}); err != nil {
				t.Errorf("send %s: %v", user, err)
				return
			}
			if err := conn.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
				t.Errorf("set read deadline: %v", err)
				return
			}
			var received model.Chat
			if err := conn.ReadJSON(&received); err != nil {
				t.Errorf("receive %s: %v", user, err)
				return
			}
			if received.From != user || received.To != user || received.Msg != chat.Msg || received.ID == "" {
				t.Errorf("unexpected chat for %s: %+v", user, received)
			}
		}(i, conn)
	}
	workers.Wait()
	waitForClients(t, h, 0)
}

func waitForClients(t *testing.T, h *hub, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		h.mu.Lock()
		got := len(h.clients)
		h.mu.Unlock()
		if got == want {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("hub has %d clients, want %d", got, want)
		}
		time.Sleep(time.Millisecond)
	}
}
