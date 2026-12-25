// Home, applications, audit trail and settings.
import type { VNode } from "preact";
import { useCallback, useEffect, useState } from "preact/hooks";
import { NAME } from "../brand";
import { ago, agoInline, count, device, moment, planLabel, size } from "../format";
import { Icon, Mark } from "../icons";
import { api, closeDialog, copy, go, loadSession, openDialog, refresh, say, stopLive, store, update, useStore } from "../store";
import { toggleTheme } from "../theme";
import type { Account, App, AuditEntry, Backups, EnvSummary, Environment, Project } from "../types";
import { Btn, CodeField, Entry, Field, Form, Note, PageHead, Panel, useAction, useNow } from "../ui";
import { Qr } from "./gate";
import { openNewProject } from "./project";
import { plans } from "../table";
import { openEdit, openSchedule } from "./variables";

/** Opens an environment, then does something in it. */
async function enter(env: number, then?: (env: Environment) => void): Promise<void> {
  go("projet", env);
  update({ envId: env });
  await refresh();
  if (then && store.env?.id === env) then(store.env);
}

const active = (apps: App[]) => apps.filter((a) => !a.revoked);

export function HomePage() {
  const { projects } = useStore();
  const now = useNow();
  if (!projects) return null;
  const all = projects.flatMap((p) => p.environments.map((e) => [p, e] as [Project, EnvSummary]));
  const issues: VNode[] = [];
  const later: VNode[] = [];
  for (const [p, e] of all) {
    const label = `${p.name} · ${e.name}`;
    for (const r of e.refused ?? []) {
      issues.push(
        <Entry key={"r" + r.id} title={<><Icon n="circle-alert" /> {r.name} refusée</>} sub={`${label}${r.app ? ` · ${r.app}` : ""} · ${r.reason}`}>
          <Btn onClick={() => enter(e.id, (env) => openEdit(env.variables.find((v) => v.id === r.id)))}>Examiner</Btn>
        </Entry>,
      );
    }
    for (const a of active(e.apps)) {
      if (a.connected) continue;
      issues.push(
        <Entry key={"a" + a.id} title={<><Icon n="unplug" /> {a.name}</>} sub={`${label} · ${a.seenAt ? `Déconnectée · vue ${agoInline(a.seenAt, now)}` : "Jamais connectée"}`}>
          <Btn onClick={() => go("applications", e.id)}>Vérifier</Btn>
        </Entry>,
      );
    }
    for (const r of plans(e)) {
      later.push(
        <Entry key={`p${e.id}-${r.app}`} title={<><Icon n="clock-3" /> {planLabel(r.at, now)} · {label}</>} sub={`${r.appName ? `${r.appName} seulement · ` : ""}${count(r.count, "modification")} en attente`}>
          <Btn onClick={() => enter(e.id, () => openSchedule(r.app))}>Gérer</Btn>
        </Entry>,
      );
    }
  }
  return (
    <>
      <PageHead title="Accueil" note="État des projets et prochains changements.">
        <Btn primary icon="plus" onClick={openNewProject}>
          Nouveau projet
        </Btn>
      </PageHead>
      <div class="split">
        <Panel title="À vérifier">{issues.length ? issues : <Note>Tout est en ordre.</Note>}</Panel>
        <Panel title="Redémarrages">{later.length ? later : <Note>Aucun redémarrage prévu.</Note>}</Panel>
      </div>
      <Panel title="Projets · Production">
        {projects.map((p) => {
          const e = p.environments[0]!;
          const apps = active(e.apps);
          const online = apps.filter((a) => a.connected).length;
          const well = online > 0 && online === apps.length;
          return (
            <button type="button" class="projectRow" key={p.id} onClick={() => go("projet", e.id)}>
              <Mark id={p.id - 1} />
              <strong>{p.name}</strong>
              <span>{apps.map((a) => a.name).join(" · ") || "Aucune application"}</span>
              <b class={well ? "alive" : ""}>
                <Icon n={well ? "radio" : "unplug"} />
                {online} / {apps.length}
              </b>
              <Icon n="chevron-right" />
            </button>
          );
        })}
        {!projects.length && <Note>Le coffre est vide. Crée un projet, puis importe un fichier .env ou ajoute une variable.</Note>}
      </Panel>
    </>
  );
}

// ---- applications ----

const command = "braise run -- ta-commande";
const settingsText = () => `BRAISE_URL=https://${location.host}\nBRAISE_TOKEN_FILE=/run/secrets/braise_token${store.session?.localCa ? "\nBRAISE_CA_FILE=/run/secrets/braise_ca.pem" : ""}`;

