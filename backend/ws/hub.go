package ws

import (
	"context"
	"encoding/json"
	"sync"

	"nhooyr.io/websocket"
)

type Event struct {
	Event     string          `json:"event"`
	SessionID string          `json:"sessionId"`
	Data      json.RawMessage `json:"data"`
}

type entry struct {
	conn *websocket.Conn
	ctx  context.Context
}

type Hub struct {
	mu    sync.RWMutex
	conns map[string]*entry
}

var hub = &Hub{
	conns: make(map[string]*entry),
}

func (h *Hub) register(sessionID string, conn *websocket.Conn, ctx context.Context) {
	h.mu.Lock()
	h.conns[sessionID] = &entry{conn: conn, ctx: ctx}
	h.mu.Unlock()
}

func (h *Hub) unregister(sessionID string) {
	h.mu.Lock()
	delete(h.conns, sessionID)
	h.mu.Unlock()
}

func (h *Hub) send(sessionID string, event Event) error {
	h.mu.RLock()
	e, ok := h.conns[sessionID]
	h.mu.RUnlock()
	if !ok {
		return nil
	}

	b, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return e.conn.Write(e.ctx, websocket.MessageText, b)
}

func Broadcast(sessionID, eventName string, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return hub.send(sessionID, Event{
		Event:     eventName,
		SessionID: sessionID,
		Data:      json.RawMessage(b),
	})
}
