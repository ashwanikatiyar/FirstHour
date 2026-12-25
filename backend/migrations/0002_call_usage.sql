-- Minutes set aside for, or used by, each call. This outlives the search it
-- belongs to, because the total limit counts every call ever made.
CREATE TABLE call_usage (
    call_id text PRIMARY KEY,
    day     date NOT NULL,
    minutes integer NOT NULL CHECK (minutes >= 0)
);
CREATE INDEX call_usage_by_day ON call_usage (day);
