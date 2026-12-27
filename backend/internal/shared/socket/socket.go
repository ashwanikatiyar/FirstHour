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
	"slices"

	"github.com/coder/websocket"
)

// ErrLost means a connection broke instead of being closed on purpose.
var ErrLost = errors.New("the connection was lost")

// Socket is an open connection that carries whole text messages. Read returns
// io.EOF once the other side has closed it, and ErrLost if it broke.
type Socket interface {
	Read(ctx context.Context) ([]byte, error)
	Write(ctx context.Context, data []byte) error
	Close() error
}

// Connection is a socket that was just accepted.
type Connection interface {
	Socket
	// Ping checks that the other side is still there. It needs a Read running.
	Ping(ctx context.Context) error
	// CloseWith closes with a code from 4000 to 4999 and a reason to show.
	CloseWith(code int, reason string) error
}

// Accept upgrades a request. MaxBytes is the largest message that may arrive. A
// browser is refused unless its page came from this server or from one of the
// given hosts.
func Accept(w http.ResponseWriter, r *http.Request, maxBytes int64, hosts ...string) (Connection, error) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: hosts})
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

// lostCodes are close codes that mean trouble and not a decision.
var lostCodes = []websocket.StatusCode{
	websocket.StatusGoingAway, websocket.StatusInternalError, websocket.StatusServiceRestart, websocket.StatusTryAgainLater,
}

type connection struct{ conn *websocket.Conn }

func (c *connection) Read(ctx context.Context) ([]byte, error) {
	_, data, err := c.conn.Read(ctx)
	switch status := websocket.CloseStatus(err); {
	case err == nil:
		return data, nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case status == -1 || slices.Contains(lostCodes, status):
		return nil, fmt.Errorf("%w: %v", ErrLost, err) //nolint:errorlint // the cause may be io.EOF, which means something else here
	}
	return nil, io.EOF
}

func (c *connection) Write(ctx context.Context, data []byte) error {
	return c.conn.Write(ctx, websocket.MessageText, data)
}

func (c *connection) Ping(ctx context.Context) error { return c.conn.Ping(ctx) }

func (c *connection) CloseWith(code int, reason string) error {
	return c.conn.Close(websocket.StatusCode(code), reason)
}

func (c *connection) Close() error {
	return c.conn.Close(websocket.StatusNormalClosure, "")
}
