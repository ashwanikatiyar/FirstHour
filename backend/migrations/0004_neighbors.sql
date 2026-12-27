-- People who agreed to be called when somebody nearby is missing. A row exists
-- only while they agree: leaving deletes it.
CREATE TABLE neighbors (
    id              text PRIMARY KEY,
    phone           bytea NOT NULL,        -- encrypted
    phone_key       bytea NOT NULL UNIQUE, -- a keyed hash, to find the number again
    language        text NOT NULL,
    near            text NOT NULL,         -- the closest known place, never an address
    consent_version text NOT NULL,
    consented_at    timestamptz NOT NULL
);
