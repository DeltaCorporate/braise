import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import { NAME } from "./brand";
import { count } from "./format";
import { Icon, type IconName, Logo, Mark, Sprite, Symbol } from "./icons";
import { go, pageNames, store, useStore, type Page } from "./store";
import { theme, toggleTheme } from "./theme";
import { closePop, ConfirmHost, DialogHost, Message, Option, PopHost, togglePop } from "./ui";
import { FirstCodes, FirstLaunch, FirstProject, Login } from "./views/gate";
import { AppsPage, HomePage, JournalPage, logout, SettingsPage } from "./views/pages";
import { ProjectPage } from "./views/project";

export function App() {
  const { session, projects, recovery } = useStore();
  const [skipped, setSkipped] = useState(false);
  let screen;
  if (!session) screen = <div class="gate" />;
  else if (session.setup) screen = <FirstLaunch />;
  else if (!session.name) screen = <Login />;
  else if (recovery) screen = <FirstCodes />;
  else if (projects && !projects.length && !skipped) screen = <FirstProject skip={() => setSkipped(true)} />;
  else screen = <Shell />;
  return (
    <>
      <Sprite />
      {screen}
      <DialogHost />
      <ConfirmHost />
      <PopHost />
      <Toast />
    </>
  );
}

function Toast() {
  const { toast } = useStore();
  return (
    <div id="toast" role="status" hidden={!toast}>
      {toast?.text}
      {toast?.receipt && (
        <div class="receipt">
          <Icon n="circle-check" />
          <div>
            <strong>{toast.receipt.title}</strong>
            <small>{toast.receipt.detail}</small>
          </div>
        </div>
      )}
    </div>
  );
}

const sections: [Page, IconName][] = [
  ["accueil", "layout-grid"],
  ["applications", "boxes"],
  ["journal", "scroll-text"],
  ["reglages", "settings"],
];

const shortcuts = [
  ["Rechercher", "/"],
  ["Changer de projet", "Ctrl / ⌘ K"],
  ["Changer de ligne", "↑ ↓"],
  ["Cocher une ligne", "Espace"],
  ["Sélection continue", "Maj + clic"],
  ["Fermer ou effacer", "Échap"],
];

const showShortcuts = (el: HTMLElement) =>
  togglePop(
    el,
    <Message title="Raccourcis clavier">
      {shortcuts.map(([what, keys]) => (
        <div class="line" key={what}>
          {what}
          <kbd>{keys}</kbd>
        </div>
      ))}
    </Message>,
  );

function ProjectPicker() {
  const { projects, env } = useStore();
  const [text, setText] = useState("");
  const found = (projects ?? []).filter((p) => p.name.toLowerCase().includes(text.trim().toLowerCase()));
  return (
    <>
      <input
        type="text"
        aria-label="Rechercher un projet"
        placeholder="Rechercher un projet…"
        value={text}
        onInput={(e) => setText(e.currentTarget.value)}
        onKeyDown={(e) => {
          if (e.key === "Enter" && found[0]) {
            closePop(true);
            go("projet", found[0].environments[0]!.id);
          }
        }}
      />
      {found.map((p) => (
        <Option key={p.id} active={p.id === env?.projectId} onPick={() => go("projet", p.environments[0]!.id)}>
          <Mark id={p.id - 1} />
          {p.name}
        </Option>
      ))}
      {!found.length && <div class="label">Aucun projet trouvé</div>}
    </>
  );
}

const pickProject = (el: HTMLElement) => togglePop(el, <ProjectPicker />);

const narrow = matchMedia("(max-width:1050px)");

