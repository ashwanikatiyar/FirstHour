package prompt

// Announcements are read by the phone company's own voice, before the agent
// joins a call or when it cannot.
const (
	// AskCode greets a caller and asks which drill they are in.
	AskCode = "Welcome to FirstHour. If you have a drill code, enter its four digits now. If not, please wait. You can speak English, Spanish or Hindi."
	// WrongCode asks again.
	WrongCode = "I don't know that code. Please check it and enter the four digits again, or wait to start your own drill."
	// Closed is for callers when no calls are taken.
	Closed = "Thank you for calling FirstHour. The demo line is resting right now. If someone is missing or in danger, please hang up and call 911."
	// Broken is for callers when the agent cannot go on.
	Broken = "I'm sorry, FirstHour has a technical problem and has to go. If someone is in danger, please call 911."
)
