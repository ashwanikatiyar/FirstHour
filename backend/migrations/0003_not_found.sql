-- A searcher can find that nobody is where a report said.
ALTER TABLE sightings DROP CONSTRAINT sightings_verdict_check;
ALTER TABLE sightings ADD CONSTRAINT sightings_verdict_check
    CHECK (verdict IN ('rejected', 'not_found', 'stored', 'check', 'confirmed'));
