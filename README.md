# FirstHour

When someone with dementia goes missing, one phone call starts a search party
in which every live call makes the others smarter.

FirstHour is a voice agent that phones neighbors who opted in, all at once. When
one of them reports a sighting, the agent tells a searcher on another live call
where to look next, in the middle of their conversation.

> FirstHour does not replace emergency services. It tells the family to call 911
> themselves, and it never calls or connects to emergency services.

**Status:** early development, for the Twilio Voice AI Hackathon. See
[progress](docs/progress.md) and [architecture](docs/architecture.md).

## See it work

You need Go 1.27 or newer, and nothing else: no accounts, network or phone.

```sh
make simulate
```

A practice search plays for about a minute with four simulated calls. Watch for
these three moments:

1. Rosa, a baker, reports a sighting. The agent holds the news until Daniel, on
   another call, finishes his sentence. Then it sends him to look.
2. Leo's prank report is rejected, because nobody could walk that far in time.
3. Daniel confirms the sighting, and only then is Mei told as well.

The simulated calls and the prepared AI answers stand in for Twilio and a real
model. The search, scoring and call handling are the real code.

## Open the drill page

You also need Node 22 or newer.

```sh
make run        # terminal 1: the server
make web-setup  # once: the website's packages
make web        # terminal 2: http://localhost:3000
```

If `web-setup` stops with "directory not empty" on a Mac, close the Finder window that
shows this folder, delete `frontend/node_modules` and run it again.

Choose **Watch a search**. Every call is a card, a blue wire shows news on its way
from one call to another, and the map shows who goes where.

## Use real phones

The server also takes real calls through Twilio and understands callers with an AI
model. Follow the [two-phone test](docs/two-phone-test.md), which explains every
account and setting. Limits on call minutes are on by default.

`make test` runs every test. The database tests need a Postgres server, named in
`TEST_DATABASE_URL`, and are skipped without one. `make help` lists the other
commands.

## License

[MIT](LICENSE)
