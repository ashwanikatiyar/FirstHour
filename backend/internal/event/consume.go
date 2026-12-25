package event

import (
	"context"
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/logger"
)

// Handle reacts to one event.
type Handle func(ctx context.Context, event Event) error

// Consume passes each event to handle, one at a time and in order, until ctx or
// the subscription ends. One failing event is logged and does not stop the rest.
func Consume(ctx context.Context, log *slog.Logger, subscription Subscription, handle Handle) {
	defer subscription.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case event, open := <-subscription.Events():
			if !open {
				return
			}
			eventCtx := logger.With(ctx,
				slog.String(constants.LogKeySearchID, string(event.SearchID)),
				slog.String(constants.LogKeyEvent, string(event.Payload.EventType())),
			)
			if err := handleSafely(eventCtx, handle, event); err != nil {
				log.ErrorContext(eventCtx, "could not handle event", slog.Any(constants.LogKeyError, err))
			}
		}
	}
}

func handleSafely(ctx context.Context, handle Handle, event Event) (err error) {
	defer func() {
		if cause := recover(); cause != nil {
			err = fmt.Errorf("panic: %v\n%s", cause, debug.Stack())
		}
	}()
	return handle(ctx, event)
}
