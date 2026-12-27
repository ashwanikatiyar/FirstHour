package prompt

// ConsentVersion names the text below. Change it whenever the text changes, so
// that it stays known what each neighbor agreed to.
const ConsentVersion = "2027-01"

// Consent is what a neighbor accepts before they can be called. US rules ask for
// this in writing for calls with an artificial voice.
func Consent(community string) string {
	return "I agree that FirstHour may call the phone I confirm with, using an AI voice, when somebody from " + community +
		" is missing. Calls are only about finding that person, and are not recorded. I am not required to agree to this in order to" +
		" get anything else. I can stop at any time: by telling the agent to stop calling me, or by calling the same number and entering 0000."
}
