# Progress

Newest first. Dates are in 2026 unless shown.

## Push 6: a living street, and searches that survive

- [x] Walter's street moves behind the start page, reacts to clicks and can be paused
- [x] A search for a real person goes on after the server restarts, and the neighbors are
      called back once

What works: a test stops the real server during a search, starts another on the same
database, and sees the page connect again, the neighbors called back in order, and nobody
called a third time.

Left for later: one server looks after one community.

## Push 5: ready to go online

- [x] A call survives a lost connection, and one the server has forgotten ends with an
      apology instead of silence
- [x] Free hosting is described in [render.yaml](../render.yaml), with the steps in
      [deploy.md](deploy.md)
- [x] The site sends a strict content policy, and the browser tests run with it
- [x] Visitors behind the same hosting company are told apart, so judges do not use up
      each other's limit
- [ ] Really online, checked with the list in [deploy.md](deploy.md)
- [ ] Video and submission

Checked with 60 drills at once, which is 240 simulated calls: Walter was found and his
family connected in all of them, no event was lost and the race detector found nothing.

## Push 4: the full feature set

- [x] The finder hears how to stay calm with the person, in words from the family
- [x] Searchers look first where the person often goes, until somebody reports a sighting
- [x] Callers are answered in English, Spanish or Hindi
- [x] The finder is connected with the family. The agent leaves the call first
- [x] Neighbors join with recorded consent, from their own phone, and leave by phone or by
      telling the agent
- [x] A registered family starts a real search with a passphrase. Neighbors are called
      closest first, and hear when it is over
- [x] A finished drill can be replayed, and a recorded one works without the server

What works: tests play each of these through the real server, with stand-ins for Twilio
and the AI model.

What is not proven yet: all of it on a real phone. The Spanish and Hindi sentences should
be read by a native speaker before anybody is called with them.

Left for later: a real search does not survive a server restart (done in push 6), and one
server looks after one community.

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

- The page that replays a finished drill (done in push 4).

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

- Reconnecting a call whose connection drops (done in push 5).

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

