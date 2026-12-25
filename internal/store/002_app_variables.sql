-- A variable belongs to its environment, or to one application. The old UNIQUE constraint cannot
-- be dropped: the table is rebuilt. Runs with foreign keys off, or the DROP would cascade.
CREATE TABLE variables_new (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  env_id          INTEGER NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
  app_id          INTEGER REFERENCES apps(id) ON DELETE CASCADE, -- NULL: global, for every application
  name            TEXT NOT NULL,
  description     TEXT NOT NULL DEFAULT '',
  hot             INTEGER NOT NULL DEFAULT 0,
  active_version  INTEGER REFERENCES versions(id),
  pending_version INTEGER REFERENCES versions(id),
  refused_version INTEGER REFERENCES versions(id), -- last change refused, until the next one
  changed_at      INTEGER NOT NULL
) STRICT;
INSERT INTO variables_new (id, env_id, name, description, hot, active_version, pending_version, refused_version, changed_at)
  SELECT id, env_id, name, description, hot, active_version, pending_version, refused_version, changed_at FROM variables;
-- Sealed values are tied to these numbers: never give one out twice.
DELETE FROM sqlite_sequence WHERE name = 'variables_new';
INSERT INTO sqlite_sequence (name, seq) SELECT 'variables_new', seq FROM sqlite_sequence WHERE name = 'variables';
DROP TABLE variables;
ALTER TABLE variables_new RENAME TO variables;
CREATE UNIQUE INDEX variables_by_name ON variables (env_id, coalesce(app_id, 0), name);
CREATE INDEX variables_by_app ON variables (app_id);

-- The number launchers know a version by, when it is the copy of a value moved from one level to
-- the other. The application that already had the value sees no change. NULL: its own id.
ALTER TABLE versions ADD COLUMN wire INTEGER;
-- The variable a value was moved from, dropped once this version is active.
ALTER TABLE versions ADD COLUMN moved_from INTEGER;
CREATE INDEX versions_by_wire ON versions (wire) WHERE wire IS NOT NULL;

ALTER TABLE apps ADD COLUMN plan_at INTEGER; -- the planned restart for its own variables
