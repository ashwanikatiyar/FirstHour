# Two-phone test

This is the go or no-go test, due January 10, 2027. It answers the one question
no simulation can: does a redirect in the middle of a real call sound natural?

## Before the first call

1. **Twilio account.** Upgrade it with the hackathon code. Keep **auto-recharge
   off**, so the account stops when its credit is gone instead of charging a card.
2. **Conversation Relay.** Accept the "Predictive and Generative AI/ML Features
   Addendum" in the console, under Voice settings. Calls fail without it.
3. **Number.** Get one US number with voice.
4. **AI model.** Create a key at Nebius Token Factory. Set `AI_API_KEY` and
   `AI_MODEL`, then run `make aicheck` for two or three models. Choose the fastest
   one that understands every sentence. For a model that reasons first, try
   `AI_REASONING_EFFORT=low`.

   Without Nebius, Groq's free plan works too. Set
   `AI_BASE_URL=https://api.groq.com/openai/v1`, and compare models slowly enough for its
   limits: `make aicheck MODEL=openai/gpt-oss-20b PAUSE=12s`.
5. **Settings.** Copy `.env.example` to `.env` and fill in the Twilio and AI parts.
   A database is optional for this test.

## Start

```sh
# Terminal 1: a free public address for this computer, with no account needed
cloudflared tunnel --url http://localhost:8080

# Put the https address it prints into PUBLIC_URL in .env, then in terminal 2
make run

# Terminal 3: the website, at http://localhost:3000
make web
```

In the Twilio console, open the number and set both of these to `HTTP POST`:

| Setting | Address |
| --- | --- |
| A call comes in | `<PUBLIC_URL>/twilio/voice/inbound` |
| Call status changes | `<PUBLIC_URL>/twilio/voice/status` |

## The test

Open the website and choose **Use two phones**. Both phones enter the code it shows,
and the page shows what happens on both calls.

1. Phone B calls, enters the code, and says "I haven't seen him, but I'm near the library and I can
   look around." The agent should ask B to start at the library.
2. Phone A calls, enters the code, and says "I saw a man in a blue cardigan at the park gate about
   three minutes ago."
3. While A is talking, B keeps talking about something else.
4. B should be sent to the park gate, after finishing the sentence.
5. B says "I see him, he's on a bench." A should be thanked, on their own call, and B hears
   how to stay with Walter.
6. If `CALL_FAMILY` holds a third phone, it rings now. Its owner presses a key and talks to
   B. The agent has left that call.

To have the agent call the second phone instead, put its number in `CALL_NEIGHBORS`
and let phone A wait when it is asked for a code. Only use a number whose owner
agreed.

Try these once each as well:

- A reports the sighting in Spanish or Hindi. The agent should answer in that language and
  still send B in English. If English callers are understood worse than with
  `CALL_LANGUAGE=en-US`, use that setting for the demo.
- Switch the tunnel's network off for three seconds during a call. The conversation should
  go on.

Do this 10 times. Write down for each try: how many seconds passed from the end of
A's sentence until B heard the news, and whether anyone was cut off. Ask somebody
who does not know the project whether it sounded natural.

**Go** if B hears it within 5 seconds in at least 8 of 10 tries and the listener
calls it natural.

## Cost

One try uses about 4 call minutes, because each phone counts. A family phone adds 1 or 2. `CALL_DAILY_MINUTES`
and `CALL_TOTAL_MINUTES` stop calls before the free minutes run out. Each call sets
aside 5 minutes while it lasts, so a limit below 10 allows only one phone at a
time. For 10 tries in one day, set both to 55 and check the credit first.
`CALLS_ENABLED=false` stops everything.

## If something goes wrong

| What happens | Look at |
| --- | --- |
| The caller hears "technical problem" | The terminal. A code from Twilio is explained in its error list |
| Every request is refused with 403 | `PUBLIC_URL` must match the address in the console exactly, and the token must belong to the same account |
| "The demo line is resting" | The minute limits, or `CALLS_ENABLED` |
| The agent never answers what is said | `make aicheck` |
