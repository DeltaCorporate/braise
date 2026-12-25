// The table of variables of one environment.
import { useLayoutEffect, useRef, useState } from "preact/hooks";
import { ago, count, planLabel } from "../format";
import { Icon } from "../icons";
import { api, closeDialog, copy, go, openDialog, refresh, store, useStore } from "../store";
import { everything, filtered, keyOf, labelOf, planAt, plans, select, states, type Order, type View } from "../table";
import type { Variable } from "../types";
import { Btn, CodeField, Field, Form, Kind, Message, Note, Option, StateButton, stateIcons, stateNames, togglePop, useNow } from "../ui";
import { openEdit, openExport, openImport, openMove, openRemove, openReveal, openSchedule } from "./variables";

const orders: [Order, string][] = [
  ["name", "Nom"],
  ["type", "Type"],
  ["state", "État"],
  ["time", "Modification"],
];

const densityKey = "braise-dense";

function details(el: HTMLElement, v: Variable): void {
  if (v.state === "waiting") return openSchedule(v.app);
  const away = v.apps.filter((a) => !a.online);
  const texts: Record<string, string> = {
    applied: "La valeur active est confirmée.",
    delivered: "La nouvelle valeur est remise, mais l’application n’a pas dit qu’elle l’a relue. Si elle ne relit pas cette variable pendant qu’elle tourne, passe-la « Au redémarrage ».",
    saved: v.hiddenFor?.length ? "Chaque application a sa propre valeur pour cette variable." : "Aucune application ne la reçoit pour l’instant.",
    working: away.length ? "En attente de connexion. La nouvelle valeur sera transmise dès que l’application sera disponible." : "La demande a été envoyée. La confirmation est en cours.",
    refused: `${v.reason ?? ""} L’ancienne valeur a été rétablie.`,
  };
  togglePop(
    el,
    <Message title={<code>{v.name}</code>}>
      {v.appName && <p>Propre à {v.appName}.</p>}
      <p>{texts[v.state]}</p>
      {v.apps.map((a) => (
        <div class="line" key={a.app}>
          <code>{a.app}</code>
          <span>{a.online || a.state !== "working" ? stateNames[a.state] : "Déconnectée"}</span>
        </div>
      ))}
    </Message>,
  );
}

/** Where a variable lives, in words. */
function Level({ v }: { v: Variable }) {
  return (
    <small class={"level" + (v.app ? " own" : "")}>
      {v.app ? v.appName : "Globale"}
      {v.overrides && " · remplace la globale"}
      {!!v.hiddenFor?.length && ` · sauf ${v.hiddenFor.join(", ")}`}
    </small>
  );
}

