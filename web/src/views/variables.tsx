// Dialogs about variables: edit, schedule, import, reveal, compare.
import { useEffect, useState } from "preact/hooks";
import { count, dateInput, hour, instant, moment, planLabel, planSentence, proposedPlan } from "../format";
import { Icon } from "../icons";
import { api, closeDialog, expect, openDialog, refresh, say, store } from "../store";
import { keyOf, labelOf, planAt, receivers } from "../table";
import type { Change, Environment, ImportRow, Revealed, Variable, Version, When } from "../types";
import { Btn, CodeField, Entry, Field, Form, Kind, Note, ValueField, download } from "../ui";

export interface Draft {
  app?: number;
  value?: string;
  hot?: boolean;
  description?: string;
  name?: string;
}

const secondsShown = 20;

const appName = (env: Environment, app: number) => env.apps.find((a) => a.id === app)?.name ?? "";

async function save(env: Environment, app: number, changes: Change[], when: When): Promise<void> {
  await api(`/envs/${env.id}/changes`, { app, changes, when });
  await saved(env, app, changes, when);
}

/** Closes the dialog and follows the changes until the applications answer. */
async function saved(env: Environment, app: number, changes: { name: string; hot: boolean }[], when: When): Promise<void> {
  const nowApplied = "now" in when ? changes : changes.filter((c) => c.hot);
  expect(env.id, nowApplied.map((c) => keyOf({ app, name: c.name })));
  closeDialog();
  if ("at" in when) say(`Redémarrage prévu · ${planLabel(when.at as number)}`);
  await refresh();
}

/** Saves live changes at once, and asks when for the others. */
function submit(env: Environment, app: number, changes: Change[], back: () => void): unknown {
  if (changes.every((c) => c.hot)) return save(env, app, changes, {});
  if (receivers(env, app).length === 0) return save(env, app, changes, { now: true });
  openDialog(<Schedule env={env} app={app} changes={changes} back={back} send={(when) => save(env, app, changes, when)} />);
}

/** Who receives a variable: every application, or one. */
function LevelField({ env, app, onPick, label = "Pour" }: { env: Environment; app: number; onPick: (app: number) => void; label?: string }) {
  if (!env.apps.length) return null;
  return (
    <label class="field">
      {label}
      <select aria-label={label} value={app} onChange={(e) => onPick(Number(e.currentTarget.value))}>
        <option value={0}>Toutes les applications (globale)</option>
        {env.apps.map((a) => (
          <option key={a.id} value={a.id}>
            {a.name} seulement
          </option>
        ))}
      </select>
    </label>
  );
}

const Overrides = ({ name }: { name: string }) => (
  <Note>
    <code>{name}</code> existe aussi en globale. Cette application recevra la sienne.
  </Note>
);

export const openEdit = (v?: Variable, draft?: Draft) => openDialog(<Edit v={v} draft={draft} />);

