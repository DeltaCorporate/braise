import { expect, it } from "vitest";
import { everything, follow, select } from "./table";
import type { Environment, State, Variable } from "./types";

const v = (name: string, state: State, hot = true, changedAt = 0, more: Partial<Variable> = {}): Variable => ({ id: 1, name, state, hot, changedAt, description: "", hasValue: true, apps: [], ...more });
const env = (...variables: Variable[]): Environment => ({ id: 1, name: "Production", projectId: 1, project: "Atlas", variables, apps: [] });
const names = (list: Variable[]) => list.map((x) => x.name);

it("filters and sorts", () => {
  const list = [v("B", "applied", true, 1), v("A", "waiting", false, 3), v("C", "refused", true, 2)];
  expect(names(select(list, everything))).toEqual(["A", "C", "B"]);
  expect(names(select(list, { ...everything, order: "name", asc: true }))).toEqual(["A", "B", "C"]);
  expect(names(select(list, { ...everything, order: "type", asc: true }))).toEqual(["B", "C", "A"]);
  expect(names(select(list, { ...everything, hot: false }))).toEqual(["A"]);
  expect(names(select(list, { ...everything, state: "refused" }))).toEqual(["C"]);
  expect(names(select(list, { ...everything, text: " b " }))).toEqual(["B"]);
});

it("announces a change once every application answered", () => {
  const awaited = new Set(["A", "B"]);
  expect(follow(awaited, undefined, env(v("A", "applied"), v("B", "working")))).toBeNull();
  const done = follow(awaited, undefined, env(v("A", "applied"), v("B", "refused")))!;
  expect(names(done.applied)).toEqual(["A"]);
  expect(names(done.refused)).toEqual(["B"]);
  expect(follow(awaited, undefined, env(v("A", "applied")))).toBeNull();
});

it("follows a planned restart it did not ask for", () => {
  const awaited = new Set<string>();
  const waiting = env(v("A", "waiting", false), v("OLD", "waiting", false, 0, { removing: true }));
  const working = env(v("A", "working", false));
  expect(follow(awaited, waiting, working)).toBeNull();
  const done = follow(awaited, working, env(v("A", "applied", false)))!;
  expect(names(done.applied)).toEqual(["A"]);
  expect(done.removed).toEqual(["OLD"]);
});

it("does not mistake a cancelled restart for an applied one", () => {
  expect(follow(new Set(), env(v("A", "waiting", false)), env(v("A", "applied", false)))).toBeNull();
});

it("gives the application a moment to confirm a live value", () => {
  const awaited = new Set(["A"]);
  const delivered = env(v("A", "delivered"), v("B", "applied"));
  expect(follow(awaited, undefined, delivered)).toBeNull();
  awaited.add("B"); // does not wait for A
  expect(names(follow(awaited, undefined, delivered)!.applied)).toEqual(["B"]);
  expect(names(follow(awaited, undefined, delivered, false)!.delivered)).toEqual(["A"]);
});
