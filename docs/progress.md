# Progress

Newest first. Dates are in 2026 unless shown.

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

Left for push 2: asking a silent caller if they are still there, which needs
timing from real calls.
