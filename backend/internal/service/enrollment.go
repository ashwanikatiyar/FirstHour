package service

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ashwanikatiyar/FirstHour/backend/internal/constants"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/domain"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/event"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/apperror"
	"github.com/ashwanikatiyar/FirstHour/backend/internal/shared/id"
)

// NeighborStore keeps everybody who agreed to be called.
type NeighborStore interface {
	// SaveNeighbor adds somebody. If their phone is on the list already, it
	// replaces what is known about them.
	SaveNeighbor(ctx context.Context, neighbor domain.Neighbor) error
	Neighbors(ctx context.Context) ([]domain.Neighbor, error)
	NeighborByPhone(ctx context.Context, phone domain.PhoneNumber) (domain.Neighbor, bool, error)
	// DeleteNeighbor returns false if they were not on the list.
	DeleteNeighbor(ctx context.Context, id domain.NeighborID) (bool, error)
}

// SignUpStore keeps sign-ups until they are confirmed by phone.
type SignUpStore interface {
	SaveSignUp(ctx context.Context, signUp domain.SignUp) error
	SignUps(ctx context.Context) ([]domain.SignUp, error)
	DeleteSignUp(ctx context.Context, code string) error
}

// SignUpOutcome is what entering a code on the phone led to.
type SignUpOutcome string

// Possible outcomes.
const (
	SignUpNone         SignUpOutcome = ""              // the code is about something else
	SignUpDone         SignUpOutcome = "done"          // they are on the list
	SignUpLeft         SignUpOutcome = "left"          // they are off the list
	SignUpHiddenNumber SignUpOutcome = "hidden_number" // the phone did not say which number it has
)

// EnrollmentService lets neighbors join and leave. A number only gets onto the
// list by a call from that very phone, so nobody can sign up somebody else on a
// web page.
type EnrollmentService struct {
	log       *slog.Logger
	community domain.Community
	consent   string // the version neighbors must agree to
	neighbors NeighborStore
	signUps   SignUpStore

	creating sync.Mutex // two sign-ups must never get the same code
}

// NewEnrollmentService builds the service for one community.
func NewEnrollmentService(log *slog.Logger, community domain.Community, consent string, neighbors NeighborStore, signUps SignUpStore) *EnrollmentService {
	return &EnrollmentService{log: log, community: community, consent: consent, neighbors: neighbors, signUps: signUps}
}

// Community returns the community that people can join.
func (s *EnrollmentService) Community() domain.Community { return s.community }

// Begin checks what somebody chose and gives them a code to call with.
func (s *EnrollmentService) Begin(ctx context.Context, signUp domain.SignUp) (domain.SignUp, error) {
	if err := s.check(signUp); err != nil {
		return domain.SignUp{}, err
	}
	s.creating.Lock()
	defer s.creating.Unlock()

	now := time.Now()
	waiting, err := s.signUps.SignUps(ctx)
	if err != nil {
		return domain.SignUp{}, fmt.Errorf("list sign-ups: %w", err)
	}
	used := make(map[string]bool, len(waiting))
	for _, other := range waiting {
		if now.Before(other.OpenUntil) {
			used[other.Code] = true
		} else if err := s.signUps.DeleteSignUp(ctx, other.Code); err != nil {
			return domain.SignUp{}, fmt.Errorf("delete old sign-up: %w", err)
		}
	}
	if len(used) >= constants.SignUpMost {
		return domain.SignUp{}, apperror.New(apperror.CodeUnavailable, "Many people are signing up right now. Please try again in a few minutes.")
	}
	signUp.Code, err = unusedCode(constants.SignUpFirstCode, constants.SignUpCodes, used)
	if err != nil {
		return domain.SignUp{}, err
	}
	signUp.Consent.At, signUp.OpenUntil = now, now.Add(constants.SignUpOpenFor)
	if err := s.signUps.SaveSignUp(ctx, signUp); err != nil {
		return domain.SignUp{}, fmt.Errorf("save sign-up: %w", err)
	}
	return signUp, nil
}

