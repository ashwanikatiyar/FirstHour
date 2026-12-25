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
model, which come next. The search, scoring and call handling are the real code.

`make test` runs every test, and `make help` lists the other commands.

## License

[MIT](LICENSE)