function Edit({ v, draft = {} }: { v?: Variable; draft?: Draft }) {
  const env = store.env!;
  const [app, setApp] = useState(draft.app ?? v?.app ?? 0);
  const [hot, setHot] = useState(draft.hot ?? v?.hot ?? true);
  const [value, setValue] = useState(draft.value ?? "");
  const [empty, setEmpty] = useState(false);
  const [name, setName] = useState(draft.name ?? "");
  const [description, setDescription] = useState(draft.description ?? v?.description ?? "");
  const current: Draft = { app, value, hot, description, name };
  const keeps = value === "" && !empty;

  const send = () => {
    if (!v && env.variables.some((x) => x.app === app && x.name === name)) throw new Error("Ce nom existe déjà.");
    if (!v && keeps) throw new Error("Indique une valeur, ou coche « Valeur vide ».");
    const change: Change = { name: v?.name ?? name, value: keeps ? null : value, hot, description };
    // Only the description or the way to apply it changed: nothing to restart for.
    if (v && keeps) return save(env, app, [change], {});
    return submit(env, app, [change], () => openEdit(v, current));
  };
  return (
    <Form title={v?.name ?? "Nouvelle variable"} eyebrow={v && env.apps.length ? v.appName || "Globale" : undefined} submit={hot || receivers(env, app).length === 0 || (v && keeps) ? "Enregistrer" : "Choisir l’heure"} onSubmit={send}>
      {v?.state === "refused" && (
        <div class="problem">
          <Icon n="circle-x" /> {v.reason} L’ancienne valeur a été rétablie.
        </div>
      )}
      {v?.state === "waiting" && planAt(env, app) && <div class="problem">Changement prévu · {planLabel(planAt(env, app)!)}. La valeur actuelle reste active.</div>}
      {!v && <Field label="Nom" class="mono" required maxLength={64} pattern="[A-Za-z_][A-Za-z0-9_]*" placeholder="LOG_LEVEL" spellcheck={false} value={name} onInput={(e) => setName(e.currentTarget.value.trim())} />}
      {!v && <LevelField env={env} app={app} onPick={setApp} />}
      {app !== 0 && env.variables.some((x) => !x.app && x.name === (v?.name ?? name)) && <Overrides name={v?.name ?? name} />}
      {!!v?.hiddenFor?.length && <Note>{v.hiddenFor.join(", ")} : ce changement ne compte pas, une valeur propre la remplace.</Note>}
      <ValueField label="Nouvelle valeur" name="value" placeholder={v ? "Laisse vide pour garder la valeur actuelle" : "info"} value={value} onInput={(e) => setValue(e.currentTarget.value)} autofocus={!!v} />
      {value === "" && (
        <label class="checkline">
          <input type="checkbox" checked={empty} onChange={(e) => setEmpty(e.currentTarget.checked)} />
          Valeur vide
        </label>
      )}
      <Field label="Description" maxLength={180} placeholder="Usage de la variable" value={description} onInput={(e) => setDescription(e.currentTarget.value)} />
      <fieldset>
        <legend>Prise en compte</legend>
        {[true, false].map((h) => (
          <label class="choice" key={String(h)}>
            <input name="apply" type="radio" checked={hot === h} onChange={() => setHot(h)} />
            <Kind hot={h} />
            <small>{h ? "Sans coupure" : "Choisir l’heure"}</small>
          </label>
        ))}
      </fieldset>
      {hot && <Note>À chaud, l’application doit relire la variable pendant qu’elle tourne. Sinon, choisis le redémarrage.</Note>}
      {v && <Past v={v} draft={current} />}
    </Form>
  );
}

const statusNames: Record<string, string> = { superseded: "Remplacée", refused: "Refusée", cancelled: "Abandonnée" };

function Past({ v, draft }: { v: Variable; draft: Draft }) {
  const [versions, setVersions] = useState<Version[] | null>(null);
  const [all, setAll] = useState(false);
  useEffect(() => {
    api<Version[]>(`/variables/${v.id}/versions`).then(setVersions, () => setVersions([]));
  }, [v.id]);
  const old = versions?.filter((x) => x.status !== "active" && x.status !== "pending") ?? [];
  if (!old.length) return null;
  return (
    <section class="past">
      <h3>Historique</h3>
      {(all ? old : old.slice(0, 3)).map((x) => (
        <Entry key={x.id} title={`${x.removal ? "Suppression" : "Version"} · ${moment(x.createdAt)}`} sub={[x.author, statusNames[x.status], x.reason].filter(Boolean).join(" · ")}>
          {!x.removal && <Btn onClick={() => openDialog(<Compare v={v} version={x} draft={draft} />)}>Comparer</Btn>}
        </Entry>
      ))}
      {old.length > 3 && !all && (
        <button type="button" class="linkbtn" onClick={() => setAll(true)}>
          Voir les {old.length} versions
        </button>
      )}
    </section>
  );
}

/** Closes the dialog after a while: a value does not stay on screen. */
function useHiding() {
  useEffect(() => {
    const t = setTimeout(closeDialog, secondsShown * 1000);
    return () => clearTimeout(t);
  }, []);
}

