# FirstHour architecture

Last updated December 25, 2026

FirstHour is a phone agent that calls opted-in neighbors in parallel to find a missing person with dementia, and lets a sighting on one live call redirect another. The backend is a layered Go service, the frontend is a layered Next.js app, and everything runs on free tiers.

## Scope of version 1

The entry stands on one behavior: **one call changes another while both are live**. Everything else is built after that works.

| Order | Feature | Built when |
| --- | --- | --- |
| 1 | A sighting on one call redirects a searcher on another | First |
| 2 | Sighting checks, so a prank or conflicting report cannot redirect anyone | After 1 works on real phones |
| 3 | Live 3D map and a judge drill page | With 2 |
| 4 | Family member joined to the finder’s call, with calm coaching for the finder | After 3 |
| 5 | Each neighbor served in their own language | After 4 |
| 6 | Known places checked first | After 5 |

Left out on purpose: any police or 911 connection (Twilio [does not permit it on normal numbers](https://support.twilio.com/hc/en-us/articles/223180528-What-kind-of-phone-calls-can-t-be-made-using-Twilio)), tracking neighbors’ phones, calls to people who have not opted in, SMS, call recording, and the QR pass and visitor modes from the campus idea.

## Key decisions

Layered architecture is the right base. Three additions make it fit live phone calls, and two limits keep it from getting heavy.

| Decision | Choice | Why |
| --- | --- | --- |
| Overall shape | Layered, one deployable Go service (a modular monolith) | Clean boundaries without the cost and latency of microservices |
| Coupling | Services depend on interfaces, never on Twilio, the AI provider or Postgres directly | Any provider can be swapped, and the whole system runs with fakes |
| Live calls | A session layer beside the request layers, with one goroutine owning each call | A call lasts minutes and is not a request and a response |
| Talk between calls | An event bus, never one call touching another | Calls stay independent, and the bus can move to Redis later |
| Who decides | The AI turns speech into structured facts, and plain Go code decides who is redirected | Decisions are testable, explainable and hard to trick |
| DTOs | Every boundary has its own types: HTTP, WebSocket, Twilio, AI and database rows | Inside the core, one domain model is used, because copying it between services only adds mapping bugs |
| Constants | Fixed values in `constants`, settings that vary by environment in `config` | Mixing the two is how secrets and limits end up hardcoded |
| Frontend | Yes, needed | Judges need a page to start a drill and watch the map change |

## System overview

One Go service sits between Twilio, the browser and three replaceable providers.

```mermaid
flowchart TB
  phones[Phones: family, neighbors, judges] <--> relay[Twilio Conversation Relay]
  browser[Browser: judges, family, enrollment] <--> web[Next.js frontend]
  subgraph go[Go service]
    twilioH[Twilio handlers] <--> sessions[Call sessions<br/>one goroutine per live call]
    restH[REST handlers] --> services[Services<br/>Go rules make decisions]
    sessions <--> bus((Event bus))
    services <--> bus
    bus --> live[Live map socket]
    sessions --> ports[Interfaces]
    services --> ports
    ports --> tel[Telephony adapter]
    ports --> ai[AI adapter]
    ports --> repo[Repositories]
  end
  relay <--> twilioH
  web <--> restH
  live --> web
  tel --> twilio[Twilio Voice API]
  ai --> model[AI model]
  repo --> pg[(Postgres)]
```

Phones: family, neighbors, judges\
Browser: judges, family, enrollment\
Twilio Conversation Relay · speech to text, text to speech, turn-taking\
Next.js frontend · static pages, live 3D map\
Go service\
Twilio handlers · webhooks and relay socket\
Live map socket · pushes events to pages\
REST handlers · routes, validation, DTOs\
Call sessions · one goroutine per live call · own mailbox, no shared state · picks a safe time to speak\
Event bus · sighting accepted · redirect ordered · person found\
Services · search, sighting, redirect, · enrollment, drill · Go rules make decisions\
Interfaces: the core knows these, never a provider\
Telephony adapter · real, or simulated calls\
AI adapter · speech to structured facts\
Repositories · all SQL lives here\
Twilio Voice API · places outbound calls\
AI model · Nebius by default\
Postgres · Neon free plan

A session never holds a reference to another session. It publishes what it heard, the services decide, and the chosen session receives a message in its own mailbox.

## Backend layers

Dependencies point inward: routes know handlers, handlers know services, services know the domain and interfaces. Nothing in the core imports Twilio, SQL or HTTP.

| Layer | Package | Does | Must not |
| --- | --- | --- | --- |
| Entry point | `cmd/server` | Starts the app and handles shutdown | Hold any logic |
| Wiring | `internal/app` | Builds every object and passes its dependencies in | Make decisions |
| Route | `internal/route` | Maps paths to handlers and middleware | Read a request body |
| Middleware | `internal/middleware` | Request IDs, logging, recovery, rate limits, Twilio signature checks | Call services |
| Handler | `internal/handler` | Decodes a DTO, validates it, calls one service, encodes a DTO | Contain business rules or SQL |
| Service | `internal/service` | Runs a use case and defines the interfaces it needs | Import a provider SDK |
| Session | `internal/session` | Owns one live call: its state, mailbox and speaking turns | Touch another session |
| Domain | `internal/domain` | Entities and pure rules, such as sighting scoring | Import any other project package |
| Repository | `internal/repository/postgres` | All SQL, and row to domain mapping | Contain business rules |
| Integration | `internal/integration` | Twilio, AI provider and simulator adapters | Leak provider types outward |
| DTO and mapper | `internal/dto`, `internal/mapper` | Boundary types, and conversion to and from the domain | Hold behavior |

Interfaces live in the package that uses them, which is standard Go practice and keeps the arrows pointing inward. A test fails the build if a layer imports something it must not.

### Folder structure

```text
firsthour/
  backend/
    cmd/server/main.go
    internal/
      app/            wiring, server start and graceful shutdown
      config/         typed settings read from the environment
      constants/      routes, headers, event names, limits, timeouts
      domain/         search, sighting, neighbor, call, scoring rules
      dto/
        request/      HTTP bodies coming in
        response/     HTTP bodies going out
        event/        live map messages
        relay/        Conversation Relay messages
      mapper/         dto to domain, domain to dto
      route/          route tables, grouped by area
      middleware/
      handler/        api, twilio, relay, live
      service/        search, sighting, redirect, enrollment, drill
      session/        call session, registry, speaking turns
      event/          bus interface and in-memory bus
      repository/
        postgres/     queries, row types, transactions
        memory/       in-memory version for tests and simulation
      integration/
        telephony/    twilio and simulator
        ai/           any model with the OpenAI chat format, and a scripted fake
      prompt/         agent wording and prompt templates
      drill/          the practice search
      evaluation/     sentences that measure an AI model
      engine/         connects calls, events and services
      simulation/     simulated people, on their own or in a live drill
      shared/         logger, apperror, httpx, validate, id, phone, secure
    migrations/
    test/             end-to-end tests and recorded relay messages
  frontend/
  docs/
  .env.example
  Makefile
```

`shared` holds small packages named for what they do. There is no general `utils` package, because those collect unrelated code and create coupling.

## How one call changes another

The redirect is an event that travels from one call session to another through two services.

```mermaid
sequenceDiagram
  participant B as Baker's call
  participant S as Sighting service
  participant R as Redirect service
  participant D as Searcher's call
  B->>S: 1 speech becomes facts
  S->>S: 2 score it in Go code
  S->>R: 3 sighting accepted
  R->>R: 4 pick the nearest active searcher
  R->>D: 5 redirect ordered
  D->>D: 6 wait for a pause, then speak
  D->>S: 7 seen him, or not here
  S->>R: 8 confirmed: send others
```

Baker's call · call session\
Sightings · service\
Redirects · service\
Searcher's call · call session\
1 speech becomes facts\
2 score it in Go code\
3 sighting accepted\
4 pick the nearest · active searcher\
5 redirect ordered\
6 wait for a pause, · then speak\
7 seen him, or not here\
8 confirmed: send others

Step 6 decides whether the call feels natural, so it has its own rules:

1. The session tracks who is talking, using Twilio’s [speaker events and turn state](https://www.twilio.com/docs/voice/conversationrelay/conversationrelay-noun).
2. If the caller is speaking, the redirect waits for the end of their turn.
3. If the agent is speaking, the redirect goes out at the next sentence break. An urgent one replaces the current sentence, which Twilio supports by marking speech [`preemptible`](https://www.twilio.com/docs/voice/conversationrelay/websocket-messages).
4. It opens with a short cue such as “One moment, I have news”, then gives one instruction.
5. A newer redirect replaces an older one still waiting. A redirect that waits longer than its limit is checked again before it is spoken.
6. If the call has ended, the searcher is called back instead.

### Timing targets

These are goals to measure in the two-phone test, not results.

| Step | Target |
| --- | --- |
| End of the baker’s sentence to structured facts | 1.5 seconds |
| Scoring, choosing and publishing | 50 milliseconds |
| Redirect ordered to first spoken word, when nobody is talking | 1 second |
| Whole path, end of sentence to redirect heard | 5 seconds at most |

The map and the database never sit on this path. The state of a live search is kept in memory. The journal service listens to the same events and writes them to Postgres, so a slow or sleeping database delays nobody.

### When something fails

| Failure | Response |
| --- | --- |
| Relay connection drops | Now: an apology, and the call ends. Planned: Twilio reconnects and replays recent messages; the session reloads its state from the registry |
| AI is slow or down | After a timeout, the agent asks one fixed question and keeps the call going |
| Server restarts | Now: live calls end properly, and minutes and records are kept. Planned: active searches are restored from the database and searchers are called back |
| Caller goes silent | The session runs its own timer, asks once if they are there, then ends politely |

## API and message contracts

The public API is versioned under `/api/v1`, and every body is a named DTO.

| Method and path | Purpose | Request DTO | Response DTO |
| --- | --- | --- | --- |
| `POST /api/v1/drills` | Start a practice search, with everyone, only helpers or nobody simulated | `CreateDrill` | `Drill` with a code and a view token |
| `GET /api/v1/phone` | The number to call, and whether calls are taken | None | `Phone` |
| `POST /api/v1/searches` | Start a real search | `CreateSearchRequest` | `SearchResponse` |
| `GET /api/v1/searches/{id}` | Current state for the map | None | `SearchResponse` |
| `GET /api/v1/searches/{id}/events` | Timeline, in pages | Cursor and limit | `EventPageResponse` |
| `POST /api/v1/searches/{id}/close` | End a search | `CloseSearchRequest` | `SearchResponse` |
| `POST /api/v1/neighbors` | Opt in, with recorded consent | `EnrollNeighborRequest` | `NeighborResponse` |
| `DELETE /api/v1/neighbors/me` | Opt out and delete data | None | No content |
| `GET /ws/v1/searches/{id}` | Everything that happened in a drill, then everything new | `Watch`, with the view token | `Envelope` messages |
| `POST /twilio/voice/code` | Connect a caller to the drill whose code they entered | Twilio form | TwiML |
| `POST /twilio/voice/inbound` | Answer an incoming call | Twilio form | TwiML |
| `POST /twilio/voice/relay-ended` | Next step after the agent leaves a call | Twilio form | TwiML |
| `POST /twilio/voice/status` | Call status changes | Twilio form | No content |
| `GET /twilio/relay` | Conversation Relay socket | Relay messages | Relay messages |
| `GET /healthz`, `GET /readyz` | Process alive; dependencies ready | None | `HealthResponse` |

A judge can start from the page or just dial. The page shows a short drill code to enter on the keypad, which links the call to that map. A call without a code starts its own drill. The routes for real searches, neighbors and the timeline arrive with push 4.

Every error has one shape, so the frontend handles errors in one place:

```json
{
  "error": {
    "code": "SEARCH_NOT_FOUND",
    "message": "This search does not exist or has ended.",
    "request_id": "req_01JG...",
    "fields": []
  }
}
```

Live map messages share one envelope, with a version and a sequence number so a page can spot a gap and reload:

```json
{
  "version": 1,
  "sequence": 42,
  "type": "redirect.spoken",
  "search_id": "srch_01JG...",
  "occurred_at": "2027-01-08T18:22:05Z",
  "payload": {}
}
```

Event types: `search.started`, `call.started`, `call.ended`, `voice.changed`, `line.spoken`, `searcher.available`, `sighting.reported`, `sighting.scored`, `redirect.ordered`, `redirect.spoken`, `redirect.undelivered`, `place.empty`, `sighting.not_found`, `person.found`, `family.joined`, `search.closed`.

## Data model

Postgres holds nine tables, and a search is the parent of everything that happens during it. `searches`, `calls`, `sightings`, `search_events` and `call_usage` exist now. The other four arrive with enrollment in push 4.

| Table | Holds | Key fields |
| --- | --- | --- |
| `organizations` | A care home or campus | name, center point, time zone |
| `profiles` | A person who may go missing, registered in advance | organization, description, calming tips, family contact, passphrase hash |
| `known_places` | Places that person tends to go | profile, label, point, priority |
| `neighbors` | People who opted in | encrypted phone, phone lookup hash, language, home point, consent time and text version |
| `searches` | One search or drill | profile, status, last seen point and time, is drill |
| `calls` | One phone call in a search | search, neighbor, role, status, language, start and end |
| `sightings` | One reported sighting | search, call, point, seen at, direction, clothing match, score, status |
| `search_events` | Append-only timeline used by the map and replay | search, sequence, type, payload |

- `call_usage` holds the minutes set aside for, or used by, each call. It outlives the search, because the total limit counts every call ever made.
- IDs are sortable and prefixed, such as `srch_` and `call_`, so a log line is readable on its own.
- Migrations are plain numbered SQL files, applied by a separate command and never automatically by a running server.
- Drills and real searches share tables but are separated by `is_drill`, and a drill can never dial an enrolled neighbor.

### Sighting score

The score is plain arithmetic in the domain layer, so anyone can see why a report was trusted.

| Signal | Effect |
| --- | --- |
| Clothing or appearance matches | Raises it |
| Reachable on foot since the last trusted point | Raises it; if impossible, the report is rejected |
| Seen recently, with a direction | Raises it |
| Second independent caller agrees | Raises it strongly |
| Caller unsure, or details contradict | Lowers it |

A low score is stored but moves nobody. A medium score sends one searcher to check. Only a confirmed sighting moves everyone.

## Config, constants, logs and errors

No literal value that could change or repeat appears inside a handler, service or repository.

| Kind of value | Lives in | Examples |
| --- | --- | --- |
| Secrets | Environment only, never in git | Twilio auth token, AI key, database URL, encryption key |
| Settings that vary by environment | `config`, typed and checked at startup | Port, public URL, AI model, allowed origins, call budget, log level |
| Fixed values | `constants`, one file per topic | Route paths, header names, event names, page sizes, socket limits |
| Business thresholds | `config`, with a default in `constants` | Score cutoffs, walking speed, searchers per sighting |
| Agent wording | `prompt`, versioned files | Opening line, redirect cue, coaching text |

The server refuses to start if a required setting is missing or invalid, and the message names the setting but never prints its value.

**Logging.** One structured logger, built on Go’s `log/slog`, is passed in at startup. Every line carries `request_id`, and `search_id` and `call_id` where they apply. Phone numbers are masked to the last two digits, and transcripts are never logged.

**Errors.** Services return typed errors with a code. One function maps a code to an HTTP status, so handlers never pick status numbers themselves. Unexpected errors are logged in full and shown to the user as a generic message.

**Shared packages.** Each does one job: `logger`, `apperror`, `httpx` for encoding and decoding, `validate` for request bodies, `id`, `phone` for formatting and masking, and `secure` for encryption and signing.

## Security, privacy and safety

The worst misuse is someone pretending a person is missing in order to find them, so the design starts there.

| Threat | Control |
| --- | --- |
| Stalker starts a search for someone | A real search needs a profile registered in advance and a family passphrase. Caller ID alone is never accepted, because it can be faked |
| Caller tries to learn where the person is | Neighbors hear only the place they should check. Only the verified family contact hears sightings |
| One caller confirms their own false report | A phone counts as one person, however often it calls. It is recognized by a keyed alias that lives in memory only, and callers who hide their number count as one person together |
| Caller tricks the AI with instructions | Speech is treated as data. The AI can only fill a fixed set of fields, and Go code decides what happens |
| Fake Twilio requests | Signature checked on every webhook and on the [relay socket handshake](https://www.twilio.com/docs/voice/conversationrelay/onboarding) |
| Someone runs up the phone bill | Dialing only to opted-in numbers, a limit per call, a daily minute budget and an off switch |
| Stolen database | Phone numbers encrypted, with a separate keyed hash for lookup |
| Open map link | View tokens are signed, expire, and cover one search only |

### Rules the agent always follows

1. It says it is an AI in its first sentence.
2. It tells the family to call 911 themselves, and never dials or connects to emergency services.
3. It never asks anyone to enter private property, chase, or hold the person.
4. It tells a finder to approach from the front, stay calm, call 911 and wait with him.
5. Only the family contact can end a search as found.
6. A drill is announced as a drill, uses a fictional person, and labels simulated neighbors as simulated.

Calls are not recorded. Drill data is deleted after 24 hours and real search data after 30 days, and both periods are settings. US rules require [prior consent for AI-voice calls](https://www.fcc.gov/node/261899), so consent text, version and time are stored for every neighbor.

## Frontend architecture

The frontend is a small Next.js and TypeScript app with four pages, layered the same way as the backend.

| Page | For | Shows |
| --- | --- | --- |
| `/` | Judges | What it is, the number to call and a Start drill button |
| `/search` | Judges and family | Live 3D map, call cards, and the moment one call changes another |
| `/replay` | Judges, after a drill | Timeline of what their own words changed |
| `/enroll` | Neighbors | Opt-in form with the consent text |

| Layer | Folder | Does | Must not |
| --- | --- | --- | --- |
| Pages | `src/app` | Routing and layout | Fetch data directly |
| Features | `src/features` | Drill, search, replay and enrollment screens with their hooks | Import another feature |
| Services | `src/services` | One function per API call, and the live socket client | Know about React |
| DTOs | `src/dto` | Schemas that check every response and message at runtime | Be used directly in components |
| Mappers | `src/mappers` | DTO to view model | Hold state |
| Components | `src/components` | Reusable buttons, cards and dialogs | Call services |
| Shared | `src/config`, `src/constants`, `src/lib` | Settings, fixed values, logger, error handling, map adapter | Import a feature |

- **State:** server data goes through TanStack Query. Live events go through one reducer, which reloads the search if a sequence number is missed.
- **Drills:** what is said in a drill is sent live as `line.spoken` to whoever holds the view token. It is kept in memory until the drill is deleted, after 30 minutes, and is never stored or logged.
- **View token:** it travels in the first socket message and in the part of the page address after the #, so it reaches no server log.
- **Map:** MapLibre with [OpenFreeMap](https://openfreemap.org) tiles, which needs no key and includes 3D buildings. It sits behind an adapter so it can be replaced.
- **Hosting:** exported as static files, so the search ID travels as `/search?id=` instead of a dynamic path.
- **Accessibility:** every map change also appears as text, status never depends on color alone, and the drill works from the keyboard.

## Scaling path

Version 1 runs as one instance, and the interfaces already in place allow each later step without rewriting services.

| Stage | When | What changes | What stays the same |
| --- | --- | --- | --- |
| 1. One instance | Hackathon | In-memory bus and call registry | Everything |
| 2. Several instances | One server is no longer enough | Redis replaces the in-memory bus and registry | Services, sessions, handlers |
| 3. Split the voice part | Calls and web traffic grow at different rates | Relay handlers and sessions run as their own service | Domain, DTOs, events |
| 4. Many organizations | Paying customers | Partition by organization, add read replicas | API contracts |

A live call stays on the instance that holds its socket, so only events cross between instances. That is what makes stage 2 a change of adapter and not a redesign.

The first real limit is Twilio, not Go: new accounts place [one outbound call per second](https://www.twilio.com/docs/glossary/cps). The dialer is a queue with its own rate limit and calls the closest neighbors first, so the most useful calls go out early.

## Free hosting and limits

Everything except the judging period fits inside free plans.

| Part | Free option | Limit that matters | How the design handles it |
| --- | --- | --- | --- |
| Go server | [Render free web service](https://render.com/docs/free) | Sleeps after 15 idle minutes and takes about a minute to wake; 750 hours a month | An uptime check calls `/healthz` every 10 minutes; 750 hours covers one service all month |
| Frontend | Render static site | Shares the workspace’s monthly bandwidth | Static export, no server |
| Database | [Neon free plan](https://neon.com/docs/introduction/plans) | 1 GB, 100 compute hours, sleeps after 5 idle minutes | `/healthz` never touches the database, so it can sleep |
| Map | OpenFreeMap | Attribution required | Added automatically by MapLibre |
| AI model | [Nebius Builder Program](https://nebiusaibuilderhackathon.devpost.com/rules) | $25 of model credit; approval takes up to 2 business days | Provider sits behind an interface, and a scripted fake covers development |
| Phone calls | [Twilio free units after upgrading](https://www.twilio.com/docs/usage/trials) | 75 voice minutes, 30 Conversation Relay minutes, first month of a number | Simulator for daily work, real calls only for tests |
| Phone calls | [$25 hackathon code](https://twilio.devpost.com/rules) | About 300 outbound minutes; expires January 25 | Daily minute budget and a limit per call |

**The gap:** judging runs February 4 to 16, after the $25 code expires. The number and calls must still work then, so the organizers need to say whether credit can cover it.

## Testing

The whole system runs on a laptop with fake calls, so most bugs are found before a paid minute is used.

| Level | Covers | Tool |
| --- | --- | --- |
| Unit | Scoring, searcher choice, speaking turns | Go tests, with simulated time from testing/synctest |
| Session | Two sessions and a redirect between them | Simulator, run with Go’s race detector |
| Contract | Twilio messages decode and encode correctly | Recorded relay messages |
| Repository | Queries and migrations | A real Postgres in a container |
| Abuse | Prompt tricks, false sightings, wrong passphrase, forged signatures | Table of attack cases |
| Frontend | Reducer, schemas, drill flow | Component tests and one browser test |
| Real call | Timing and how natural it sounds | Two phones, scored by a person |

**Go or no-go test:** in 10 tries on two real phones, the redirect is heard within 5 seconds at least 8 times, and a listener who does not know the project calls it natural.

Every push runs formatting, linting, tests with the race detector, the layer import check and a secret scan.

## Build order and commits

Each feature is one commit with its tests, and each group is pushed together once it passes.

| Push | Features, one commit each | Result |
| --- | --- | --- |
| 1 | Project setup and CI; config, constants, logger and errors; domain and scoring; event bus; call sessions; simulator with cross-call redirect | The core idea works with simulated calls |
| 2 | Relay DTOs and socket; inbound and outbound calls; signature checks; minute budget and off switch; AI adapter and prompts; Postgres, migrations and repositories | Ready for two real phones |
| 3 | REST API; live map socket; frontend base; drill page; live 3D map; false-sighting checks in calls | A judge can run a drill |
| 4 | Enrollment and consent; family joins the finder’s call; finder coaching; languages; known places; replay page | Full feature set |
| 5 | Deployment; security pass; call polish; README and license; architecture picture and submission text | Ready to submit |

- Commit messages follow one format, such as `feat(session): hold redirect until caller stops speaking`.
- `main` always builds. Work happens on a short branch per push.
- `docs/progress.md` is updated with every push.

## Risks and open questions

The largest risk is that a mid-call redirect feels awkward, which only real phones can show.

| Risk | Plan |
| --- | --- |
| Redirect sounds clumsy | Test it first on real phones; if it fails the go or no-go test, stop and switch to the campus gate agent, reusing the call, bus and AI code |
| No credit during judging | Ask the organizers now; the answer decides whether this entry can meet the rules without spending |
| Free server is slow or restarts mid-demo | Reconnect support, small memory use, and a check before recording |
| AI is too slow | Short prompts, a smaller model, and a second provider behind the same interface |
| Too many features | Stop at the freeze date and drop from the bottom of the scope list |

Still to be answered:

- Can Twilio credit cover February 4 to 16?
- Does upgrading a Twilio account with the hackathon code need a payment card?
- Will a public MIT license suit a paid product later? It lets anyone reuse the code, including commercially.
- Is the name FirstHour free to use? It has not been checked.
