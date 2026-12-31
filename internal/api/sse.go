package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"dandai/internal/domain"
)

// Event represents an SSE message sent to connected players.
type Event struct {
	Type    string          `json:"type"`
	Session string          `json:"session_id,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// Hub manages SSE connections for a game session.
type Hub struct {
	mu            sync.RWMutex
	connections   map[chan Event]bool
	snapshot      *domain.GameSession
	generating    bool
}

// NewSSEHub creates a new SSE hub with no initial snapshot.
func NewSSEHub() *Hub {
	return &Hub{
		connections: make(map[chan Event]bool),
	}
}

// Register adds a new client channel to the hub.
func (h *Hub) Register(ch chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.connections[ch] = true
}

// Unregister removes a client channel from the hub.
func (h *Hub) Unregister(ch chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.connections, ch)
	close(ch)
}

// UpdateSnapshot replaces the current session snapshot and broadcasts it.
func (h *Hub) UpdateSnapshot(sess *domain.GameSession) {
	h.mu.Lock()
	h.snapshot = sess
	h.generating = false
	evt := Event{Type: "snapshot", Data: marshalData(sess)}
	for ch := range h.connections {
		select {
		case ch <- evt:
		default:
			// Drop slow consumers to avoid blocking.
		}
	}
	h.mu.Unlock()
}

// SetGenerating marks the hub as currently generating (LLM call in progress).
func (h *Hub) SetGenerating(v bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.generating = v
	evt := Event{Type: "status", Data: json.RawMessage(fmt.Sprintf(`{"generating":%v}`, v))}
	for ch := range h.connections {
		select {
		case ch <- evt:
		default:
		}
	}
}

// Generating returns whether an LLM call is currently in progress.
func (h *Hub) Generating() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.generating
}

// Broadcast sends a message to all connected clients.
func (h *Hub) Broadcast(evt Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.connections {
		select {
		case ch <- evt:
		default:
			// Drop slow consumers.
		}
	}
}

// HandleSSE sets up the SSE endpoint for a client connection.
func (h *Hub) HandleSSE(w http.ResponseWriter, req *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	ch := make(chan Event, 32)
	h.Register(ch)

	// Send initial snapshot.
	h.mu.RLock()
	if h.snapshot != nil {
		snapEvt := Event{Type: "snapshot", Data: marshalData(h.snapshot)}
		select {
		case ch <- snapEvt:
		default:
		}
	}
	h.mu.RUnlock()

	ctx := req.Context()

	// Heartbeat goroutine: send a comment every 15s to keep the connection alive.
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				fmt.Fprint(w, ": heartbeat\n\n")
				flusher.Flush()
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			h.Unregister(ch)
			return
		case evt, ok := <-ch:
			if !ok {
				return
			}
			data, err := json.Marshal(evt.Data)
			if err != nil {
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", string(data))
			flusher.Flush()
		}
	}
}

// marshalData converts a value to json.RawMessage for SSE payloads.
func marshalData(v interface{}) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("{}")
	}
	return json.RawMessage(b)
}