function Compare({ v, version, draft }: { v: Variable; version: Version; draft: Draft }) {
  return (
    <Form
      title="Confirmer ton identité"
      submit="Comparer"
      onSubmit={async (data) => {
        const r = await api<Revealed>(`/variables/${v.id}/reveal`, { code: data.get("code"), version: version.id });
        openDialog(<Compared v={v} version={version} read={r} draft={draft} />);
      }}
    >
      <Note>
        Accès à <code>{labelOf(v)}</code>. Cette lecture sera inscrite au journal.
      </Note>
      <CodeField />
    </Form>
  );
}

function Compared({ v, version, read, draft }: { v: Variable; version: Version; read: Revealed; draft: Draft }) {
  useHiding();
  const back = () => openEdit(v, draft);
  return (
    <Form title="Comparer les versions" submit="Reprendre cette valeur" cancel={null} left={<Btn onClick={back}>Retour</Btn>} onSubmit={() => openEdit(v, { ...draft, value: read.other ?? "" })}>
      <ValueField label="Valeur active" readOnly value={read.active ?? ""} />
      <ValueField label={`Version du ${moment(version.createdAt)}`} readOnly value={read.other ?? ""} />
      <Note>Le retour prépare une modification à confirmer. Masquage automatique dans {secondsShown} secondes.</Note>
    </Form>
  );
}

export const openReveal = (v: Variable) =>
  openDialog(
    <Form
      title="Confirmer ton identité"
      submit="Afficher"
      onSubmit={async (data) => {
        const r = await api<Revealed>(`/variables/${v.id}/reveal`, { code: data.get("code") });
        openDialog(<Shown read={r} />);
      }}
    >
      <Note>
        Accès à <code>{labelOf(v)}</code>. Cette lecture sera inscrite au journal.
      </Note>
      <CodeField />
    </Form>,
  );

function Shown({ read }: { read: Revealed }) {
  useHiding();
  return (
    <Form title={read.name} submit="Masquer" cancel={null}>
      {read.active !== null && <ValueField label="Valeur active" readOnly value={read.active} />}
      {read.pending !== null && <ValueField label={`En attente${read.planAt ? ` · ${planLabel(read.planAt)}` : ""}`} readOnly value={read.pending} />}
      <Note>Masquage automatique dans {secondsShown} secondes.</Note>
    </Form>
  );
}

export function openRemove(v: Variable): void {
  const env = store.env!;
  // The global value takes over, the way it always applies.
  const global = v.overrides ? env.variables.find((x) => !x.app && x.name === v.name) : undefined;
  const hot = global?.hot ?? v.hot;
  const change: Change = { name: v.name, value: null, hot, delete: true };
  const [who, keep] = v.app ? [`${v.appName} ne la recevra plus`, `${v.appName} la gardera`] : ["Les applications ne la recevront plus", "Les applications la garderont"];
  openDialog(
    <Form title={`Supprimer ${v.name} ?`} eyebrow={v.appName} submit={hot || receivers(env, v.app).length === 0 ? "Supprimer" : "Choisir l’heure"} onSubmit={() => submit(env, v.app, [change], () => openRemove(v))}>
      <Note>{hot ? `${who}, dès maintenant.` : `${keep} jusqu’au redémarrage.`}</Note>
      {global && <Note>Elle recevra ensuite la valeur globale du même nom.</Note>}
    </Form>,
  );
}

export const openMove = (v: Variable) => openDialog(<Move v={v} />);