function Shell() {
  const { page, env, projects, session, online } = useStore();
  const [nav, setNav] = useState(!narrow.matches);
  const [all, setAll] = useState(false);
  const [, setTheme] = useState(theme());
  const expand = useRef<HTMLButtonElement>(null);
  const collapse = useRef<HTMLButtonElement>(null);
  const current = useRef<HTMLButtonElement>(null);
  const find = useRef<HTMLButtonElement>(null);
  const covered = nav && narrow.matches;

  const toggleNav = (on: boolean) => {
    setNav(on);
    if (narrow.matches) requestAnimationFrame(() => (on ? collapse : expand).current?.focus());
  };
  useLayoutEffect(() => {
    document.body.classList.toggle("open", covered);
    document.body.classList.toggle("closed", !nav && !narrow.matches);
    return () => document.body.classList.remove("open", "closed");
  });
  useEffect(() => {
    const onWidth = () => setNav(!narrow.matches);
    narrow.addEventListener("change", onWidth);
    return () => narrow.removeEventListener("change", onWidth);
  }, []);
  // Another page: put the panel away.
  useEffect(() => {
    if (narrow.matches) setNav(false);
  }, [page, env?.id]);
  useEffect(() => {
    document.title = page === "projet" && env ? `${env.project} · ${env.name} — ${NAME}` : `${pageNames[page]} — ${NAME}`;
  }, [page, env]);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (store.dialog || store.confirm) return;
      const pop = store.pop && document.getElementById("pop");
      if (pop) {
        if (e.key === "Escape") {
          e.stopImmediatePropagation();
          closePop(true);
          return;
        }
        const options = [...pop.querySelectorAll<HTMLElement>("input,button")];
        const i = options.indexOf(document.activeElement as HTMLElement);
        if (e.key === "Tab" && (!options.length || i === (e.shiftKey ? 0 : options.length - 1))) closePop(true);
        if ((e.key === "ArrowDown" || e.key === "ArrowUp") && options.length) {
          e.preventDefault();
          options[(i + options.length + (e.key === "ArrowDown" ? 1 : -1)) % options.length]!.focus();
        }
        return;
      }
      if (e.key === "Escape" && document.body.classList.contains("open")) toggleNav(false);
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        const el = document.body.classList.contains("open") ? find.current : (current.current ?? find.current);
        if (el) pickProject(el);
      }
    };
    document.addEventListener("keydown", onKey, true);
    return () => document.removeEventListener("keydown", onKey, true);
  }, []);

  const list = projects ?? [];
  const here = page === "projet" ? env?.projectId : undefined;
  const connected = env?.apps.filter((a) => a.connected).length ?? 0;
  const dark = theme() === "dark";
  const switchTheme = () => {
    toggleTheme();
    setTheme(theme());
  };
  const name = session?.name ?? "";

  return (
    <>
      {page === "projet" && (
        <a href="#q" class="skip" onClick={(e) => { e.preventDefault(); document.getElementById("q")?.focus(); }}>
          Rechercher une variable
        </a>
      )}
      <div id="shade" hidden={!covered} onClick={() => toggleNav(false)} />
      <aside id="side" aria-label="Navigation">
        <div class="brand">
          <Logo />
          <button type="button" class="iconbtn" id="collapse" ref={collapse} aria-label="Masquer la navigation" title="Masquer la navigation" onClick={() => toggleNav(false)}>
            <Icon n="panel-left" />
          </button>
        </div>
        <div class="rail">
          <nav aria-label="Sections">
            {sections.map(([key, icon]) => (
              <button type="button" key={key} aria-current={page === key ? "page" : undefined} onClick={() => go(key)}>
                <Icon n={icon} /> {pageNames[key]}
              </button>
            ))}
          </nav>
          <div class="projectheading">
            <h2>Projets</h2>
            <button type="button" class="iconbtn" id="findproj" ref={find} aria-label="Rechercher un projet" title="Rechercher un projet" onClick={(e) => pickProject(e.currentTarget)}>
              <Icon n="search" />
            </button>
          </div>
          <nav aria-label="Projets" id="projects">
            {list
              .filter((p, i) => all || i < 5 || p.id === here)
              .map((p) => (
                <button type="button" key={p.id} aria-current={p.id === here ? "page" : undefined} onClick={() => go("projet", p.environments[0]!.id)}>
                  <Mark id={p.id - 1} />
                  {p.name}
                  {p.id === here && connected > 0 && <span class="live" aria-label="Connecté" />}
                </button>
              ))}
          </nav>
          {list.length > 5 && (
            <button type="button" id="allprojects" aria-expanded={all} onClick={() => setAll(!all)}>
              <Icon n={all ? "chevron-up" : "chevron-down"} />
              {all ? "Réduire la liste" : `Voir les ${list.length} projets`}
            </button>
          )}
        </div>
        <div class="terrain" aria-hidden="true">
          <div class="graphite" />
        </div>
        <div class="profile">
          <div class="avatar">{initials(name)}</div>
          <div>
            {name}
            <small>Administrateur</small>
          </div>
          <button
            type="button"
            id="profile"
            class="iconbtn"
            aria-label="Menu du compte"
            onClick={(e) => {
              const el = e.currentTarget;
              togglePop(
                el,
                <>
                  <div class="label">{name} · Administrateur</div>
                  <Option icon={dark ? "sun" : "moon"} onPick={switchTheme}>
                    Changer de thème
                  </Option>
                  <Option icon="keyboard" onPick={() => showShortcuts(el)}>
                    Raccourcis clavier
                  </Option>
                  <hr />
                  <Option icon="unplug" onPick={logout}>
                    Se déconnecter
                  </Option>
                </>,
              );
            }}
          >
            <Icon n="chevrons-up-down" />
          </button>
        </div>
      </aside>
      <main id="main" inert={covered}>
        <header>
          <button type="button" class="iconbtn" id="expand" ref={expand} aria-label={`${NAME} · Afficher la navigation`} onClick={() => toggleNav(true)}>
            <Symbol />
          </button>
          {page === "projet" ? (
            <div class="crumb">
              <span class="root">
                <Icon n="folder" /> Projets
              </span>
              <span class="slash">/</span>
              <button type="button" id="current" ref={current} aria-label="Changer de projet" onClick={(e) => pickProject(e.currentTarget)}>
                {env && <Mark id={env.projectId - 1} />}
                {env?.project}
                <Icon n="chevron-down" />
              </button>
            </div>
          ) : (
            <span id="pagetitle">{pageNames[page]}</span>
          )}
          <div class="grow" />
          {!online && (
            <span class="offline" role="status">
              <Icon n="unplug" /> Connexion au serveur perdue
            </span>
          )}
          {page === "projet" && (
            <>
              <button type="button" id="connections" class={connected ? "" : "noApp"} aria-label="Connexions des applications" onClick={() => go("applications")}>
                <Icon n="radio" />
                <span>{connected > 1 ? `${connected} applications connectées` : `${count(connected, "application")} connectée`}</span>
              </button>
              <div class="vline" />
              <button type="button" id="keyboard" class="iconbtn" title="Raccourcis clavier" aria-label="Raccourcis clavier" onClick={(e) => showShortcuts(e.currentTarget)}>
                <Icon n="keyboard" />
              </button>
            </>
          )}
          <button type="button" class="iconbtn" id="theme" title={dark ? "Passer au thème clair" : "Passer au thème sombre"} aria-label={dark ? "Passer au thème clair" : "Passer au thème sombre"} onClick={switchTheme}>
            <Icon n={dark ? "sun" : "moon"} />
          </button>
        </header>
        {page === "projet" ? (
          env || !projects ? <ProjectPage /> : <div id="extra"><HomePage /></div>
        ) : (
          <div id="extra" key={page}>
            {page === "accueil" && <HomePage />}
            {page === "applications" && <AppsPage />}
            {page === "journal" && <JournalPage />}
            {page === "reglages" && <SettingsPage />}
          </div>
        )}
      </main>
    </>
  );
}

const initials = (name: string) => {
  const words = name.split(/\s+/).filter(Boolean);
  return (words.length > 1 ? words[0]![0]! + words[1]![0]! : name.slice(0, 2)).toUpperCase();
};
