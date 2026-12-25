CREATE TABLE searches (
    id                 text PRIMARY KEY,
    subject_name       text NOT NULL,
    subject_appearance text NOT NULL,
    is_drill           boolean NOT NULL,
    last_seen_place    text NOT NULL,
    last_seen_lat      double precision NOT NULL,
    last_seen_lng      double precision NOT NULL,
    last_seen_at       timestamptz NOT NULL,
    started_at         timestamptz NOT NULL
);
CREATE INDEX searches_by_start ON searches (started_at);

CREATE TABLE calls (
    id         text PRIMARY KEY,
    search_id  text NOT NULL REFERENCES searches (id) ON DELETE CASCADE,
    started_at timestamptz NOT NULL,
    ended_at   timestamptz
);
CREATE INDEX calls_by_search ON calls (search_id);

CREATE TABLE sightings (
    id          text PRIMARY KEY,
    search_id   text NOT NULL REFERENCES searches (id) ON DELETE CASCADE,
    call_id     text NOT NULL,
    place       text NOT NULL,
    lat         double precision NOT NULL,
    lng         double precision NOT NULL,
    direction   text NOT NULL,
    seen_at     timestamptz NOT NULL,
    reported_at timestamptz NOT NULL,
    score       integer NOT NULL CHECK (score BETWEEN 0 AND 100),
    verdict     text NOT NULL CHECK (verdict IN ('rejected', 'stored', 'check', 'confirmed'))
);
CREATE INDEX sightings_by_search ON sightings (search_id);

-- Everything that happened in a search, in order. Rows are only ever added.
CREATE TABLE search_events (
    search_id   text NOT NULL REFERENCES searches (id) ON DELETE CASCADE,
    sequence    bigint NOT NULL CHECK (sequence > 0),
    type        text NOT NULL,
    occurred_at timestamptz NOT NULL,
    payload     jsonb NOT NULL,
    PRIMARY KEY (search_id, sequence)
);
