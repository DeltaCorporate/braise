CREATE TABLE meta (
  key   TEXT PRIMARY KEY,
  value BLOB NOT NULL
) STRICT;

CREATE TABLE account (
  id            INTEGER PRIMARY KEY CHECK (id = 1),
  name          TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  totp_secret   BLOB NOT NULL,              -- sealed
  totp_counter  INTEGER NOT NULL DEFAULT 0, -- last accepted time step: a code works once
  created_at    INTEGER NOT NULL
) STRICT;

CREATE TABLE recovery_codes (
  hash    BLOB PRIMARY KEY,
  used_at INTEGER
) STRICT;

CREATE TABLE sessions (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  hash       BLOB NOT NULL UNIQUE,
  csrf       TEXT NOT NULL,
  verified   INTEGER NOT NULL, -- 0 after the password, 1 after the second factor
  created_at INTEGER NOT NULL,
  seen_at    INTEGER NOT NULL,
  confirmed_at INTEGER NOT NULL, -- last second factor given
  expires_at INTEGER NOT NULL,
  ip         TEXT NOT NULL,
  agent      TEXT NOT NULL
) STRICT;

CREATE TABLE attempts (
  bucket        TEXT PRIMARY KEY,
  failures      INTEGER NOT NULL,
  last_at       INTEGER NOT NULL,
  blocked_until INTEGER NOT NULL DEFAULT 0
) STRICT;

CREATE TABLE projects (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  name       TEXT NOT NULL UNIQUE COLLATE NOCASE,
  created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE environments (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  position   INTEGER NOT NULL,
  revision   INTEGER NOT NULL DEFAULT 0, -- grows with every change sent to launchers
  plan_at    INTEGER,                    -- the one planned restart, if any
  UNIQUE (project_id, name)
) STRICT;

CREATE TABLE variables (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  env_id          INTEGER NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
  name            TEXT NOT NULL,
  description     TEXT NOT NULL DEFAULT '',
  hot             INTEGER NOT NULL DEFAULT 0,
  active_version  INTEGER REFERENCES versions(id),
  pending_version INTEGER REFERENCES versions(id),
  refused_version INTEGER REFERENCES versions(id), -- last change refused, until the next one
  changed_at      INTEGER NOT NULL,
  UNIQUE (env_id, name)
) STRICT;

CREATE TABLE versions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  variable_id  INTEGER NOT NULL REFERENCES variables(id) ON DELETE CASCADE,
  value        BLOB,          -- sealed; NULL means the variable is removed
  status       TEXT NOT NULL CHECK (status IN ('pending','active','superseded','refused','cancelled')),
  previous     INTEGER,       -- version replaced on activation, restored on refusal
  reason       TEXT NOT NULL DEFAULT '',
  author       TEXT NOT NULL,
  created_at   INTEGER NOT NULL,
  activated_at INTEGER
) STRICT;
CREATE INDEX versions_by_variable ON versions (variable_id, id);

CREATE TABLE apps (
  id            INTEGER PRIMARY KEY AUTOINCREMENT,
  env_id        INTEGER NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
  name          TEXT NOT NULL,
  token_hash    BLOB UNIQUE, -- NULL once revoked
  token_at      INTEGER NOT NULL,
  created_at    INTEGER NOT NULL,
  seen_at       INTEGER,
  started_at    INTEGER,
  launcher      TEXT NOT NULL DEFAULT '',
  UNIQUE (env_id, name)
) STRICT;

-- Remembers dead tokens, so that a launcher can tell "revoked" from "unknown server".
CREATE TABLE revoked_tokens (
  hash       BLOB PRIMARY KEY,
  revoked_at INTEGER NOT NULL
) STRICT;

-- What each application really runs with, as reported by its launcher.
CREATE TABLE app_items (
  app_id      INTEGER NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
  variable_id INTEGER NOT NULL REFERENCES variables(id) ON DELETE CASCADE,
  version_id  INTEGER NOT NULL,
  confirmed   INTEGER NOT NULL,
  PRIMARY KEY (app_id, variable_id)
) STRICT, WITHOUT ROWID;

CREATE TABLE rejections (
  app_id     INTEGER NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
  version_id INTEGER NOT NULL REFERENCES versions(id) ON DELETE CASCADE,
  reason     TEXT NOT NULL,
  at         INTEGER NOT NULL,
  PRIMARY KEY (app_id, version_id)
) STRICT, WITHOUT ROWID;

CREATE TABLE audit (
  id      INTEGER PRIMARY KEY AUTOINCREMENT,
  at      INTEGER NOT NULL,
  actor   TEXT NOT NULL,
  action  TEXT NOT NULL,
  target  TEXT NOT NULL,
  project TEXT NOT NULL DEFAULT '',
  env     TEXT NOT NULL DEFAULT '',
  detail  TEXT NOT NULL DEFAULT ''
) STRICT;
CREATE TRIGGER audit_no_update BEFORE UPDATE ON audit BEGIN SELECT RAISE(ABORT, 'the audit trail is append-only'); END;
CREATE TRIGGER audit_no_delete BEFORE DELETE ON audit BEGIN SELECT RAISE(ABORT, 'the audit trail is append-only'); END;
