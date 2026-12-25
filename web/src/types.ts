// Shapes of the HTTP API. See internal/core/views.go and internal/server.
export type State = "applied" | "waiting" | "working" | "refused" | "delivered" | "saved";

export interface AppStatus {
  app: string;
  state: State;
  online: boolean;
  reason?: string;
}

export interface Variable {
  id: number;
  /** The application it belongs to, 0 for a global one. */
  app: number;
  appName?: string;
  /** A global one has the same name: this one wins. */
  overrides?: boolean;
  /** Applications that have their own instead of this global one. */
  hiddenFor?: string[];
  name: string;
  description: string;
  hot: boolean;
  state: State;
  reason?: string;
  removing?: boolean;
  hasValue: boolean;
  changedAt: number;
  apps: AppStatus[];
}

export interface App {
  id: number;
  name: string;
  connected: boolean;
  revoked: boolean;
  seenAt: number;
  startedAt: number;
  tokenAt: number;
  launcher: string;
  applied: number;
  delivered: number;
  working: number;
  refused: number;
  waiting: number;
  /** Variables of its own, the restart planned for them, and how many wait for it. */
  own: number;
  planAt?: number;
  pending: number;
}

export interface Environment {
  id: number;
  name: string;
  projectId: number;
  project: string;
  planAt?: number;
  variables: Variable[];
  apps: App[];
}

export interface EnvSummary {
  id: number;
  name: string;
  planAt?: number;
  pending: number;
  variables: number;
  apps: App[];
  refused: { id: number; name: string; app?: string; reason: string }[] | null;
}

export interface Project {
  id: number;
  name: string;
  environments: EnvSummary[];
}

export interface Session {
  setup: boolean;
  name?: string;
  csrf?: string;
  version?: string;
  localCa: boolean;
  host?: string;
}

export interface Change {
  name: string;
  value: string | null;
  hot: boolean;
  description?: string;
  delete?: boolean;
}

/** Empty: join the planned restart. */
export type When = { now: true } | { at: number } | Record<string, never>;

export interface Version {
  id: number;
  status: string;
  reason?: string;
  author: string;
  createdAt: number;
  removal?: boolean;
}

export interface Revealed {
  name: string;
  active: string | null;
  pending: string | null;
  planAt?: number;
  other?: string;
  otherGone?: boolean;
}

export interface ImportRow {
  line: number;
  name: string;
  status: "new" | "changed" | "same" | "unreadable" | "duplicate" | "reserved";
  hot: boolean;
  reference?: boolean;
  overrides?: boolean;
}

export interface AuditEntry {
  id: number;
  at: number;
  actor: string;
  action: string;
  target: string;
  project: string;
  env: string;
  detail?: string;
}

export interface Account {
  name: string;
  recoveryLeft: number;
  sessions: { id: number; createdAt: number; seenAt: number; ip: string; agent: string; current: boolean }[];
}

export interface Backups {
  settings: { enabled: boolean; time: string; timezone: string };
  files: { name: string; size: number; at: number }[] | null;
}
