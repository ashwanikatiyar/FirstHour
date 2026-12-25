// Package requestid carries the ID of a request in its context.
package requestid

import "context"

type key struct{}

// With returns a context that carries the ID.
func With(ctx context.Context, id string) context.Context { return context.WithValue(ctx, key{}, id) }

// From returns the ID, or an empty string if there is none.
func From(ctx context.Context) string {
	id, _ := ctx.Value(key{}).(string)
	return id
}
