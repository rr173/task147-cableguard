package store

import "context"

const schema = `
CREATE TABLE IF NOT EXISTS landing_stations (id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE, name TEXT NOT NULL, region TEXT NOT NULL, status TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS cable_segments (id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE, from_id TEXT NOT NULL REFERENCES landing_stations(id), to_id TEXT NOT NULL REFERENCES landing_stations(id), length_km INTEGER NOT NULL, capacity INTEGER NOT NULL, status TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS power_feeds (id TEXT PRIMARY KEY, station_id TEXT NOT NULL REFERENCES landing_stations(id), code TEXT NOT NULL UNIQUE, capacity INTEGER NOT NULL, state TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS circuits (id TEXT PRIMARY KEY, code TEXT NOT NULL UNIQUE, name TEXT NOT NULL, protected INTEGER NOT NULL, status TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS circuit_segments (circuit_id TEXT NOT NULL REFERENCES circuits(id) ON DELETE CASCADE, segment_id TEXT NOT NULL REFERENCES cable_segments(id), order_no INTEGER NOT NULL, PRIMARY KEY(circuit_id, order_no), UNIQUE(circuit_id, segment_id));
CREATE TABLE IF NOT EXISTS alarms (id TEXT PRIMARY KEY, source TEXT NOT NULL, external_id TEXT NOT NULL, target_type TEXT NOT NULL, target_id TEXT NOT NULL, severity TEXT NOT NULL, message TEXT NOT NULL, state TEXT NOT NULL, occurred_at INTEGER NOT NULL, created_at INTEGER NOT NULL, UNIQUE(source, external_id));
CREATE TABLE IF NOT EXISTS isolation_plans (id TEXT PRIMARY KEY, alarm_id TEXT NOT NULL REFERENCES alarms(id), state TEXT NOT NULL, risk_score INTEGER NOT NULL, summary TEXT NOT NULL, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS plan_actions (id TEXT PRIMARY KEY, plan_id TEXT NOT NULL REFERENCES isolation_plans(id) ON DELETE CASCADE, order_no INTEGER NOT NULL, kind TEXT NOT NULL, target_type TEXT NOT NULL, target_id TEXT NOT NULL, reason TEXT NOT NULL, state TEXT NOT NULL, created_at INTEGER NOT NULL, UNIQUE(plan_id, order_no));
CREATE TABLE IF NOT EXISTS events (id TEXT PRIMARY KEY, seq INTEGER NOT NULL UNIQUE, kind TEXT NOT NULL, entity_id TEXT NOT NULL, payload TEXT NOT NULL, created_at INTEGER NOT NULL);
CREATE INDEX IF NOT EXISTS idx_segment_endpoints ON cable_segments(from_id,to_id);
CREATE INDEX IF NOT EXISTS idx_alarm_target ON alarms(target_type,target_id,state);
CREATE INDEX IF NOT EXISTS idx_plan_alarm ON isolation_plans(alarm_id,state);
`

func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, schema)
	return err
}
