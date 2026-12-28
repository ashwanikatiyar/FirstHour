package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/live"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/mapper"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/service"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/socket"
)

// Follower reads a search as it happens.
type Follower interface {
	Follow(ctx context.Context, id domain.SearchID, after int64, show func(event.Event) error) (found bool, err error)
}

// TokenVerifier checks a viewer's token.
type TokenVerifier interface {
	Verify(token, subject string, now time.Time) bool
}

// Watch sends a search to a live map.
type Watch struct {
	log      *slog.Logger
	searches Follower
	tokens   TokenVerifier
	origins  []string
}

// NewWatch builds the handler. Only websites in origins may open the socket.
func NewWatch(log *slog.Logger, searches Follower, tokens TokenVerifier, origins []string) *Watch {
	return &Watch{log: log, searches: searches, tokens: tokens, origins: origins}
}

// Serve sends everything that has happened, then everything new.
func (h *Watch) Serve(w http.ResponseWriter, r *http.Request) {
	connection, err := socket.Accept(w, r, constants.WatchMaxBytes, h.origins...)
	if err != nil { // Accept has already answered the request
		h.log.WarnContext(r.Context(), "could not open a live socket", slog.Any(constants.LogKeyError, err))
		return
	}
	defer func() { _ = connection.Close() }()

	id := r.PathValue(constants.PathValueID)
	watch, err := h.introduce(r.Context(), connection)
	if err != nil || !h.tokens.Verify(watch.Token, id, time.Now()) {
		_ = connection.CloseWith(constants.WatchRefused, "This link does not work any more.")
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go h.keepOpen(ctx, cancel, connection)
	found, err := h.searches.Follow(ctx, domain.SearchID(id), watch.After, func(e event.Event) error {
		envelope, err := mapper.EventToDTO(e)
		if err != nil {
			return err
		}
		writeCtx, done := context.WithTimeout(ctx, constants.WatchWriteTimeout)
		defer done()
		return socket.WriteJSON(writeCtx, connection, envelope)
	})
	switch {
	case !found || err == nil:
		_ = connection.CloseWith(constants.WatchEnded, "This drill has ended.")
	case errors.Is(err, service.ErrInterrupted):
		_ = connection.CloseWith(constants.WatchInterrupted, "The server restarts. Please connect again.")
	case ctx.Err() == nil:
		h.log.WarnContext(ctx, "a live socket failed", slog.Any(constants.LogKeyError, err))
	}
}

func (h *Watch) introduce(ctx context.Context, connection socket.Socket) (live.Watch, error) {
	ctx, cancel := context.WithTimeout(ctx, constants.WatchStartTimeout)
	defer cancel()
	data, err := connection.Read(ctx)
	if err != nil {
		return live.Watch{}, err
	}
	var watch live.Watch
	err = json.Unmarshal(data, &watch)
	return watch, err
}

// keepOpen notices when the viewer leaves, and keeps a quiet socket alive.
func (h *Watch) keepOpen(ctx context.Context, gone context.CancelFunc, connection socket.Connection) {
	go func() {
		defer gone()
		for {
			if _, err := connection.Read(ctx); err != nil {
				if !errors.Is(err, io.EOF) && ctx.Err() == nil {
					h.log.DebugContext(ctx, "a viewer disappeared", slog.Any(constants.LogKeyError, err))
				}
				return
			}
		}
	}()
	ticker := time.NewTicker(constants.WatchPingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, done := context.WithTimeout(ctx, constants.WatchWriteTimeout)
			err := connection.Ping(pingCtx)
			done()
			if err != nil {
				gone()
				return
			}
		}
	}
}
