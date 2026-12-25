// Package logger builds the structured logger and carries log fields in a
// context, so every line written during a request or call can be traced.
package logger

import (
	"context"
	"io"
	"log/slog"
	"slices"
)

type contextKey struct{}

// New returns a logger that writes JSON when asJSON is true, or plain text for
// reading in a terminal.
func New(w io.Writer, level slog.Level, asJSON bool) *slog.Logger {
	options := &slog.HandlerOptions{Level: level}
	var handler slog.Handler = slog.NewTextHandler(w, options)
	if asJSON {
		handler = slog.NewJSONHandler(w, options)
	}
	return slog.New(contextHandler{handler})
}

// With returns a context whose log lines also carry the given fields.
func With(ctx context.Context, attrs ...slog.Attr) context.Context {
	return context.WithValue(ctx, contextKey{}, slices.Concat(fields(ctx), attrs))
}

func fields(ctx context.Context) []slog.Attr {
	attrs, _ := ctx.Value(contextKey{}).([]slog.Attr)
	return attrs
}

// contextHandler adds the fields stored in the context to each record.
type contextHandler struct{ slog.Handler }

func (h contextHandler) Handle(ctx context.Context, record slog.Record) error {
	record.AddAttrs(fields(ctx)...)
	return h.Handler.Handle(ctx, record)
}

func (h contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{h.Handler.WithAttrs(attrs)}
}

func (h contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{h.Handler.WithGroup(name)}
}