export function ProjectPage() {
  const { env, projects, flash } = useStore();
  const now = useNow();
  const [view, setView] = useState<View>(everything);
  const [picked, setPicked] = useState(new Set<number>());
  const [last, setLast] = useState(-1);
  const [dense, setDense] = useState(localStorage.getItem(densityKey) === "1");
  const grid = useRef<HTMLElement>(null);
  const search = useRef<HTMLInputElement>(null);
  const every = useRef<HTMLInputElement>(null);

  const change = (next: Partial<View>) => {
    setView({ ...view, ...next });
    setPicked(new Set());
    setLast(-1);
    if (grid.current) grid.current.scrollTop = 0;
  };
  useLayoutEffect(() => change(everything), [env?.id]);
  useLayoutEffect(() => {
    document.body.classList.toggle("dense", dense);
    return () => document.body.classList.remove("dense");
  }, [dense]);

  const list = env ? select(env.variables, view) : [];
  const pick = (index: number, checked: boolean, range: boolean) => {
    const next = new Set(picked);
    const from = range && last >= 0 ? last : index;
    for (const v of list.slice(Math.min(index, from), Math.max(index, from) + 1)) {
      if (checked) next.add(v.id);
      else next.delete(v.id);
    }
    setPicked(next);
    setLast(index);
  };

  useLayoutEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (store.dialog || store.pop || document.getElementById("main")?.inert) return;
      const target = e.target as HTMLElement;
      if (e.key === "Escape") {
        if (picked.size) setPicked(new Set());
        else if (filtered(view)) change({ ...everything, order: view.order, asc: view.asc });
        else search.current?.blur();
        return;
      }
      if (e.key === "/" && target !== search.current && !target.matches("input:not([type=checkbox]),textarea,select")) {
        e.preventDefault();
        search.current?.focus();
        search.current?.select();
        return;
      }
      if (target === search.current && (e.key === "ArrowDown" || e.key === "Enter")) {
        e.preventDefault();
        grid.current?.querySelector<HTMLElement>("tbody .key")?.focus();
        return;
      }
      const row = target.closest<HTMLTableRowElement>("tbody tr");
      if (!row) return;
      if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        const next = (e.key === "ArrowDown" ? row.nextElementSibling : row.previousElementSibling) as HTMLTableRowElement | null;
        next?.cells[target.closest("td")!.cellIndex]?.querySelector<HTMLElement>("button,input")?.focus();
      }
      if (e.key === " " && target.classList.contains("key")) {
        e.preventDefault();
        pick(row.sectionRowIndex, !picked.has(list[row.sectionRowIndex]!.id), e.shiftKey);
      }
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  });

  useLayoutEffect(() => {
    if (every.current) every.current.indeterminate = picked.size > 0 && picked.size < list.length;
  });

  if (!env) return <div class="content" />;
  const siblings = projects?.find((p) => p.id === env.projectId)?.environments ?? [];
  const restarts = plans({ ...env, pending: env.variables.filter((v) => !v.app && v.state === "waiting").length });
  const [restart] = restarts;
  const leveled = env.variables.some((v) => v.app);
  const levelName = view.app === null ? "" : view.app ? (env.apps.find((a) => a.id === view.app)?.name ?? "") : "Globales";

  const levelMenu = (el: HTMLElement) =>
    togglePop(
      el,
      <>
        <Option active={view.app === null} onPick={() => change({ app: null })}>
          Toutes les variables
        </Option>
        <Option active={view.app === 0} onPick={() => change({ app: 0 })}>
          Globales
        </Option>
        <hr />
        <div class="label">Propres à</div>
        {env.apps.map((a) => (
          <Option key={a.id} active={view.app === a.id} onPick={() => change({ app: a.id })}>
            {a.name}
          </Option>
        ))}
      </>,
    );
  const restartMenu = (el: HTMLElement) =>
    togglePop(
      el,
      <>
        <div class="label">Redémarrages prévus</div>
        {restarts.map((p) => (
          <Option key={p.app} icon="clock-3" onPick={() => openSchedule(p.app)}>
            {p.appName || "Toutes les applications"} · {planLabel(p.at, now)}
          </Option>
        ))}
      </>,
    );

  const filterMenu = (el: HTMLElement, what: "type" | "state") =>
    togglePop(
      el,
      what === "type" ? (
        <>
          <Option active={view.hot === null} onPick={() => change({ hot: null })}>
            Tous les types
          </Option>
          <Option icon="zap" active={view.hot === true} onPick={() => change({ hot: true })}>
            À chaud
          </Option>
          <Option icon="rotate-cw" active={view.hot === false} onPick={() => change({ hot: false })}>
            Au redémarrage
          </Option>
        </>
      ) : (
        <>
          <Option active={view.state === null} onPick={() => change({ state: null })}>
            Tous les états
          </Option>
          {states.map((s) => (
            <Option key={s} icon={stateIcons[s]} active={view.state === s} onPick={() => change({ state: s })}>
              {stateNames[s]}
            </Option>
          ))}
        </>
      ),
    );

  const sort = (order: Order) => change({ order, asc: view.order === order ? !view.asc : order !== "time" });
  const setDensity = (on: boolean) => {
    localStorage.setItem(densityKey, on ? "1" : "0");
    setDense(on);
  };

  const viewMenu = (el: HTMLElement) =>
    togglePop(
      el,
      <>
        <div class="label">Densité des lignes</div>
        <Option active={!dense} onPick={() => setDensity(false)}>
          Standard
        </Option>
        <Option active={dense} onPick={() => setDensity(true)}>
          Compacte
        </Option>
        <hr />
        <div class="label">Trier par</div>
        {orders.map(([key, label]) => (
          <Option key={key} icon={view.order === key ? (view.asc ? "arrow-up" : "arrow-down") : undefined} onPick={() => sort(key)}>
            {label}
          </Option>
        ))}
        <hr />
        <div class="label">{env.project}</div>
        <Option icon="arrow-down" onPick={openExport}>
          Exporter en .env
        </Option>
        <Option icon="settings-2" onPick={openRename}>
          Renommer le projet
        </Option>
        <Option icon="trash" onPick={openDelete}>
          Supprimer le projet
        </Option>
      </>,
    );

  const rowMenu = (el: HTMLElement, v: Variable) =>
    togglePop(
      el,
      <>
        <Option icon="settings-2" onPick={() => openEdit(v)}>
          Modifier
        </Option>
        <Option icon="info" onPick={() => details(el, v)}>
          Détails de l’état
        </Option>
        <Option icon="copy" onPick={() => copy(v.name, "Nom copié")}>
          Copier le nom
        </Option>
        {env.apps.length > 0 && v.hasValue && (
          <Option icon="boxes" onPick={() => openMove(v)}>
            {v.app ? "Rendre globale" : "Réserver à une application"}
          </Option>
        )}
        <hr />
        <Option icon="list-filter" onPick={() => change({ state: v.state })}>
          Même état
        </Option>
        <Option icon="list-filter" onPick={() => change({ hot: v.hot })}>
          Même type
        </Option>
        <hr />
        <Option icon="trash" onPick={() => openRemove(v)}>
          Supprimer
        </Option>
      </>,
    );

  return (
    <div class="content">
      <div class="headline">
        <h1>Variables</h1>
        <span id="total">{list.length === env.variables.length ? list.length : `${list.length} / ${env.variables.length}`}</span>
        <div class="grow" />
        <button type="button" class="btn" id="import" aria-label="Importer un fichier .env" onClick={() => openImport("", view.app ?? 0)}>
          <Icon n="upload" />
          <span>Importer .env</span>
        </button>
        <button type="button" class="btn primary" id="create" aria-label="Nouvelle variable" onClick={() => openEdit(undefined, { app: view.app ?? 0 })}>
          <Icon n="plus" />
          <span>Nouvelle variable</span>
        </button>
      </div>
      <div class="tabs">
        <div role="group" id="env" aria-label="Environnements">
          {siblings.map((s) => (
            <button type="button" key={s.id} aria-pressed={s.id === env.id} onClick={() => go("projet", s.id)}>
              {s.id === env.id && <span class="live" />}
              {s.name}
            </button>
          ))}
        </div>
        {restart && restarts.length === 1 && (
          <button type="button" id="restart" aria-label={`Redémarrage groupé · ${planLabel(restart.at, now)}`} onClick={() => openSchedule(restart.app)}>
            <Icon n="clock-3" />
            {restart.appName || "Redémarrage"} · {planLabel(restart.at, now)}
            <Icon n="chevron-right" />
          </button>
        )}
        {restarts.length > 1 && (
          <button type="button" id="restart" onClick={(e) => restartMenu(e.currentTarget)}>
            <Icon n="clock-3" />
            {restarts.length} redémarrages
            <Icon n="chevron-down" />
          </button>
        )}
      </div>
      <div class="tools">
        <div class="search">
          <Icon n="search" />
          <input id="q" type="text" ref={search} placeholder="Rechercher une variable…" aria-label="Rechercher une variable" autocomplete="off" spellcheck={false} value={view.text} onInput={(e) => change({ text: e.currentTarget.value })} />
          <kbd hidden={!!view.text}>/</kbd>
          <button
            type="button"
            class="iconbtn"
            aria-label="Effacer la recherche"
            hidden={!view.text}
            onClick={() => {
              change({ text: "" });
              search.current?.focus();
            }}
          >
            <Icon n="x" />
          </button>
        </div>
        {env.apps.length > 0 && (
          <button type="button" id="level" class={"btn filter" + (view.app === null ? "" : " on")} aria-label={"Filtrer par application" + (levelName && ` · ${levelName}`)} onClick={(e) => levelMenu(e.currentTarget)}>
            <span>{levelName || "Pour"}</span>
            <Icon n="chevron-down" />
          </button>
        )}
        <button type="button" id="type" class={"btn filter" + (view.hot === null ? "" : " on")} aria-label={"Filtrer par type" + (view.hot === null ? "" : view.hot ? " · À chaud" : " · Au redémarrage")} onClick={(e) => filterMenu(e.currentTarget, "type")}>
          <span>{view.hot === null ? "Type" : view.hot ? "À chaud" : "Au redémarrage"}</span>
          <Icon n="chevron-down" />
        </button>
        <button type="button" id="state" class={"btn filter" + (view.state ? " on" : "")} aria-label={"Filtrer par état" + (view.state ? ` · ${stateNames[view.state]}` : "")} onClick={(e) => filterMenu(e.currentTarget, "state")}>
          <span>{view.state ? stateNames[view.state] : "État"}</span>
          <Icon n="chevron-down" />
        </button>
        <div class="grow" />
        <button type="button" class="btn square" id="view" aria-label="Affichage et projet" title="Affichage et projet" onClick={(e) => viewMenu(e.currentTarget)}>
          <Icon n="sliders-horizontal" />
        </button>
      </div>
      <section class="grid" aria-label="Variables de l’environnement" tabIndex={0} ref={grid}>
        <table aria-label="Variables">
          <colgroup>
            {["ck", "name", "value", "type", "state", "time", "end"].map((c) => (
              <col key={c} class={c + "col"} />
            ))}
          </colgroup>
          <thead>
            <tr>
              <th>
                <label class="tick">
                  <input
                    type="checkbox"
                    ref={every}
                    aria-label="Sélectionner toutes les variables affichées"
                    disabled={!list.length}
                    checked={!!list.length && picked.size === list.length}
                    onChange={(e) => {
                      setPicked(new Set(e.currentTarget.checked ? list.map((v) => v.id) : []));
                      setLast(-1);
                    }}
                  />
                </label>
              </th>
              <SortHead order="name" view={view} sort={sort} />
              <th>Valeur</th>
              <SortHead order="type" view={view} sort={sort} />
              <SortHead order="state" view={view} sort={sort} />
              <SortHead order="time" view={view} sort={sort} />
              <th>
                <span class="sr">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {list.map((v, i) => (
              <tr key={v.id} class={[picked.has(v.id) && "selected", flash.has(keyOf(v)) && "applied"].filter(Boolean).join(" ")}>
                <td>
                  <label class="tick">
                    <input type="checkbox" aria-label={`Sélectionner ${labelOf(v)}`} checked={picked.has(v.id)} onClick={(e) => pick(i, e.currentTarget.checked, e.shiftKey)} />
                  </label>
                </td>
                <td>
                  <button type="button" class="key" title={v.description || v.name} aria-label={labelOf(v)} onClick={() => openEdit(v)}>
                    {v.name}
                  </button>
                  {leveled && <Level v={v} />}
                </td>
                <td>
                  <span class="mask">
                    <code aria-label="Valeur masquée">••••••••</code>
                    <button type="button" class="iconbtn" aria-label={`Afficher ${labelOf(v)}`} title="Afficher la valeur" onClick={() => openReveal(v)}>
                      <Icon n="eye" />
                    </button>
                  </span>
                </td>
                <td>
                  <Kind hot={v.hot} />
                </td>
                <td>
                  <StateButton name={labelOf(v)} state={v.state} planAt={planAt(env, v.app)} onClick={(el) => details(el, v)} />
                </td>
                <td class="when">{ago(v.changedAt, now)}</td>
                <td>
                  <button type="button" class="iconbtn more" aria-label={`Actions pour ${labelOf(v)}`} onClick={(e) => rowMenu(e.currentTarget, v)}>
                    <Icon n="ellipsis" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {!list.length && (
          <div id="empty">
            <Icon n="search" />
            <strong>{env.variables.length ? "Aucune variable trouvée" : "Aucune variable dans cet environnement"}</strong>
            <Btn onClick={() => (env.variables.length ? change({ ...everything, order: view.order, asc: view.asc }) : openEdit())}>{env.variables.length ? "Effacer les filtres" : "Ajouter une variable"}</Btn>
          </div>
        )}
      </section>
      <div class="sr" role="status">
        {count(list.length, "variable")} sur {env.variables.length}
      </div>
      {picked.size > 0 && (
        <div id="batch">
          <span>{count(picked.size, "sélectionnée")}</span>
          <button
            type="button"
            onClick={() => {
              const names = [...new Set(list.filter((v) => picked.has(v.id)).map((v) => v.name))];
              void copy(names.join("\n"), names.length === 1 ? "Nom copié" : `${names.length} noms copiés`);
            }}
          >
            <Icon n="copy" /> Copier les noms
          </button>
          <button type="button" class="iconbtn" aria-label="Désélectionner" onClick={() => setPicked(new Set())}>
            <Icon n="x" />
          </button>
        </div>
      )}
    </div>
  );
}

function SortHead({ order, view, sort }: { order: Order; view: View; sort: (o: Order) => void }) {
  const active = view.order === order;
  return (
    <th data-order={order} aria-sort={active ? (view.asc ? "ascending" : "descending") : undefined}>
      <button type="button" onClick={() => sort(order)}>
        {orders.find(([key]) => key === order)![1]} <Icon n={active && !view.asc ? "arrow-down" : "arrow-up"} />
      </button>
    </th>
  );
}

const projectName = { required: true, maxLength: 30, placeholder: "Ex. Atelier" };

export const openNewProject = () =>
  openDialog(
    <Form
      title="Créer un projet"
      eyebrow="Braise"
      submit="Créer le projet"
      onSubmit={async (data) => {
        const { env } = await api<{ env: number }>("/projects", { name: String(data.get("name")).trim() });
        closeDialog();
        go("projet", env);
      }}
    >
      <Field label="Nom du projet" name="name" {...projectName} />
      <Note>Production, Préproduction et Développement seront créés.</Note>
    </Form>,
  );

function openRename(): void {
  const env = store.env!;
  openDialog(
    <Form
      title="Renommer le projet"
      eyebrow={env.project}
      submit="Renommer"
      onSubmit={async (data) => {
        await api(`/projects/${env.projectId}/name`, { name: String(data.get("name")).trim() });
        closeDialog();
        await refresh();
      }}
    >
      <Field label="Nom du projet" name="name" {...projectName} defaultValue={env.project} />
    </Form>,
  );
}

function openDelete(): void {
  const env = store.env!;
  openDialog(
    <Form
      title={`Supprimer ${env.project} ?`}
      eyebrow={env.project}
      submit="Supprimer le projet"
      onSubmit={async (data) => {
        await api(`/projects/${env.projectId}/delete`, { code: data.get("code") });
        closeDialog();
        go("accueil");
        await refresh();
      }}
    >
      <Note>Ses trois environnements, leurs variables et leurs jetons seront effacés. Les applications continuent de tourner, sans pouvoir redémarrer. Seule une sauvegarde permet de revenir en arrière.</Note>
      <CodeField />
    </Form>,
  );
}
