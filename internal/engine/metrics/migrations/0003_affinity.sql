ALTER TABLE events ADD COLUMN routing_session_id VARCHAR;
ALTER TABLE events ADD COLUMN routing_affinity VARCHAR;
ALTER TABLE events ADD COLUMN routing_affinity_source VARCHAR;
ALTER TABLE events ADD COLUMN routing_affinity_reason VARCHAR;
CREATE INDEX IF NOT EXISTS events_routing_session_id_idx ON events (routing_session_id);