function Move({ v }: { v: Variable }) {
  const env = store.env!;
  const free = env.apps.filter((a) => !v.hiddenFor?.includes(a.name));
  const [to, setTo] = useState(free[0]?.id ?? 0);
  const app = v.app || to;
  const holders = env.variables.filter((x) => x.app && x.name === v.name && x.hasValue).map((x) => x.app);
  const others = receivers(env, 0).filter((a) => a.id !== app && !holders.includes(a.id));
  const names = others.map((a) => a.name).join(", ");
  const direct = v.hot || !others.length;
  const send = async (when: When) => {
    await api(`/variables/${v.id}/move`, { app: v.app ? 0 : to, when });
    closeDialog();
    say("at" in when ? `Déplacement prévu · ${planLabel(when.at as number)}` : v.app ? `${v.name} est globale` : `${v.name} est réservée à ${appName(env, to)}`);
    await refresh();
  };
  const submitMove = () => {
    if (direct) return send({});
    openDialog(<Schedule env={env} app={0} changes={[{ name: v.name, hot: false }]} back={() => openMove(v)} send={send} />);
  };
  return (
    <Form title={v.app ? `Rendre ${v.name} globale ?` : `Réserver ${v.name}`} eyebrow={v.appName || "Globale"} submit={direct ? (v.app ? "Rendre globale" : "Réserver") : "Choisir l’heure"} disabled={!app} onSubmit={submitMove}>
      {v.app ? (
        <div class="problem">
          <Icon n="circle-alert" /> Toutes les applications de {env.name} recevront cette valeur{names && `, donc aussi ${names}`}. Celles que tu brancheras plus tard aussi.
        </div>
      ) : (
        <>
          <label class="field">
            Application
            <select aria-label="Application" value={to} onChange={(e) => setTo(Number(e.currentTarget.value))}>
              {free.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.name}
                </option>
              ))}
            </select>
          </label>
          <Note>{names ? `${names} : plus d’accès à cette variable${v.hot ? ", dès maintenant" : " après le redémarrage"}. La valeur déjà reçue reste connue : change-la si elle est secrète.` : "Aucune autre application ne la reçoit."}</Note>
        </>
      )}
      <Note>{appName(env, app)} garde sa valeur.</Note>
    </Form>
  );
}

// ---- planned restart ----

export function openSchedule(app = 0): void {
  const env = store.env!;
  openDialog(
    <Schedule
      env={env}
      app={app}
      changes={[]}
      send={async (when) => {
        const waiting = env.variables.filter((v) => v.app === app && v.state === "waiting");
        await api(`/envs/${env.id}/plan`, { ...when, app });
        await saved(env, app, waiting.map((v) => ({ name: v.name, hot: false })), when);
      }}
    />,
  );
}

interface ScheduleProps {
  env: Environment;
  app: number;
  changes: { name: string; hot: boolean }[];
  back?: () => void;
  send: (when: When) => Promise<void>;
}

/** A restart already planned at the other level: at the same time, there is a single interruption. */
const nearby = (env: Environment, app: number) => (app ? env.planAt : env.apps.map((a) => a.planAt ?? 0).filter(Boolean).sort()[0]);

