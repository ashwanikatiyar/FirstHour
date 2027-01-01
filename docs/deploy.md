# Putting FirstHour online

Everything here is free and needs no payment card. Do the steps in this order.

## 1. Database

1. Create a project at [Neon](https://neon.com) in the region **AWS US East 1**.
2. Copy its **direct** connection address (switch off "Connection pooling").
3. Put it into `.env` on your computer as `DATABASE_URL='…'`, with the quotes, and run
   `make migrate`. The server never changes the database layout by itself, so run this
   again whenever a new file appears in `backend/migrations`.

## 2. Server and website

1. Sign in to [Render](https://render.com) with GitHub. Choose **New**, then
   **Blueprint**, and pick this repository. Render reads [render.yaml](../render.yaml).
2. It asks for three values:

   | Value | What to enter |
   | --- | --- |
   | `WEBSITE_URL` | `https://firsthour.onrender.com` |
   | `NEXT_PUBLIC_API_URL` | `https://firsthour-api.onrender.com` |
   | `DATABASE_URL` | The address from step 1 |

3. If a name was taken, Render adds letters to the address. Copy the two real addresses
   from the dashboard and correct the value that is wrong:
   - the website's address is `WEBSITE_URL`, under **Environment** of `firsthour-api`;
   - the server's address is `NEXT_PUBLIC_API_URL`, under **Environment** of `firsthour`.

   Until `WEBSITE_URL` is right, the website says that the server cannot be reached,
   because the server answers no other website.
4. Open the website and choose **Watch a search**.

New commits go online by themselves once CI has passed. A deploy ends live calls, so do
not push while somebody is testing or judging.

## 3. Phone line

Add these to `firsthour-api` under **Environment**. Never put them anywhere else.

| Name | Value |
| --- | --- |
| `PUBLIC_URL` | The address of `firsthour-api`, without a slash at the end |
| `TWILIO_ACCOUNT_SID`, `TWILIO_AUTH_TOKEN`, `TWILIO_PHONE_NUMBER` | From the Twilio console |
| `AI_API_KEY`, `AI_MODEL` | The model that did best in `make aicheck` |
| `CALL_DAILY_MINUTES`, `CALL_TOTAL_MINUTES` | What the credit allows. One minute of talk between two phones counts twice |

Leave `CALL_NEIGHBORS` and `CALL_FAMILY` empty, so a stranger can never make this server call anybody.

Then point the Twilio number at this server, both with `HTTP POST`:

| Setting | Address |
| --- | --- |
| A call comes in | `<PUBLIC_URL>/twilio/voice/inbound` |
| Call status changes | `<PUBLIC_URL>/twilio/voice/status` |

## 4. Keep it awake

Render stops a free server after 15 quiet minutes, and waking it takes about a minute. A
caller would hear an error in that time. Create a free monitor, for example at
[UptimeRobot](https://uptimerobot.com), that opens `<PUBLIC_URL>/healthz` every 5
minutes. One server awake all month fits into Render's 750 free hours. Run no second free
server in the same workspace.

## 5. Check it

- [ ] `<PUBLIC_URL>/readyz` answers `ok` for the database
- [ ] The map shows streets and 3D buildings
- [ ] **Watch a search** ends with "Walter is found"
- [ ] Start 11 drills quickly: the last one is refused. Then start one from a phone that
      uses mobile data: it works. This proves that visitors are told apart
- [ ] A call to the number reaches the agent, and the drill page shows it
- [ ] In the Render log, no line holds a phone number or anything a caller said

## A real community (not for the public demo)

The public demo collects no phone numbers. To run FirstHour for real people:

1. Copy `community.example.json` to `community.json` and fill it in. Make each
   `passphrase_hash` with `make passphrase`. The file is ignored by git.
2. In Render, add it as a **Secret File** and set `COMMUNITY_FILE` to its path, such as
   `/etc/secrets/community.json`.
3. Make a key with `make phone-key` and set it as `PHONE_KEY`. Keep a copy in a password
   manager. Without it, the neighbors' numbers cannot be read any more.

Calling people with an AI voice is regulated. Have the consent text and your plans
checked by somebody who knows the rules where you live before you call anybody.
