package session

import "github.com/ashwanikatiyar/FirstHour/backend/internal/domain"

// Signal is something the phone line reports about a call.
type Signal interface{ message() }

// message is anything that can arrive in a session's mailbox.
type message interface{ message() }

type (
	// CallerStartedSpeaking means the caller is talking. It may be repeated
	// during a long sentence, which shows that the line is still working.
	CallerStartedSpeaking struct{}

	// CallerFinishedTurn means the caller stopped and this is what they said.
	CallerFinishedTurn struct {
		Text string
		// Language is the tag of the language that was heard, if known.
		Language string
		// Translation is the same in English. Only simulated people have one.
		Translation string
	}

	// CallerWentQuiet means a sound from the caller led to no words, such as a
	// cough or a passing car.
	CallerWentQuiet struct{}

	// CallerInterrupted means the caller talked over the agent. Heard is the
	// part of the agent's words that was said before that.
	CallerInterrupted struct{ Heard string }

	// AgentStartedSpeaking means the agent's voice began to play.
	AgentStartedSpeaking struct{}

	// AgentFinishedSpeaking means the agent's words were said to the end.
	AgentFinishedSpeaking struct{}

	// HungUp means the call is over.
	HungUp struct{}
)

type (
	deliverRedirect struct{ redirect domain.Redirect }

	// searchOver means the family has ended the search.
	searchOver struct{}

	understood struct {
		turn   int
		result Understanding
		err    error
	}
)

func (CallerStartedSpeaking) message() {}
func (CallerFinishedTurn) message()    {}
func (CallerInterrupted) message()     {}
func (CallerWentQuiet) message()       {}
func (AgentStartedSpeaking) message()  {}
func (AgentFinishedSpeaking) message() {}
func (HungUp) message()                {}
func (deliverRedirect) message()       {}
func (searchOver) message()            {}
func (understood) message()            {}
