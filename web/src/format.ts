// Dates and sentences. Everything is shown in the time zone of the browser.
const pad = (n: number) => String(n).padStart(2, "0");

export const hour = (at: number) => {
  const d = new Date(at);
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
};

/** Calendar days between two instants. */
export function daysBetween(from: number, to: number): number {
  const day = (t: number) => {
    const d = new Date(t);
    return Date.UTC(d.getFullYear(), d.getMonth(), d.getDate());
  };
  return Math.round((day(to) - day(from)) / 86_400_000);
}

const dayMonth = (at: number) => {
  const d = new Date(at);
  return `${pad(d.getDate())}/${pad(d.getMonth() + 1)}`;
};

/** "22:00" today, "25/12 · 22:00" another day. */
export const planLabel = (at: number, now = Date.now()) =>
  daysBetween(now, at) === 0 ? hour(at) : `${dayMonth(at)} · ${hour(at)}`;

/** "Aujourd’hui à 22:00" */
export function planSentence(at: number, now = Date.now()): string {
  const days = daysBetween(now, at);
  const day =
    days === 0
      ? "Aujourd’hui"
      : days === 1
        ? "Demain"
        : new Date(at).toLocaleDateString("fr-FR", { day: "numeric", month: "long" });
  return `${day} à ${hour(at)}`;
}

export function ago(at: number, now = Date.now()): string {
  const minutes = Math.floor((now - at) / 60_000);
  if (minutes < 1) return "À l’instant";
  if (minutes < 60) return `Il y a ${minutes} min`;
  const days = daysBetween(at, now);
  if (days === 0 || minutes < 360) return `Il y a ${Math.floor(minutes / 60)} h`;
  if (days === 1) return `Hier à ${hour(at)}`;
  if (days < 30) return `Il y a ${days} j`;
  return new Date(at).toLocaleDateString("fr-FR", { day: "numeric", month: "short", year: "numeric" });
}

/** The same, in the middle of a sentence. */
export const agoInline = (at: number, now = Date.now()) => {
  const text = ago(at, now);
  return text.charAt(0).toLowerCase() + text.slice(1);
};

export const moment = (at: number, now = Date.now()) =>
  daysBetween(at, now) === 0 ? hour(at) : `${dayMonth(at)} ${hour(at)}`;

export const count = (n: number, one: string, many = one + "s") => `${n} ${n > 1 ? many : one}`;

/** The restart offered first: the planned one, or the next 22:00. */
export function proposedPlan(planAt: number | undefined, now = Date.now()): number {
  if (planAt && planAt > now) return planAt;
  const d = new Date(now);
  d.setHours(22, 0, 0, 0);
  if (d.getTime() <= now) d.setDate(d.getDate() + 1);
  return d.getTime();
}

export const dateInput = (at: number) => {
  const d = new Date(at);
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
};

/** The instant of a date and an hour typed by the user, or null. */
export function instant(date: string, time: string): number | null {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !/^\d{2}:\d{2}/.test(time)) return null;
  const at = new Date(`${date}T${time}`).getTime();
  return Number.isNaN(at) ? null : at;
}

export const size = (bytes: number) =>
  bytes < 1_000_000 ? `${Math.max(1, Math.round(bytes / 1000))} ko` : `${(bytes / 1_000_000).toFixed(1).replace(".", ",")} Mo`;

/** "Firefox · macOS" from a User-Agent. */
export function device(agent: string): string {
  const browser = /Edg\//.test(agent) ? "Edge" : /Firefox\//.test(agent) ? "Firefox" : /Chrome\//.test(agent) ? "Chrome" : /Safari\//.test(agent) ? "Safari" : "Navigateur";
  const system = /iPhone|iPad/.test(agent) ? "iOS" : /Android/.test(agent) ? "Android" : /Mac OS X/.test(agent) ? "macOS" : /Windows/.test(agent) ? "Windows" : /Linux/.test(agent) ? "Linux" : "";
  return system ? `${browser} · ${system}` : browser;
}
