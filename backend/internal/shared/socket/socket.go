// Package socket hides the WebSocket library behind a small interface, so the
// code that uses a connection can be tested without a network.
package socket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/coder/websocket"
)

// Socket is an open connection that carries whole text messages. Read returns
// io.EOF once the other side has closed it.
type Socket interface {
	Read(ctx context.Context) ([]byte, error)
	Write(ctx context.Context, data []byte) error
	Close() error
}

// Accept upgrades a request. MaxBytes is the largest message that may arrive.
func Accept(w http.ResponseWriter, r *http.Request, maxBytes int64) (Socket, error) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return nil, fmt.Errorf("accept websocket: %w", err)
	}
	conn.SetReadLimit(maxBytes)
	return &connection{conn}, nil
}

// WriteJSON sends one value as a text message.
func WriteJSON(ctx context.Context, s Socket, message any) error {
	encoded, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode socket message: %w", err)
	}
	return s.Write(ctx, encoded)
}

type connection struct{ conn *websocket.Conn }

func (c *connection) Read(ctx context.Context) ([]byte, error) {
	_, data, err := c.conn.Read(ctx)
	if websocket.CloseStatus(err) != -1 || errors.Is(err, io.EOF) {
		return nil, io.EOF
	}
	return data, err
}

func (c *connection) Write(ctx context.Context, data []byte) error {
	return c.conn.Write(ctx, websocket.MessageText, data)
}

func (c *connection) Close() error {
	return c.conn.Close(websocket.StatusNormalClosure, "")
}
