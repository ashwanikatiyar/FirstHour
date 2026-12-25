# Progress

Newest first. Dates are in 2026 unless shown.

## Review after push 3

- [x] One phone counts as one person, so nobody can confirm their own report by
      calling twice or hiding their number
- [x] A witness who answers questions updates their report, and nobody is sent twice
- [x] Finished calls are forgotten, nobody is dialed while the server stops, and every
      address has a limit per visitor
- [x] The page sums up a finished drill, and the greeting no longer fills the screen
- [x] CI looks for known vulnerabilities

Checked with 60 drills at once, which is 240 simulated calls: all of them ended with
Walter found, no event was lost and the race detector found nothing.

## Push 3: the drill page

- [x] API to start a drill, with a four-digit code for each, so that nobody shares one
- [x] Live feed of a drill, for whoever holds its link
- [x] Simulated searchers who react to what a real caller reports
- [x] Website: start page, calls with a wire between two that affect each other, and
      a 3D map
- [x] Checks during calls: a searcher who finds nobody withdraws the report, a caller
      who was wrong cannot send anyone alone, and a witness who was right is thanked

What works: a browser test opens the real site against the real server, starts a
drill and sees the news wait for Daniel, reach him, and Walter found.

What is not proven yet: the street map and its 3D buildings were built from the
published style, but the place where this was written cannot load map tiles. Real
calls are still unproven, as in push 2.

Left for later:

- The page that replays a finished drill is part of push 4. Until then, a link shows
  the whole story again for 30 minutes.

## Push 2: real calls

- [x] Conversation Relay socket, and the order in which its messages really arrive
- [x] Signature checks on every Twilio request, including the socket
- [x] Incoming calls, and calls to neighbors who agreed
- [x] Minute limits per call, per day and in total, and an off switch
- [x] Silent callers are asked once, then the call ends
- [x] AI model adapter, with every fact checked in code, and `make aicheck`
- [x] Postgres: migrations, call minutes and the record of each search

What works: a test starts the real server, opens two phone lines to it the way
Twilio does, and a sighting on one line redirects the other. Only Twilio and the AI
model are replaced by stand-ins.

What is not proven yet: a call on a real phone, and any real AI model. That is the
[two-phone test](two-phone-test.md). Twilio does not document the exact form of its
"tokens played" messages, so that is the first thing to watch.

Left for later:

- If the relay connection drops, the caller hears an apology and the call ends.
  Reconnecting is part of the call polish in push 5.

## Push 1: the core idea with simulated calls

- [x] Project setup and CI
- [x] Config, constants, logger and errors
- [x] Domain and sighting scoring
- [x] Event bus
- [x] Call sessions
- [x] Simulator with a cross-call redirect

What works: `make simulate` plays a search in which a sighting on one simulated
call redirects a searcher on another, without cutting anyone off.

What is not proven yet: how a redirect sounds on a real phone. The calls and the
AI answers are simulated.

