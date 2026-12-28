-- What a server needs to go on with a search for a real person after a restart.
ALTER TABLE searches
    ADD COLUMN profile     text NOT NULL DEFAULT '', -- empty for a drill
    ADD COLUMN wearing     text NOT NULL DEFAULT '',
    ADD COLUMN found       boolean NOT NULL DEFAULT false,
    ADD COLUMN closed_at   timestamptz,
    ADD COLUMN recalled_at timestamptz; -- neighbors are called back once, never twice