func (s *EnrollmentService) check(signUp domain.SignUp) error {
	var fields []apperror.Field
	if _, known := s.community.Place(signUp.Near); !known {
		fields = append(fields, apperror.Field{Name: "near", Reason: "choose one of the places"})
	}
	if _, known := domain.ParseLanguage(string(signUp.Language)); !known {
		fields = append(fields, apperror.Field{Name: "language", Reason: "choose one of the languages"})
	}
	if signUp.Consent.Version != s.consent {
		fields = append(fields, apperror.Field{Name: "agreed_to", Reason: "read and accept the current text"})
	}
	if len(fields) > 0 {
		return apperror.Invalid("You could not be signed up.", fields...)
	}
	return nil
}

// Enter handles a code that somebody typed on their phone. It returns SignUpNone
// if the code is not about joining or leaving.
func (s *EnrollmentService) Enter(ctx context.Context, code string, from domain.PhoneNumber) (SignUpOutcome, error) {
	if code == constants.LeaveCode {
		return s.leave(ctx, from)
	}
	waiting, err := s.signUps.SignUps(ctx)
	if err != nil {
		return SignUpNone, fmt.Errorf("list sign-ups: %w", err)
	}
	for _, signUp := range waiting {
		if signUp.Code == code && time.Now().Before(signUp.OpenUntil) {
			return s.confirm(ctx, signUp, from)
		}
	}
	return SignUpNone, nil
}

func (s *EnrollmentService) confirm(ctx context.Context, signUp domain.SignUp, from domain.PhoneNumber) (SignUpOutcome, error) {
	if !from.IsSet() {
		return SignUpHiddenNumber, nil
	}
	neighbor := domain.Neighbor{
		ID: domain.NeighborID(id.New(constants.IDPrefixNeighbor)), Phone: from,
		Language: signUp.Language, Near: signUp.Near, Consent: signUp.Consent,
	}
	if err := s.neighbors.SaveNeighbor(ctx, neighbor); err != nil {
		return SignUpNone, fmt.Errorf("save neighbor: %w", err)
	}
	if err := s.signUps.DeleteSignUp(ctx, signUp.Code); err != nil {
		return SignUpNone, fmt.Errorf("delete sign-up: %w", err)
	}
	s.log.InfoContext(ctx, "a neighbor joined", slog.String("consent", signUp.Consent.Version))
	return SignUpDone, nil
}

func (s *EnrollmentService) leave(ctx context.Context, from domain.PhoneNumber) (SignUpOutcome, error) {
	if !from.IsSet() {
		return SignUpHiddenNumber, nil
	}
	neighbor, known, err := s.neighbors.NeighborByPhone(ctx, from)
	if err != nil {
		return SignUpNone, fmt.Errorf("find neighbor: %w", err)
	}
	if known {
		if _, err := s.neighbors.DeleteNeighbor(ctx, neighbor.ID); err != nil {
			return SignUpNone, fmt.Errorf("delete neighbor: %w", err)
		}
		s.log.InfoContext(ctx, "a neighbor left")
	}
	return SignUpLeft, nil // the same answer either way, because the wish is fulfilled
}

var _ Directory = (*EnrollmentService)(nil)

// Callee finds somebody on the list by their number.
func (s *EnrollmentService) Callee(ctx context.Context, phone domain.PhoneNumber) (domain.Callee, bool, error) {
	neighbor, known, err := s.neighbors.NeighborByPhone(ctx, phone)
	if err != nil || !known {
		return domain.Callee{}, false, err
	}
	return s.community.Callees([]domain.Neighbor{neighbor}, domain.Point{})[0], true, nil
}

// Handle takes a neighbor off the list who asked for it during a call.
func (s *EnrollmentService) Handle(ctx context.Context, e event.Event) error {
	left, ok := e.Payload.(event.NeighborLeft)
	if !ok {
		return nil
	}
	if _, err := s.neighbors.DeleteNeighbor(ctx, left.Neighbor); err != nil {
		return fmt.Errorf("delete neighbor: %w", err)
	}
	s.log.InfoContext(ctx, "a neighbor left during a call")
	return nil
}
