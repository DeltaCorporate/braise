// One small store: what the server said, and what is open on the page.
import type { ComponentChildren, VNode } from "preact";
import { useLayoutEffect, useReducer } from "preact/hooks";
import { count } from "./format";
import { follow, keyOf, labelOf, nameOf, receivers, type Outcome } from "./table";
import type { Environment, Project, Session } from "./types";

export type Page = "accueil" | "projet" | "applications" | "journal" | "reglages";
export const pageNames: Record<Page, string> = {
  accueil: "Accueil",
  projet: "Projet",
  applications: "Applications",
  journal: "Journal",
  reglages: "Réglages",
};

export interface Popover {
  anchor: HTMLElement;
  content: ComponentChildren;
}

interface Store {
  session: Session | null;
  projects: Project[] | null;
  env: Environment | null;
  page: Page;
  envId: number;
  online: boolean;
  dialog: { key: number; node: VNode } | null;
  pop: Popover | null;
  /** The server wants a fresh code before it goes on: true once given, false when given up. */
  confirm: ((given: boolean) => void) | null;
  toast: { text?: string; receipt?: { title: string; detail: string } } | null;
  flash: Set<string>;
  recovery: string[] | null;
}

export const store: Store = {
  session: null,
  projects: null,
  env: null,
  page: "accueil",
  envId: 0,
  online: true,
  dialog: null,
  pop: null,
  confirm: null,
  toast: null,
  flash: new Set(),
  recovery: null,
};

const listeners = new Set<() => void>();

export function update(change: Partial<Store>): void {
  Object.assign(store, change);
  for (const l of listeners) l();
}

export function useStore(): Store {
  const [, redraw] = useReducer((n: number) => n + 1, 0);
  // Before the first paint: an answer of the server must not fall in between.
  useLayoutEffect(() => {
    const l = () => redraw(undefined);
    listeners.add(l);
    return () => {
      listeners.delete(l);
    };
  }, []);
  return store;
}

// ---- server ----

export class ApiError extends Error {
  constructor(
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

let asking: Promise<boolean> | null = null;

/** Asks for a code once, even when several requests need it. */
function confirmed(): Promise<boolean> {
  asking ??= new Promise<boolean>((done) => update({ confirm: done })).finally(() => (asking = null));
  return asking;
}

export async function api<T = unknown>(path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch("/api" + path, {
      method: body === undefined ? "GET" : "POST",
      headers: body === undefined ? {} : { "Content-Type": "application/json", "X-CSRF-Token": store.session?.csrf ?? "" },
      body: body === undefined ? undefined : JSON.stringify(body),
      credentials: "same-origin",
    });
  } catch {
    throw new ApiError("network", "Le serveur ne répond pas. Réessaie dans un instant.");
  }
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    const error = data?.error ?? { code: "internal", message: "Réponse illisible du serveur." };
    if (error.code === "confirm") {
      if (await confirmed()) return api<T>(path, body);
      throw new ApiError("cancelled", "Rien n’a changé : le code n’a pas été saisi.");
    }
    if (error.code === "unauthorized" && store.session?.name) void expire();
    throw new ApiError(error.code, error.message);
  }
  return data as T;
}

async function expire(): Promise<void> {
  stopLive();
  store.confirm?.(false);
  update({ session: null, projects: null, env: null, dialog: null, pop: null, confirm: null, toast: null });
  await loadSession();
}

export async function loadSession(): Promise<void> {
  const session = await api<Session>("/session");
  update({ session });
  if (session.name) {
    await refresh();
    startLive();
  }
}

const awaited = new Map<number, Set<string>>();

/** Announces the result of these variables, by key, once the applications have answered. */
export function expect(env: number, keys: string[]): void {
  const set = awaited.get(env) ?? new Set();
  for (const k of keys) set.add(k);
  awaited.set(env, set);
}

let asked = 0;

/** Reads the projects and the environment on screen again. */
export async function refresh(): Promise<void> {
  const mine = ++asked;
  const projects = await api<Project[]>("/projects");
  const known = projects.flatMap((p) => p.environments.map((e) => e.id));
  const envId = known.includes(store.envId) ? store.envId : (known[0] ?? 0);
  const env = envId ? await api<Environment>(`/envs/${envId}`) : null;
  if (mine !== asked) return; // a newer answer is on its way
  const before = store.env?.id === envId ? store.env : undefined;
  update({ projects, env, envId });
  if (env) conclude(env, before, true);
}