export function AppsPage() {
  const { env, projects } = useStore();
  const now = useNow();
  if (!projects) return null;
  if (!env) {
    return (
      <PageHead title="Applications" note="Crée d’abord un projet.">
        <Btn primary icon="plus" onClick={openNewProject}>
          Nouveau projet
        </Btn>
      </PageHead>
    );
  }
  const project = projects.find((p) => p.id === env.projectId);
  return (
    <>
      <PageHead title="Applications" note={`${env.project} · ${env.name}`}>
        <Btn primary icon="plus" onClick={() => openToken()}>
          Brancher une application
        </Btn>
      </PageHead>
      <div class="tools">
        <select aria-label="Projet" value={env.projectId} onChange={(e) => go("applications", projects.find((p) => p.id === Number(e.currentTarget.value))!.environments[0]!.id)}>
          {projects.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
        <select aria-label="Environnement" value={env.id} onChange={(e) => go("applications", Number(e.currentTarget.value))}>
          {project?.environments.map((e) => (
            <option key={e.id} value={e.id}>
              {e.name}
            </option>
          ))}
        </select>
      </div>
      {env.apps.map((a) => (
        <AppCard key={a.id} app={a} now={now} />
      ))}
      {!env.apps.length && <Note>Aucune application. Branche ton premier service.</Note>}
    </>
  );
}

function AppCard({ app, now }: { app: App; now: number }) {
  const signal = app.revoked
    ? "Jeton révoqué"
    : app.connected
      ? `Connectée${app.startedAt ? ` · démarrée ${agoInline(app.startedAt, now)}` : ""}`
      : app.seenAt
        ? `Déconnectée · vue ${agoInline(app.seenAt, now)}`
        : "Jamais connectée";
  const parts = [
    [app.applied, "appliquée"],
    [app.delivered, "transmise"],
    [app.working, "en cours"],
    [app.refused, "refusée"],
    [app.waiting, "en attente"],
  ] as const;
  const sums = parts.filter(([n]) => n > 0).map(([n, word]) => (word.startsWith("en ") ? `${n} ${word}` : count(n, word)));
  return (
    <article class="block">
      <div class="pageHead">
        <div>
          <h2>{app.name}</h2>
          <span class={"signal" + (app.connected ? " alive" : "")}>
            <Icon n={app.connected ? "radio" : "unplug"} />
            {signal}
          </span>
        </div>
        <Btn onClick={() => openRemoveApp(app)}>Retirer</Btn>
      </div>
      <div class="command">
        <code>{command}</code>
        <Btn icon="copy" onClick={() => copy(command, "Commande copiée")}>
          Copier
        </Btn>
      </div>
      {!app.revoked && <Entry title="Variables" sub={[...sums, app.own > 0 && `dont ${app.own} ${app.own > 1 ? "propres" : "propre"} à elle`].filter(Boolean).join(" · ") || "Aucune variable"} />}
      <Entry title={app.revoked ? "Jeton révoqué" : "Jeton · ••••••••"} sub={app.revoked ? "L’application ne peut plus lire ses variables." : `Créé ${agoInline(app.tokenAt, now)}. Visible uniquement à sa création.`}>
        <div class="lineup">
          {!app.revoked && <Btn onClick={() => openRevoke(app)}>Révoquer</Btn>}
          <Btn onClick={() => openToken(app)}>{app.revoked ? "Nouveau jeton" : "Renouveler"}</Btn>
        </div>
      </Entry>
    </article>
  );
}

function openToken(app?: App): void {
  const env = store.env!;
  openDialog(
    <Form
      title={app ? "Renouveler le jeton" : "Brancher une application"}
      submit={app ? "Renouveler" : "Créer le jeton"}
      onSubmit={async (data) => {
        const code = data.get("code");
        const name = String(data.get("name") ?? "").trim();
        const { token } = await api<{ token: string }>(app ? `/apps/${app.id}/token` : `/envs/${env.id}/apps`, app ? { code } : { name, code });
        openDialog(<Token token={token} />);
        await refresh();
      }}
    >
      {app ? <Note>Le jeton actuel de {app.name} ne marchera plus. L’application continue de tourner, mais il lui faudra le nouveau jeton pour recevoir la suite.</Note> : <Field label="Nom du service" name="name" class="mono" required maxLength={40} pattern="[a-z][a-z0-9\-]{1,39}" title="Des minuscules, des chiffres et des tirets" placeholder="atlas-api" />}
      <CodeField />
      <Note>Le jeton donne accès aux variables globales de {env.name} et à celles de cette application. Il ne sera affiché qu’une fois.</Note>
    </Form>,
  );
}

function Token({ token }: { token: string }) {
  const [copied, setCopied] = useState(false);
  return (
    <Form title="Copier le jeton" submit="J’ai terminé" cancel={null}>
      <Note>Ce jeton disparaîtra à la fermeture. Range-le dans un fichier secret, jamais dans un dépôt.</Note>
      <Field label="Jeton" class="mono" readOnly value={token} onFocus={(e) => e.currentTarget.select()} />
      <Btn icon="copy" onClick={async () => setCopied(await copy(token, "Jeton copié"))}>
        {copied ? "Jeton copié" : "Copier le jeton"}
      </Btn>
      <Note>Dans l’environnement de l’application :</Note>
      <code class="command">{settingsText()}</code>
      <Note>Puis démarre-la avec :</Note>
      <code class="command">{command}</code>
      {store.session?.localCa && (
        <Note>
          Le certificat du serveur est à télécharger ici :{" "}
          <a href="/ca.pem" download="braise_ca.pem">
            braise_ca.pem
          </a>
        </Note>
      )}
    </Form>
  );
}

const openRevoke = (app: App) =>
  openDialog(
    <Form
      title={`Révoquer ${app.name} ?`}
      submit="Révoquer"
      onSubmit={async () => {
        await api(`/apps/${app.id}/revoke`, {});
        closeDialog();
        say(`Jeton de ${app.name} révoqué`);
        await refresh();
      }}
    >
      <Note>La connexion est coupée tout de suite et la copie locale est effacée. L’application continue de tourner, mais ne pourra plus redémarrer sans nouveau jeton.</Note>
    </Form>,
  );

const openRemoveApp = (app: App) =>
  openDialog(
    <Form
      title={`Retirer ${app.name} ?`}
      submit="Retirer"
      onSubmit={async () => {
        await api(`/apps/${app.id}/delete`, {});
        closeDialog();
        await refresh();
      }}
    >
      <Note>Son jeton est révoqué et elle disparaît de la liste. Les variables globales ne changent pas.</Note>
      {app.own > 0 && (
        <div class="problem">
          <Icon n="circle-alert" /> {app.own > 1 ? `Ses ${app.own} variables propres seront effacées` : "Sa variable propre sera effacée"}. Rends globale d’abord ce que tu veux garder.
        </div>
      )}
    </Form>,
  );

// ---- audit trail ----

export function JournalPage() {
  const [text, setText] = useState("");
  const [action, setAction] = useState("");
  const [entries, setEntries] = useState<AuditEntry[] | null>(null);
  const [actions, setActions] = useState<string[]>([]);
  const [more, setMore] = useState(false);
  const { env } = useStore(); // redrawn, and read again, when something changes
  const read = useCallback(
    async (before = 0) => {
      const q = new URLSearchParams({ text: text.trim(), action });
      if (before) q.set("before", String(before));
      const r = await api<{ entries: AuditEntry[]; actions: string[] }>(`/audit?${q}`);
      setActions(r.actions);
      setMore(r.entries.length === 100);
      return r.entries;
    },
    [text, action],
  );
  useEffect(() => {
    let current = true;
    const t = setTimeout(
      () =>
        read().then(
          (list) => current && setEntries(list),
          (e) => say(e.message),
        ),
      text ? 200 : 0,
    );
    return () => {
      current = false;
      clearTimeout(t);
    };
  }, [read, env]);
  return (
    <>
      <PageHead title="Journal" note="Les lectures et les changements sont consignés sans leurs valeurs." />
      <div class="tools">
        <div class="search">
          <Icon n="search" />
          <input type="text" aria-label="Filtrer le journal" placeholder="Nom, auteur, projet…" value={text} onInput={(e) => setText(e.currentTarget.value)} />
        </div>
        <select aria-label="Action" value={action} onChange={(e) => setAction(e.currentTarget.value)}>
          <option value="">Toutes les actions</option>
          {actions.map((a) => (
            <option key={a}>{a}</option>
          ))}
        </select>
      </div>
      <div>
        {entries?.map((r) => (
          <div class="event" key={r.id}>
            <time dateTime={new Date(r.at).toISOString()}>{moment(r.at)}</time>
            <span>{r.actor}</span>
            <strong>{r.action}</strong>
            <code>{r.target}</code>
            <span>{r.project ? `${r.project}${r.env ? ` · ${r.env}` : ""}` : NAME}</span>
            {r.detail && <Note>{r.detail}</Note>}
          </div>
        ))}
        {entries && !entries.length && <Note>Aucune entrée correspondante.</Note>}
      </div>
      {more && entries && (
        <div class="tools">
          <Btn onClick={async () => setEntries([...entries, ...(await read(entries.at(-1)!.id))])}>Afficher la suite</Btn>
        </div>
      )}
    </>
  );
}

// ---- settings ----

const tabs = ["Compte", "Sécurité", "Sauvegardes"];

export function SettingsPage() {
  const [tab, setTab] = useState(0);
  const Body = [AccountTab, SecurityTab, BackupsTab][tab]!;
  return (
    <>
      <PageHead title="Réglages" note="Ton compte, ta sécurité et tes sauvegardes." />
      <div class="segment">
        {tabs.map((t, i) => (
          <button type="button" key={t} class={"btn" + (i === tab ? " chosen" : "")} aria-pressed={i === tab} onClick={() => setTab(i)}>
            {t}
          </button>
        ))}
      </div>
      <Body />
    </>
  );
}

function useRemote<T>(path: string): [T | null, () => Promise<void>] {
  const [data, setData] = useState<T | null>(null);
  const load = useCallback(async () => setData(await api<T>(path)), [path]);
  useEffect(() => {
    load().catch((e) => say(e.message));
  }, [load]);
  return [data, load];
}

function AccountTab() {
  const { session } = useStore();
  const { run, busy, alert } = useAction();
  return (
    <form
      class="form block settings"
      onSubmit={(e) => {
        e.preventDefault();
        const name = String(new FormData(e.currentTarget).get("name")).trim();
        void run(async () => {
          await api("/account/name", { name });
          update({ session: { ...store.session!, name } });
          say("Nom enregistré");
        });
      }}
    >
      {alert}
      <Field label="Nom affiché" name="name" required maxLength={45} defaultValue={session?.name} />
      <Entry title="Apparence" sub="Sombre ou claire">
        <Btn onClick={toggleTheme}>Changer le thème</Btn>
      </Entry>
      <Entry title="Mot de passe" sub="Les autres sessions seront fermées.">
        <Btn onClick={openPassword}>Changer</Btn>
      </Entry>
      <footer>
        <span class="note">
          {NAME} {session?.version}
        </span>
        <span class="grow" />
        <Btn primary submit disabled={busy}>
          Enregistrer
        </Btn>
      </footer>
    </form>
  );
}

const openPassword = () =>
  openDialog(
    <Form
      title="Changer le mot de passe"
      eyebrow="Sécurité"
      submit="Changer"
      onSubmit={async (data) => {
        if (data.get("next") !== data.get("again")) throw new Error("Les deux nouveaux mots de passe sont différents.");
        await api("/account/password", { current: data.get("current"), next: data.get("next"), code: data.get("code") });
        closeDialog();
        say("Mot de passe changé");
      }}
    >
      <Field label="Mot de passe actuel" name="current" type="password" autocomplete="current-password" required />
      <Field label="Nouveau mot de passe" name="next" type="password" autocomplete="new-password" minLength={12} required />
      <Field label="Encore une fois" name="again" type="password" autocomplete="new-password" minLength={12} required />
      <CodeField />
    </Form>,
  );

function SecurityTab() {
  const { session } = useStore();
  const [account, load] = useRemote<Account>("/account");
  const { run, alert } = useAction();
  if (!account) return null;
  const others = account.sessions.filter((s) => !s.current);
  return (
    <div class="form block settings">
      {alert}
      <Entry title="Double authentification" sub="Activée · Code à six chiffres">
        <Btn onClick={openNewTotp}>Changer de téléphone</Btn>
      </Entry>
      <Entry title="Codes de secours" sub={`${count(account.recoveryLeft, "code")} encore ${account.recoveryLeft > 1 ? "valables" : "valable"}`}>
        <Btn onClick={() => openRecovery(load)}>Renouveler</Btn>
      </Entry>
      {account.sessions.map((s) => (
        <Entry key={s.id} title={s.current ? "Session actuelle" : "Autre session"} sub={`${device(s.agent)} · ${s.ip} · ${s.current ? "Cet appareil" : ago(s.seenAt)}`}>
          {s.current && <Btn onClick={logout}>Se déconnecter</Btn>}
        </Entry>
      ))}
      {others.length > 0 && (
        <Btn
          onClick={() =>
            run(async () => {
              await api("/account/logout-others", {});
              await load();
              say("Autres sessions fermées");
            })
          }
        >
          Fermer les autres sessions
        </Btn>
      )}
      {session?.localCa && (
        <Entry title="Certificat du serveur" sub="À installer sur tes appareils pour que le navigateur reconnaisse cette page.">
          <a class="btn" href="/ca.pem" download="braise_ca.pem">
            Télécharger
          </a>
        </Entry>
      )}
    </div>
  );
}

export async function logout(): Promise<void> {
  stopLive();
  await api("/logout", {}).catch(() => {});
  update({ session: null, projects: null, env: null, envId: 0, dialog: null, pop: null, toast: null });
  location.hash = "";
  await loadSession();
}

const openRecovery = (done: () => Promise<void>) =>
  openDialog(
    <Form
      title="Renouveler les codes de secours"
      eyebrow="Sécurité"
      submit="Renouveler"
      onSubmit={async (data) => {
        const { recovery } = await api<{ recovery: string[] }>("/account/recovery", { code: data.get("code") });
        openDialog(
          <Form title="Codes de secours" eyebrow="Sécurité" submit="Je les ai notés" cancel={null}>
            <RecoveryCodes codes={recovery} />
          </Form>,
        );
        await done();
      }}
    >
      <Note>Les anciens codes ne marcheront plus.</Note>
      <CodeField />
    </Form>,
  );

export function RecoveryCodes({ codes }: { codes: string[] }) {
  return (
    <>
      <Note>Chaque code remplace une fois ton téléphone. Garde-les hors de cet ordinateur : ils ne seront plus affichés.</Note>
      <ul class="codes">
        {codes.map((c) => (
          <li key={c}>{c}</li>
        ))}
      </ul>
      <Btn icon="copy" onClick={() => copy(codes.join("\n"), "Codes copiés")}>
        Copier les codes
      </Btn>
    </>
  );
}

const openNewTotp = () =>
  openDialog(
    <Form
      title="Changer de téléphone"
      eyebrow="Sécurité"
      submit="Continuer"
      onSubmit={async (data) => {
        const totp = await api<{ secret: string; qr: string[] }>("/account/totp/start", { password: data.get("password"), code: data.get("code") });
        openDialog(
          <Form
            title="Associer le nouveau téléphone"
            eyebrow="Sécurité"
            submit="Associer"
            onSubmit={async (d) => {
              await api("/account/totp/finish", { code: d.get("code") });
              closeDialog();
              say("Nouveau téléphone associé");
            }}
          >
            <Qr rows={totp.qr} secret={totp.secret} />
            <CodeField label="Code affiché par le nouveau téléphone" />
          </Form>,
        );
      }}
    >
      <Field label="Mot de passe" name="password" type="password" autocomplete="current-password" required />
      <CodeField label="Code actuel" />
    </Form>,
  );

function BackupsTab() {
  const [data, load] = useRemote<Backups>("/backups");
  const { run, busy, alert } = useAction();
  const now = useNow();
  if (!data) return null;
  const files = data.files ?? [];
  return (
    <form
      class="form block settings"
      onSubmit={(e) => {
        e.preventDefault();
        const form = new FormData(e.currentTarget);
        void run(async () => {
          await api("/backups/settings", { enabled: form.get("enabled") === "on", time: form.get("time"), timezone: Intl.DateTimeFormat().resolvedOptions().timeZone });
          await load();
          say("Sauvegardes enregistrées");
        });
      }}
    >
      {alert}
      <label class="checkline">
        <input name="enabled" type="checkbox" defaultChecked={data.settings.enabled} />
        Sauvegarde automatique
      </label>
      <Field label="Heure locale" name="time" type="time" required defaultValue={data.settings.time} />
      <Note>Une copie chiffrée chaque jour, les quatorze dernières sont gardées. La clé principale n’est pas dedans : garde-la à part, sans elle une sauvegarde est illisible.</Note>
      <Entry title="Dernière sauvegarde" sub={files[0] ? `${ago(files[0].at, now)} · ${size(files[0].size)} · ${count(files.length, "copie")}` : "Aucune pour l’instant"}>
        <Btn
          disabled={busy}
          onClick={() =>
            run(async () => {
              await api("/backups/run", {});
              await load();
              say("Sauvegarde terminée");
            })
          }
        >
          Sauvegarder maintenant
        </Btn>
      </Entry>
      <footer>
        <span class="grow" />
        <Btn primary submit disabled={busy}>
          Enregistrer
        </Btn>
      </footer>
    </form>
  );
}
