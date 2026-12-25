package io

import (
	"context"
	"encoding/json"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"

	"app/source/database/repository"
	"app/source/dependencies/service"
)

const (
	pingInterval = 30 * time.Second
	sendTimeout  = 10 * time.Second
	outboxSize   = 64
)

type connection struct {
	session service.Session
	project uuid.UUID
	outbox  chan []byte
	close   context.CancelFunc
}

type opening struct {
	ProjectID *uuid.UUID `json:"projectId"`
}

type answer struct {
	Type      string    `json:"type"`
	ProjectID uuid.UUID `json:"projectId"`
}

func (h *Hub) Serve(socket *websocket.Conn, session service.Session) {
	ctx, cancel := context.WithCancel(context.Background())
	c := &connection{session: session, outbox: make(chan []byte, outboxSize), close: cancel}

	h.mu.Lock()
	h.connections[c] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.connections, c)
		h.mu.Unlock()
		cancel()
		_ = socket.CloseNow()
	}()

	go c.write(ctx, socket)
	for {
		var message opening
		if err := wsjson.Read(ctx, socket, &message); err != nil {
			return
		}
		if err := h.open(ctx, c, message.ProjectID); err != nil {
			return
		}
	}
}

func (h *Hub) open(ctx context.Context, c *connection, projectID *uuid.UUID) error {
	watch, reply := uuid.Nil, []byte(nil)
	if projectID != nil {
		allowed, err := repository.CanView(h.db.WithContext(ctx), *projectID, c.session.UserID)
		if err != nil {
			return err
		}
		result := answer{"project.refused", *projectID}
		if allowed {
			watch, result.Type = *projectID, "project.opened"
		}
		if reply, err = json.Marshal(result); err != nil {
			return err
		}
	}

	h.mu.Lock()
	c.project = watch
	h.mu.Unlock()
	if reply != nil {
		c.push(reply)
	}
	return nil
}

func (c *connection) push(message []byte) {
	select {
	case c.outbox <- message:
	default:
		c.close()
	}
}

func (c *connection) write(ctx context.Context, socket *websocket.Conn) {
	defer c.close()
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()

	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case message := <-c.outbox:
			err = within(ctx, func(ctx context.Context) error { return socket.Write(ctx, websocket.MessageText, message) })
		case <-ping.C:
			err = within(ctx, socket.Ping)
		}
		if err != nil {
			return
		}
	}
}

func within(ctx context.Context, action func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	return action(ctx)
}
