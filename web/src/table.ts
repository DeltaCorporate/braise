import type { Environment, State, Variable } from "./types";

export const states: State[] = ["applied", "waiting", "working", "refused", "delivered", "saved"];

export type Order = "name" | "type" | "state" | "time";

export interface View {
  text: string;
  /** 0 for the globals, an application for its own variables, null for all. */
  app: number | null;
  hot: boolean | null;
  state: State | null;
  order: Order;
  asc: boolean;
}

export const everything: View = { text: "", app: null, hot: null, state: null, order: "time", asc: false };

export const filtered = (v: View) => v.text.trim() !== "" || v.app !== null || v.hot !== null || v.state !== null;

/** The lines to show, in order. */
export function select(list: Variable[], view: View): Variable[] {
  const text = view.text.trim().toUpperCase();
  const rank = (v: Variable) => (view.order === "type" ? Number(!v.hot) : view.order === "state" ? states.indexOf(v.state) : v.changedAt);
  return list
    .filter((v) => (view.app === null || v.app === view.app) && (view.hot === null || v.hot === view.hot) && (view.state === null || v.state === view.state) && v.name.toUpperCase().includes(text))
    .sort((a, b) => {
      const by = view.order === "name" ? a.name.localeCompare(b.name) : rank(a) - rank(b);
      return by * (view.asc ? 1 : -1) || a.name.localeCompare(b.name);
    });
}

/** A variable among the two levels: the same name may be at both. */
export const keyOf = (v: { app: number; name: string }) => `${v.app}/${v.name}`;
export const nameOf = (key: string) => key.slice(key.indexOf("/") + 1);

/** How to say it: "KEY", or "KEY · api" when it belongs to an application. */
export const labelOf = (v: { name: string; appName?: string }) => (v.appName ? `${v.name} · ${v.appName}` : v.name);

export interface Plan {
  app: number;
  appName: string;
  at: number;
  count: number;
}

/** The planned restarts: one for the globals, one for each application. */
export function plans(env: Pick<Environment, "apps" | "planAt"> & { pending: number }): Plan[] {
  const all = [{ app: 0, appName: "", at: env.planAt ?? 0, count: env.pending }, ...env.apps.map((a) => ({ app: a.id, appName: a.name, at: a.planAt ?? 0, count: a.pending }))];
  return all.filter((p) => p.at && p.count).sort((a, b) => a.at - b.at);
}

/** The time of the restart of one level. */
export const planAt = (env: Environment, app: number) => (app ? env.apps.find((a) => a.id === app)?.planAt : env.planAt);

/** Applications that receive the variables of a level. */
export const receivers = (env: Environment, app: number) => env.apps.filter((a) => !a.revoked && (!app || a.id === app));

export interface Outcome {
  applied: Variable[];
  delivered: Variable[];
  refused: Variable[];
  saved: Variable[];
  /** Keys. */
  removed: string[];
}

/**
 * Follows changes until the applications answer. `awaited` holds the keys still expected: they
 * enter it when saved here, or when a planned restart starts. Returns what ended, once every
 * application has the changes. An application needs a moment to say it read a live value: a value
 * only delivered stays awaited, until `patient` is false.
 */
export function follow(awaited: Set<string>, before: Environment | undefined, after: Environment, patient = true): Outcome | null {
  if (before) {
    for (const old of before.variables) {
      if (old.state !== "waiting") continue;
      const now = after.variables.find((v) => keyOf(v) === keyOf(old));
      if (now ? now.state === "working" : old.removing) awaited.add(keyOf(old));
    }
  }
  if (awaited.size === 0) return null;
  const late: string[] = [];
  const out: Outcome = { applied: [], delivered: [], refused: [], saved: [], removed: [] };
  for (const key of awaited) {
    const v = after.variables.find((x) => keyOf(x) === key);
    if (!v) out.removed.push(key);
    else if (v.state === "working") return null;
    else if (v.state === "delivered" && patient) late.push(key);
    else if (v.state !== "waiting") out[v.state].push(v);
  }
  const ended = awaited.size > late.length;
  awaited.clear();
  for (const key of late) awaited.add(key);
  return ended ? out : null;
}
