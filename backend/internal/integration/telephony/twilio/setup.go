package twilio

import (
	"context"
	"errors"
	"fmt"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/dto/relay"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/socket"
)

// ErrNoSetup means a socket did not start the way Conversation Relay does.
var ErrNoSetup = errors.New("the relay did not introduce its call")

// Opening says which call a new socket belongs to.
type Opening struct {
	CallID     domain.CallID
	ProviderID string
	AccountSID string
}

// Introduce waits for the first message on a socket.
func Introduce(ctx context.Context, connection socket.Socket) (Opening, error) {
	ctx, cancel := context.WithTimeout(ctx, constants.RelaySetupTimeout)
	defer cancel()
	data, err := connection.Read(ctx)
	if err != nil {
		return Opening{}, fmt.Errorf("%w: %w", ErrNoSetup, err)
	}
	message, err := relay.Decode(data)
	if err != nil {
		return Opening{}, fmt.Errorf("%w: %w", ErrNoSetup, err)
	}
	setup, ok := message.(relay.Setup)
	if !ok {
		return Opening{}, ErrNoSetup
	}
	return Opening{
		CallID:     domain.CallID(setup.CustomParameters[constants.RelayParameterCallID]),
		ProviderID: setup.CallSID,
		AccountSID: setup.AccountSID,
	}, nil
}

// Leave asks Twilio to take the call back. That ends it, unless the family is to
// be connected.
func Leave(ctx context.Context, connection socket.Socket, toFamily bool) error {
	ctx, cancel := context.WithTimeout(ctx, constants.RelayWriteTimeout)
	defer cancel()
	handoff := ""
	if toFamily {
		handoff = constants.RelayHandoffFamily
	}
	return socket.WriteJSON(ctx, connection, relay.NewEnd(handoff))
}
