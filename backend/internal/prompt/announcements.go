package prompt

import "github.com/ashwanikatiyar/FirstHour/backend/internal/domain"

// Announcements are read by the phone company's own voice, before the agent
// joins a call or when it cannot.
const (
	// AskCode greets a caller and asks which drill they are in.
	AskCode = "Welcome to FirstHour. If you have a four digit code, enter it now. If not, please wait. You can speak English, Spanish or Hindi."
	// WrongCode asks again.
	WrongCode = "I don't know that code. Please check it and enter the four digits again, or wait to start your own drill."
	// Closed is for callers when no calls are taken.
	Closed = "Thank you for calling FirstHour. The demo line is resting right now. If someone is missing or in danger, please hang up and call 911."
	// Broken is for callers when the agent cannot go on.
	Broken = "I'm sorry, FirstHour has a technical problem and has to go. If someone is in danger, please call 911."
	// SignedUp, SignedOut and NumberHidden answer neighbors who join or leave.
	SignedUp     = "Thank you. You are now a FirstHour neighbor. We will only call this phone when somebody from your community is missing. To stop, call this number and enter zero, zero, zero, zero. Goodbye."
	SignedOut    = "This phone is not on our list any more, so we will not call it. Thank you for your help. Goodbye."
	NumberHidden = "Your phone hides its number, so we cannot do that. Please turn off the hiding, then call again and enter the same code. Goodbye."
	// FamilyMissed is for a finder whose call to the family did not work.
	FamilyMissed = "The family did not answer. Please stay close if you can, and call 911 if anyone needs help. Thank you for everything you did."
)

// FamilyGreeting is the first thing a relative hears. They press a key to be
// connected, so that voicemail is never put through.
func FamilyGreeting(search domain.Search) string {
	greeting := "Hello, this is FirstHour, an AI assistant. "
	if search.IsDrill {
		greeting += "This is only a practice drill. "
	}
	return greeting + "A neighbor is with " + search.Subject.Name + " right now. Press any key to talk to them."
}