function Schedule({ env, app, changes, back, send }: ScheduleProps) {
  const [choice, setChoice] = useState<"now" | "proposed" | "exact">("proposed");
  const [proposed] = useState(() => proposedPlan(planAt(env, app) ?? nearby(env, app)));
  const waiting = env.variables.filter((v) => v.app === app && v.state === "waiting" && !changes.some((c) => c.name === v.name));
  const names = [...waiting.map((v) => v.name), ...changes.filter((c) => !c.hot).map((c) => c.name)];
  const live = changes.filter((c) => c.hot).length;
  return (
    <Form
      title="Redémarrage groupé"
      eyebrow={app ? appName(env, app) : undefined}
      submit={changes.length ? "Confirmer" : "Enregistrer"}
      cancel={null}
      left={back ? <Btn onClick={back}>Retour</Btn> : <Btn onClick={() => openCancel(env, app, names.length)}>Annuler le groupe</Btn>}
      onSubmit={(data) => {
        if (choice === "now") return send({ now: true });
        const at = choice === "proposed" ? proposed : instant(String(data.get("day")), String(data.get("hour")));
        if (!at || at <= Date.now()) throw new Error("Choisis une date et une heure futures.");
        return send({ at });
      }}
    >
      <Note>
        Une seule interruption pour {count(names.length, "changement")}. Les valeurs actuelles restent actives jusque-là.{app !== 0 && ` Seule ${appName(env, app)} redémarre.`}
      </Note>
      <div class="chips">
        {names.map((n) => (
          <code key={n}>{n}</code>
        ))}
      </div>
      {live > 0 && <Note>{live} à chaud dès la confirmation.</Note>}
      <fieldset>
        <legend>Heure locale</legend>
        {(
          [
            ["now", "Maintenant"],
            ["proposed", planSentence(proposed)],
            ["exact", "Date et heure précises"],
          ] as const
        ).map(([key, label]) => (
          <label class="choice" key={key}>
            <input type="radio" name="when" checked={choice === key} onChange={() => setChoice(key)} />
            {label}
          </label>
        ))}
      </fieldset>
      <div class="split" hidden={choice !== "exact"}>
        <Field label="Date" type="date" name="day" min={dateInput(Date.now())} defaultValue={dateInput(proposed)} />
        <Field label="Heure" type="time" name="hour" defaultValue={hour(proposed)} />
      </div>
    </Form>
  );
}

const openCancel = (env: Environment, app: number, n: number) =>
  openDialog(
    <Form
      title="Annuler le redémarrage ?"
      submit="Abandonner les changements"
      cancel="Conserver"
      onSubmit={async () => {
        await api(`/envs/${env.id}/plan/cancel`, { app });
        closeDialog();
        say("Redémarrage annulé");
        await refresh();
      }}
    >
      <Note>{n > 1 ? `Les ${n} changements en attente seront abandonnés.` : "Le changement en attente sera abandonné."} Les valeurs actives seront conservées.</Note>
    </Form>,
  );

// ---- import and export ----

export const openImport = (text = "", app = 0) => openDialog(<Import text={text} app={app} wide />);

function Import({ text, app: first }: { text: string; app: number; wide: boolean }) {
  const env = store.env!;
  const [app, setApp] = useState(first);
  const [raw, setRaw] = useState(text);
  const [error, setError] = useState("");
  const load = async (file: File | undefined) => {
    if (!file) return;
    if (file.size > 256 * 1024) return setError("Fichier trop volumineux, 256 ko au plus.");
    setError("");
    setRaw(await file.text());
  };
  return (
    <Form
      title="Importer un .env"
      submit="Prévisualiser"
      onSubmit={async () => {
        const rows = await api<ImportRow[]>(`/envs/${env.id}/import/preview`, { app, text: raw });
        if (!rows.length) throw new Error("Aucune variable dans ce texte.");
        openDialog(<Preview env={env} app={app} text={raw} rows={rows} wide />);
      }}
    >
      <label
        class="drop"
        onDragOver={(e) => e.preventDefault()}
        onDrop={(e) => {
          e.preventDefault();
          void load(e.dataTransfer?.files[0]);
        }}
      >
        <Icon n="upload" /> Dépose un fichier ou clique pour le choisir
        <input type="file" aria-label="Choisir le fichier .env" onChange={(e) => load(e.currentTarget.files?.[0])} />
      </label>
      {error && <div class="problem">{error}</div>}
      <label class="field">
        Ou colle les lignes
        <textarea class="mono" rows={7} placeholder="LOG_LEVEL=debug" required spellcheck={false} autocomplete="off" value={raw} onInput={(e) => setRaw(e.currentTarget.value)} />
      </label>
      <LevelField label="Ranger les variables pour" env={env} app={app} onPick={setApp} />
      <Note>Rien ne sera modifié avant la confirmation.</Note>
    </Form>
  );
}

const rowLabels: Record<ImportRow["status"], string> = {
  new: "Nouvelle",
  changed: "Modifiée",
  same: "Inchangée",
  unreadable: "Illisible",
  duplicate: "Doublon, la dernière ligne compte",
  reserved: "Nom réservé à Braise",
};

