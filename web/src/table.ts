import type { Environment, State, Variable } from "./types";

export const states: State[] = ["applied", "waiting", "working", "refused", "delivered", "saved"];

export type Order = "name" | "type" | "state" | "time";

export interface View {
  text: string;
  hot: boolean | null;
  state: State | null;
  order: Order;
  asc: boolean;
}

export const everything: View = { text: "", hot: null, state: null, order: "time", asc: false };

export const filtered = (v: View) => v.text.trim() !== "" || v.hot !== null || v.state !== null;

/** The lines to show, in order. */
export function select(list: Variable[], view: View): Variable[] {
  const text = view.text.trim().toUpperCase();
  const rank = (v: Variable) => (view.order === "type" ? Number(!v.hot) : view.order === "state" ? states.indexOf(v.state) : v.changedAt);
  return list
    .filter((v) => (view.hot === null || v.hot === view.hot) && (view.state === null || v.state === view.state) && v.name.toUpperCase().includes(text))
    .sort((a, b) => {
      const by = view.order === "name" ? a.name.localeCompare(b.name) : rank(a) - rank(b);
      return by * (view.asc ? 1 : -1) || a.name.localeCompare(b.name);
    });
}

export interface Outcome {
  applied: Variable[];
  delivered: Variable[];
  refused: Variable[];
  saved: Variable[];
  removed: string[];
}

/**
 * Follows changes until the applications answer. `awaited` holds the names still expected: names
 * enter it when saved here, or when a planned restart starts. Returns what ended, once every
 * application has the changes. An application needs a moment to say it read a live value: a value
 * only delivered stays awaited, until `patient` is false.
 */
export function follow(awaited: Set<string>, before: Environment | undefined, after: Environment, patient = true): Outcome | null {
  if (before) {
    for (const old of before.variables) {
      if (old.state !== "waiting") continue;
      const now = after.variables.find((v) => v.name === old.name);
      if (now ? now.state === "working" : old.removing) awaited.add(old.name);
    }
  }
  if (awaited.size === 0) return null;
  const late: string[] = [];
  const out: Outcome = { applied: [], delivered: [], refused: [], saved: [], removed: [] };
  for (const name of awaited) {
    const v = after.variables.find((x) => x.name === name);
    if (!v) out.removed.push(name);
    else if (v.state === "working") return null;
    else if (v.state === "delivered" && patient) late.push(name);
    else if (v.state !== "waiting") out[v.state].push(v);
  }
  const ended = awaited.size > late.length;
  awaited.clear();
  for (const name of late) awaited.add(name);
  return ended ? out : null;
}
