# Progress

Newest first. Dates are in 2026 unless shown.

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

- Everyone who calls within 15 minutes joins the same drill. Push 3 adds a code, so
  that judges do not share one.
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