function Preview({ env, app, text, rows }: { env: Environment; app: number; text: string; rows: ImportRow[]; wide: boolean }) {
  const valid = rows.filter((r) => r.status === "new" || r.status === "changed");
  const [hot, setHot] = useState(() => new Set(valid.filter((r) => r.hot).map((r) => r.name)));
  const back = () => openImport(text, app);
  const again = () => openDialog(<Preview env={env} app={app} text={text} rows={rows} wide />);
  const send = async (when: When) => {
    await api(`/envs/${env.id}/import`, { app, text, hot: [...hot], when });
    await saved(env, app, valid.map((r) => ({ name: r.name, hot: hot.has(r.name) })), when);
  };
  const cold = valid.length > hot.size && receivers(env, app).length > 0;
  return (
    <Form
      title="Aperçu de l’import"
      eyebrow={env.apps.length ? appName(env, app) || "Globales" : undefined}
      submit={cold ? "Choisir l’heure" : "Confirmer"}
      disabled={!valid.length}
      cancel={null}
      left={<Btn onClick={back}>Retour</Btn>}
      onSubmit={() => {
        if (!cold) return send(valid.length > hot.size ? { now: true } : {});
        openDialog(<Schedule env={env} app={app} changes={valid.map((r) => ({ name: r.name, hot: hot.has(r.name) }))} back={again} send={send} />);
      }}
    >
      <Note>
        {count(valid.length, "changement")} sur {count(rows.length, "ligne")}. Les lignes inchangées ou illisibles seront ignorées.
      </Note>
      <label class="checkline">
        <input
          type="checkbox"
          disabled={!valid.length}
          checked={!!valid.length && hot.size === valid.length}
          indeterminate={hot.size > 0 && hot.size < valid.length}
          onChange={(e) => setHot(new Set(e.currentTarget.checked ? valid.map((r) => r.name) : []))}
        />
        Tout appliquer à chaud
      </label>
      <div class="preview">
        {rows.map((r) => (
          <div class="importRow" key={r.line}>
            <code>{r.name || `Ligne ${r.line}`}</code>
            <span>
              {rowLabels[r.status]}
              {r.overrides && " · remplace la globale"}
              {r.reference && " · contient ${…}, gardé tel quel"}
            </span>
            {valid.includes(r) ? (
              <label>
                <input
                  type="checkbox"
                  checked={hot.has(r.name)}
                  onChange={(e) => {
                    const next = new Set(hot);
                    if (e.currentTarget.checked) next.add(r.name);
                    else next.delete(r.name);
                    setHot(next);
                  }}
                />{" "}
                À chaud
              </label>
            ) : (
              <span>Ignorée</span>
            )}
          </div>
        ))}
      </div>
      <Note>À chaud seulement si l’application relit la variable pendant qu’elle tourne. Les autres partiront au redémarrage.</Note>
    </Form>
  );
}

export function openExport(): void {
  const env = store.env!;
  openDialog(
    <Form
      title="Exporter en .env"
      submit="Télécharger"
      onSubmit={async (data) => {
        const app = Number(data.get("app") ?? 0);
        const { text } = await api<{ text: string }>(`/envs/${env.id}/export`, { app, code: data.get("code") });
        download(`${env.project}-${env.name}${app ? `-${appName(env, app)}` : ""}.env`.toLowerCase().normalize("NFD").replace(/[^a-z0-9.-]/g, ""), text);
        closeDialog();
      }}
    >
      {env.apps.length > 0 && (
        <label class="field">
          Contenu
          <select name="app" aria-label="Contenu">
            <option value={0}>Les variables globales</option>
            {env.apps.map((a) => (
              <option key={a.id} value={a.id}>
                Tout ce que reçoit {a.name}
              </option>
            ))}
          </select>
        </label>
      )}
      <Note>Le fichier contiendra les valeurs en clair. L’export sera inscrit au journal.</Note>
      <CodeField />
    </Form>,
  );
}