let patience: ReturnType<typeof setTimeout> | undefined;

function conclude(env: Environment, before: Environment | undefined, patient: boolean): void {
  const set = awaited.get(env.id) ?? new Set<string>();
  awaited.set(env.id, set);
  const outcome = follow(set, before, env, patient);
  if (outcome) announce(outcome, env);
  clearTimeout(patience);
  if (set.size && patient) patience = setTimeout(() => store.env?.id === env.id && conclude(store.env, undefined, false), 3000);
}

function announce(o: Outcome, env: Environment): void {
  const refused = o.refused[0];
  if (refused) {
    say(`${labelOf(refused)} refusée. ${sentence(refused.reason)} L’ancienne valeur a été rétablie.`);
    return;
  }
  const done = [...o.applied.map(labelOf), ...o.removed.map(nameOf)];
  if (o.delivered.length) {
    const [first] = o.delivered;
    say(
      o.delivered.length === 1
        ? `${first!.name} transmise. L’application n’a pas dit qu’elle l’a relue.`
        : `${count(o.delivered.length, "variable")} transmises. L’application n’a pas dit qu’elle les a relues.`,
    );
  } else if (done.length) {
    const apps = new Set([...o.applied.flatMap((v) => v.apps.map((a) => a.app)), ...o.removed.flatMap((k) => receivers(env, parseInt(k)).map((a) => a.name))]).size;
    receipt(
      done.length === 1 ? `${done[0]} · ${o.removed.length ? "Supprimée" : "Appliquée"}` : `${done.length} variables · Appliquées`,
      apps ? `${count(apps, "application")} sur ${apps} · Confirmation reçue` : "Aucune application branchée",
    );
  } else if (o.saved.length) {
    say("Enregistré. Aucune application ne reçoit cette variable pour l’instant.");
  }
  if (o.applied.length) {
    update({ flash: new Set(o.applied.map(keyOf)) });
    setTimeout(() => update({ flash: new Set() }), 3000);
  }
}

const sentence = (text = "") => (text && !/[.!?]$/.test(text) ? text + "." : text);

// ---- live updates: the server says which environments to read again ----

let socket: WebSocket | null = null;
let retry: ReturnType<typeof setTimeout> | undefined;
let attempts = 0;

function startLive(): void {
  if (socket) return;
  const ws = new WebSocket(`wss://${location.host}/api/live`);
  socket = ws;
  ws.onmessage = () => {
    attempts = 0;
    if (!store.online) update({ online: true });
    refresh().catch(() => {});
  };
  ws.onclose = (event) => {
    if (socket !== ws) return;
    socket = null;
    if (event.code === 4401) {
      void expire().catch(() => {});
      return;
    }
    update({ online: false });
    retry = setTimeout(startLive, Math.min(1000 * 2 ** attempts++, 30_000));
  };
}

export function stopLive(): void {
  clearTimeout(retry);
  const ws = socket;
  socket = null;
  ws?.close();
}

// ---- page ----

let dialogs = 0;
export const openDialog = (node: VNode) => update({ dialog: { key: ++dialogs, node }, pop: null });
export const closeDialog = () => update({ dialog: null });

let toastTimer: ReturnType<typeof setTimeout> | undefined;
function toast(value: Store["toast"], ms: number): void {
  clearTimeout(toastTimer);
  update({ toast: value });
  toastTimer = setTimeout(() => update({ toast: null }), ms);
}
export const say = (text: string) => toast({ text }, text.length > 40 ? 6000 : 2800);
const receipt = (title: string, detail: string) => toast({ receipt: { title, detail } }, 4500);

export async function copy(text: string, done: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text);
    say(done);
    return true;
  } catch {
    say("Copie indisponible dans ce navigateur");
    return false;
  }
}

/** #page or #page/environment */
export function readHash(): void {
  const [name = "", id = ""] = location.hash.slice(1).split("/");
  const page = Object.hasOwn(pageNames, name) ? (name as Page) : "accueil";
  const envId = Number(id) || store.envId;
  const moved = envId !== store.envId;
  update({ page, envId, dialog: null, pop: null, ...(moved ? { env: null } : {}) });
  if (moved && store.session?.name) refresh().catch(() => {});
}

export function go(page: Page, env = store.envId): void {
  const hash = page === "projet" || page === "applications" ? `#${page}/${env}` : `#${page}`;
  if (location.hash === hash) readHash();
  else location.hash = hash;
}
