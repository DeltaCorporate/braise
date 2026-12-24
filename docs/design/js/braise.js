const brandFiles = {
  "Braise-sombre.svg":
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="-1 0 578 174" fill="#f8f2e9" ><path d="M25.5 115C24 120 18 121 13 114C2 102 -2 82 3 62C11 25 43 2 82 1C110 0 128 11 128 23C128 37 108 45 84 57C49 74 31 90 25.5 115Z"/><path d="M142 58C144 52 150 52 154 57C167 72 171 97 164 116C152 151 121 173 84 173C57 173 40 162 40 150C40 137 57 128 82 118C115 104 135 83 142 58Z"/><path fill="#ff591d" d="M89 61C93 75 102 83 116 88C102 92 94 100 89 113C84 100 76 92 62 88C76 83 85 75 89 61Z"/><g transform="translate(200 25)" fill-rule="evenodd">\n<path d="M0 4H46C76 4 87 12 87 26C87 40 76 47 58 49C81 51 92 61 92 76C92 97 73 105 48 105H0V102C11 101 13 99 13 91V18C13 10 11 8 0 7ZM32 7V48H44C61 48 68 39 68 26C68 12 60 7 47 7ZM32 51V102H47C65 102 72 94 72 76C72 60 64 51 46 51Z"/>\n<path d="M94 105V102Q103 101 103 94V49Q103 42 94 41V39L119 33V52C123 40 132 32 141 32C152 32 155 43 149 48C142 54 138 43 132 44C125 45 119 55 119 68V94Q119 102 132 102V105Z"/>\n<path d="M194 94Q186 107 169 107C156 107 150 100 150 90C150 76 164 71 179 66L194 61V51C194 40 190 35 181 35C172 35 169 42 168 48C167 57 164 58 159 56C151 53 157 41 166 37C176 31 190 30 200 35C208 39 210 45 210 55V92Q210 104 218 96L220 98C212 112 194 108 194 94ZM194 64L182 68C172 72 167 78 167 88C167 103 185 106 194 90Z"/>\n<circle cx="235" cy="11" r="9.5"/><path d="M218 105V102Q228 101 228 94V49Q228 42 218 41V39L244 33V94Q244 101 254 102V105Z"/>\n<path d="M303 36V55H300C295 42 288 35 279 35C269 35 264 40 264 47C264 55 275 58 285 62C298 67 306 72 306 84C306 99 293 107 278 107C267 107 261 103 255 102V81H258C262 94 269 104 280 104C290 104 295 98 295 91C295 83 288 80 273 74C260 69 254 64 254 53C254 39 266 32 280 32Q291 32 303 36Z"/>\n<path d="M375 61H326C325 83 333 97 349 97C359 97 367 92 373 81L376 82C371 98 360 107 344 107C323 107 309 92 309 70C309 48 324 32 344 32C364 32 375 44 375 61ZM326 58H358C358 44 354 35 343 35C334 35 328 43 326 58Z"/>\n</g></svg>',
  "Braise-clair.svg":
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="-1 0 578 174" fill="#201e1c" ><path d="M25.5 115C24 120 18 121 13 114C2 102 -2 82 3 62C11 25 43 2 82 1C110 0 128 11 128 23C128 37 108 45 84 57C49 74 31 90 25.5 115Z"/><path d="M142 58C144 52 150 52 154 57C167 72 171 97 164 116C152 151 121 173 84 173C57 173 40 162 40 150C40 137 57 128 82 118C115 104 135 83 142 58Z"/><path fill="#ff591d" d="M89 61C93 75 102 83 116 88C102 92 94 100 89 113C84 100 76 92 62 88C76 83 85 75 89 61Z"/><g transform="translate(200 25)" fill-rule="evenodd">\n<path d="M0 4H46C76 4 87 12 87 26C87 40 76 47 58 49C81 51 92 61 92 76C92 97 73 105 48 105H0V102C11 101 13 99 13 91V18C13 10 11 8 0 7ZM32 7V48H44C61 48 68 39 68 26C68 12 60 7 47 7ZM32 51V102H47C65 102 72 94 72 76C72 60 64 51 46 51Z"/>\n<path d="M94 105V102Q103 101 103 94V49Q103 42 94 41V39L119 33V52C123 40 132 32 141 32C152 32 155 43 149 48C142 54 138 43 132 44C125 45 119 55 119 68V94Q119 102 132 102V105Z"/>\n<path d="M194 94Q186 107 169 107C156 107 150 100 150 90C150 76 164 71 179 66L194 61V51C194 40 190 35 181 35C172 35 169 42 168 48C167 57 164 58 159 56C151 53 157 41 166 37C176 31 190 30 200 35C208 39 210 45 210 55V92Q210 104 218 96L220 98C212 112 194 108 194 94ZM194 64L182 68C172 72 167 78 167 88C167 103 185 106 194 90Z"/>\n<circle cx="235" cy="11" r="9.5"/><path d="M218 105V102Q228 101 228 94V49Q228 42 218 41V39L244 33V94Q244 101 254 102V105Z"/>\n<path d="M303 36V55H300C295 42 288 35 279 35C269 35 264 40 264 47C264 55 275 58 285 62C298 67 306 72 306 84C306 99 293 107 278 107C267 107 261 103 255 102V81H258C262 94 269 104 280 104C290 104 295 98 295 91C295 83 288 80 273 74C260 69 254 64 254 53C254 39 266 32 280 32Q291 32 303 36Z"/>\n<path d="M375 61H326C325 83 333 97 349 97C359 97 367 92 373 81L376 82C371 98 360 107 344 107C323 107 309 92 309 70C309 48 324 32 344 32C364 32 375 44 375 61ZM326 58H358C358 44 354 35 343 35C334 35 328 43 326 58Z"/>\n</g></svg>',
  "Braise-symbole-sombre.svg":
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="-3 0 174 174" fill="#f8f2e9" ><path d="M25.5 115C24 120 18 121 13 114C2 102 -2 82 3 62C11 25 43 2 82 1C110 0 128 11 128 23C128 37 108 45 84 57C49 74 31 90 25.5 115Z"/><path d="M142 58C144 52 150 52 154 57C167 72 171 97 164 116C152 151 121 173 84 173C57 173 40 162 40 150C40 137 57 128 82 118C115 104 135 83 142 58Z"/><path fill="#ff591d" d="M89 61C93 75 102 83 116 88C102 92 94 100 89 113C84 100 76 92 62 88C76 83 85 75 89 61Z"/></svg>',
  "Braise-symbole-clair.svg":
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="-3 0 174 174" fill="#201e1c" ><path d="M25.5 115C24 120 18 121 13 114C2 102 -2 82 3 62C11 25 43 2 82 1C110 0 128 11 128 23C128 37 108 45 84 57C49 74 31 90 25.5 115Z"/><path d="M142 58C144 52 150 52 154 57C167 72 171 97 164 116C152 151 121 173 84 173C57 173 40 162 40 150C40 137 57 128 82 118C115 104 135 83 142 58Z"/><path fill="#ff591d" d="M89 61C93 75 102 83 116 88C102 92 94 100 89 113C84 100 76 92 62 88C76 83 85 75 89 61Z"/></svg>',
  "Braise-icone.svg":
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 210 210" fill="#f8f2e9" ><rect width="210" height="210" rx="45" fill="#141312"/><g transform="translate(21 18)"><path d="M25.5 115C24 120 18 121 13 114C2 102 -2 82 3 62C11 25 43 2 82 1C110 0 128 11 128 23C128 37 108 45 84 57C49 74 31 90 25.5 115Z"/><path d="M142 58C144 52 150 52 154 57C167 72 171 97 164 116C152 151 121 173 84 173C57 173 40 162 40 150C40 137 57 128 82 118C115 104 135 83 142 58Z"/><path fill="#ff591d" d="M89 56Q98 79 120 88Q97 97 89 119Q80 97 58 88Q80 79 89 56Z"/></g></svg>',
};
function exportBrand(file) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(
    new Blob([brandFiles[file]], { type: "image/svg+xml;charset=utf-8" }),
  );
  a.download = file;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 3000);
}

// Prototype Braise. Toutes les valeurs fournies sont fictives.
const $ = (s) => document.querySelector(s),
  $$ = (s) => [...document.querySelectorAll(s)];
const icon = (n) =>
  `<svg class="icon" aria-hidden="true"><use href="#i-${n}"/></svg>`;
const marks = [
  '<path d="M1 20 11 3h3L4.2 20zm5.4 0 8.6-15 8.5 15h-4L15 12l-4.5 8z"/>',
  '<path d="M2 7c6 0 8-7 14-4l6 3c-6-2-10 8-20 1m0 5c7 3 12-7 20-2-9-1-12 10-20 2m0 5c8 4 12-7 20-2-5 0-8 7-14 6z"/>',
  '<g stroke="currentColor" fill="none" stroke-width="2.1"><circle cx="12" cy="12" r="7.5"/><ellipse cx="12" cy="12" rx="12" ry="3.5" transform="rotate(-34 12 12)"/></g>',
  '<path d="M3 3h18v5H8v13H3zm7 7h8v4h-8zm0 6h4v5h-4z"/>',
  '<path d="M2 5h4l12 14h-5zm0 3 4 5v6H2zm20 11h-2L8 5h5l5 6V5h4z"/>',
  '<path d="M12 1 1 12l11 11 11-11Zm0 6 5 5-5 5-5-5Z" fill-rule="evenodd"/>',
  '<circle cx="7" cy="7" r="5"/><circle cx="17" cy="17" r="5"/><circle cx="17" cy="7" r="4"/><circle cx="7" cy="17" r="4"/>',
  '<path d="M2 5h12v5H2zm4 7h16v6H6z"/>',
  '<path d="M2 18 12 2l10 16H2Z"/>',
];
const mark = (i) =>
  `<svg class="mark" viewBox="0 0 24 24" aria-hidden="true">${marks[i % marks.length]}</svg>`;
const projects = [
  "Atlas",
  "Sillage",
  "Orbite",
  "Forma",
  "Nexus",
  "Prisme",
  "Mosaïque",
  "Relais",
  "Cime",
];
const envs = ["Production", "Préproduction", "Développement"];
const names = `LOG_LEVEL
DATABASE_URL
STRIPE_SECRET_KEY
FEATURE_NEW_CHECKOUT
API_TIMEOUT_MS
REDIS_URL
MAX_UPLOAD_SIZE
JWT_SECRET
SMTP_HOST
CACHE_TTL
SENTRY_DSN
SESSION_SECRET
APP_NAME
APP_URL
APP_PORT
APP_LOCALE
APP_ENV
API_BASE_URL
API_RATE_LIMIT
API_RETRY_COUNT
ALLOWED_ORIGINS
ASSETS_URL
AUTH_CALLBACK_URL
AUTH_TOKEN_TTL
AWS_ACCESS_KEY_ID
AWS_REGION
AWS_SECRET_ACCESS_KEY
BILLING_EMAIL
CDN_URL
COOKIE_DOMAIN
COOKIE_SECURE
CORS_MAX_AGE
DB_POOL_SIZE
DB_SSL_MODE
DB_CONNECT_TIMEOUT
DB_IDLE_TIMEOUT
DEBUG_MODE
DEFAULT_CURRENCY
DEFAULT_TIMEZONE
ENABLE_METRICS
FEATURE_DARK_MODE
FEATURE_EXPORT
FEATURE_BETA
GITHUB_CLIENT_ID
GITHUB_CLIENT_SECRET
GOOGLE_CLIENT_ID
GOOGLE_CLIENT_SECRET
HEALTHCHECK_PATH
HTTP_KEEP_ALIVE
JOB_CONCURRENCY
JOB_RETRY_DELAY
JWT_EXPIRES_IN
LOG_FORMAT
MAIL_FROM
MAIL_PROVIDER
MAINTENANCE_MODE
MAX_LOGIN_ATTEMPTS
METRICS_PORT
NODE_ENV
NOTIFY_WEBHOOK_URL
OTP_TTL
PAYMENT_PROVIDER
QUEUE_NAME
QUEUE_URL
REDIS_PREFIX
REDIS_TLS
REFRESH_TOKEN_TTL
S3_BUCKET
S3_ENDPOINT
SENTRY_SAMPLE_RATE
SESSION_TTL
SMTP_PASSWORD
SMTP_PORT
SMTP_USER
STRIPE_PUBLIC_KEY
STRIPE_WEBHOOK_SECRET
SUPPORT_EMAIL
TRUST_PROXY
WEBHOOK_SECRET
WORKER_THREADS`.split("\n");
const types = ["À chaud", "Au redémarrage"],
  states = ["Appliquée", "En attente", "En cours", "Refusée"],
  styles = ["ok", "wait", "working", "bad"],
  stateIcons = ["circle-check", "clock-3", "loader-circle", "circle-x"];
let p = 0,
  e = 0,
  expanded = false,
  mode = -1,
  phase = -1,
  order = "time",
  asc = false,
  dense = false,
  items = [],
  view = [],
  picked = new Set(),
  trigger,
  timer,
  last = -1;
const narrow = matchMedia("(max-width:1050px)"),
  mobile = matchMedia("(max-width:780px)");
const dropdown = $("#pop"),
  q = $("#q"),
  all = $("#every"),
  grid = $(".grid");
function build() {
  if (cache.has(scope())) {
    items = cache.get(scope());
    return;
  }

  const count =
    p > 8
      ? 0
      : Math.max(8, [80, 52, 37, 68, 31, 26, 18, 42, 24][p] - [0, 12, 17][e]);
  const list = names.slice(0, count);
  if (p)
    list.sort(
      (a, b) =>
        ((names.indexOf(a) * 17 + p * 7) % 83) -
        ((names.indexOf(b) * 17 + p * 7) % 83),
    );
  items = list.map((name, i) => {
    const idx = names.indexOf(name),
      state =
        p === 0 && e === 0
          ? [1, 5, 8].includes(i)
            ? 1
            : i === 3
              ? 2
              : i === 4
                ? 3
                : 0
          : 0;
    const type =
      state === 1 ||
      /^(DATABASE_URL|REDIS_|SMTP_|JWT_SECRET|SESSION_SECRET|DB_|APP_PORT|AUTH_CALLBACK|AWS_|GITHUB_|GOOGLE_|NODE_ENV|QUEUE_|S3_|WORKER_|METRICS_PORT|HTTP_)/.test(
        name,
      )
        ? 1
        : 0;
    let time =
      [
        "Il y a 1 min",
        "Il y a 2 min",
        "Il y a 5 min",
        "Il y a 8 min",
        "Il y a 12 min",
        "Il y a 18 min",
        "Il y a 26 min",
        "Il y a 42 min",
        "Il y a 1 h",
        "Il y a 2 h",
        "Il y a 3 h",
        "Il y a 5 h",
        "Il y a 9 h",
        "Hier à 18:25",
        "Hier à 13:15",
        "Hier à 10:40",
      ][i] || "Il y a " + (2 + Math.floor((i - 16) / 3)) + " j";
    if (state === 2) time = "À l’instant";
    return { name, type, state, time, id: idx, index: i };
  });
  items.forEach((v) =>
    Object.assign(v, {
      value: demoValue(v.name),
      desc: descriptions[v.name] || "",
      history: [],
      pending: v.state === 1 ? "demo-next-" + v.id : null,
    }),
  );
  cache.set(scope(), items);
  if (!p && !e) {
    const progress = items.splice(3, 1)[0];
    items.unshift(progress);
    items.forEach((v, i) => (v.index = i));
    setTimeout(() => {
      if (
        progress.state === 2 &&
        !progress.batch &&
        !outages.size &&
        (p !== 0 ||
          e !== 0 ||
          route !== "projet" ||
          (!modal.open &&
            !trigger &&
            !picked.size &&
            phase === -1 &&
            mode === -1 &&
            !q.value &&
            !grid.contains(document.activeElement) &&
            grid.scrollTop === 0))
      ) {
        progress.state = 0;
        progress.value = "true";
        progress.history = [{ time: clock(), value: "false" }];

        if (
          route === "projet" &&
          p === 0 &&
          e === 0 &&
          !modal.open &&
          !trigger &&
          !picked.size &&
          phase === -1 &&
          mode === -1 &&
          !q.value &&
          !grid.contains(document.activeElement) &&
          grid.scrollTop === 0
        ) {
          const row = $('#rows tr[data-id="3"]');
          if (row) {
            const st = row.querySelector(".state");
            st.className = "state ok";
            st.innerHTML = icon("circle-check") + "Appliquée";
            st.setAttribute(
              "aria-label",
              progress.name + " · Appliquée · Détails",
            );
            row.classList.add("applied");
            confirmApplied(progress.name, 3);
          }
        }
      }
    }, 8500);
  }
}
function projectNav() {
  $("#projects").innerHTML = projects
    .map((name, i) =>
      i < 5 || i === p || expanded
        ? `<button data-project="${i}" ${p === i ? 'aria-current="page"' : ""}>${mark(i)}${name}${p === i ? '<span class="live" aria-label="Connecté"></span>' : ""}</button>`
        : "",
    )
    .join("");
  $("#allprojects").innerHTML =
    icon(expanded ? "chevron-up" : "chevron-down") +
    (expanded
      ? "Réduire la liste"
      : "Voir les " + projects.length + " projets");
  $("#allprojects").setAttribute("aria-expanded", expanded);
  $("#current").innerHTML = mark(p) + projects[p] + icon("chevron-down");
}
function section() {
  activate("projet");
  build();
  projectNav();
  document.title = projects[p] + " · " + envs[e] + " — Braise";
  $("#env").innerHTML = envs
    .map(
      (name, i) =>
        `<button data-env="${i}" aria-pressed="${i === e}">${i === e ? '<span class="live"></span>' : ""}${name}</button>`,
    )
    .join("");
  const number = [3, 2, 1][e];
  $("#connections").innerHTML =
    icon("radio") +
    "<span>" +
    number +
    (number === 1 ? " application connectée" : " applications connectées") +
    "</span>";
  $("#connections").setAttribute("aria-label", "Connexions des applications");
  $("#restart").hidden = !items.some((x) => x.state === 1);
  $("#restart").innerHTML =
    icon("clock-3") +
    "Redémarrage à " +
    planTime() +
    "" +
    icon("chevron-right");
  $("#restart").setAttribute(
    "aria-label",
    "Voir les changements du redémarrage à 22 heures",
  );
  reset();
}
function reset() {
  q.value = "";
  phase = mode = -1;
  refresh();
}
function refresh() {
  picked.clear();
  last = -1;
  render();
  grid.scrollTop = 0;
}
function render() {
  statusHeader();
  view = items
    .filter(
      (v) =>
        (phase === -1 || v.state === phase) &&
        (mode === -1 || v.type === mode) &&
        v.name.includes(q.value.trim().toUpperCase()),
    )
    .sort(
      (a, b) =>
        (order === "time"
          ? b.index - a.index
          : order === "name"
            ? a.name.localeCompare(b.name)
            : a[order] - b[order]) * (asc ? 1 : -1),
    );
  $("#total").textContent =
    view.length === items.length
      ? items.length
      : view.length + " / " + items.length;
  $("#result").textContent =
    view.length +
    " variable" +
    (view.length !== 1 ? "s" : "") +
    " sur " +
    items.length;
  $("#clear").hidden = !q.value;
  $(".search kbd").hidden = !!q.value;
  for (let [id, val, list, label] of [
    ["type", mode, types, "Type"],
    ["state", phase, states, "État"],
  ]) {
    const el = $("#" + id);
    el.innerHTML =
      "<span>" + (list[val] || label) + "</span>" + icon("chevron-down");
    el.classList.toggle("on", val !== -1);
    el.setAttribute(
      "aria-label",
      "Filtrer par " +
        label.toLowerCase() +
        (val !== -1 ? " · " + list[val] : ""),
    );
  }
  $$("[data-order]").forEach((th) => {
    const active = th.dataset.order === order;
    if (active) th.setAttribute("aria-sort", asc ? "ascending" : "descending");
    else th.removeAttribute("aria-sort");
    th.querySelector("use").setAttribute(
      "href",
      "#i-arrow-" + (active && !asc ? "down" : "up"),
    );
  });
  $("#rows").innerHTML = view
    .map(
      ({ id, name, type, state, time }) => `<tr data-id="${id}">
 <td><label class="tick"><input type="checkbox" aria-label="Sélectionner ${name}" ${picked.has(id) ? "checked" : ""}></label></td>
 <td><button class="key" title="${name}" data-details>${name}</button></td>
 <td><span class="mask"><code aria-label="Valeur masquée">••••••••</code><button class="iconbtn" data-eye aria-label="Afficher ${name}" title="Afficher la valeur">${icon("eye")}</button></span></td>
 <td><span class="kind ${type === 0 ? "hot" : ""}">${icon(type ? "rotate-cw" : "zap")}${types[type]}</span></td>
 <td><button data-details class="state ${styles[state]}" aria-label="${name} · ${states[state]}${state === 1 ? " à " + planTime() + "" : ""} · Détails">${icon(stateIcons[state])}${states[state]}${state === 1 ? " · " + planTime() + "" : state === 3 ? icon("info") : ""}</button></td>
 <td class="when">${time}</td>
 <td><button class="iconbtn more" aria-label="Actions pour ${name}">${icon("ellipsis")}</button></td>
 </tr>`,
    )
    .join("");
  $("#empty").hidden = !!view.length;
  $("#empty strong").textContent = items.length
    ? "Aucune variable trouvée"
    : "Aucune variable dans cet environnement";
  $("#reset").textContent = items.length
    ? "Effacer les filtres"
    : "Ajouter une variable";
  sync();
}
function sync() {
  const n = picked.size;
  all.indeterminate = n > 0 && n < view.length;
  all.checked = !!view.length && n === view.length;
  all.disabled = !view.length;
  $$("#rows tr").forEach((row) => {
    const yes = picked.has(+row.dataset.id);
    row.classList.toggle("selected", yes);
    row.querySelector("input").checked = yes;
  });
  $("#quantity").textContent =
    n + (n === 1 ? " sélectionnée" : " sélectionnées");
  $("#batch").hidden = !n;
  grid.style.paddingBottom =
    n && grid.querySelector("table").offsetHeight > grid.clientHeight - 2
      ? "72px"
      : "0";
}
function selectItem(i, checked, range) {
  if (!view[i]) return;
  const prev = range && last >= 0 ? last : i;
  for (let j = Math.min(i, prev); j <= Math.max(i, prev); j++) {
    if (checked) picked.add(view[j].id);
    else picked.delete(view[j].id);
  }
  last = i;
  sync();
}
all.onchange = () => {
  picked = new Set(all.checked ? view.map((v) => v.id) : []);
  last = -1;
  sync();
};
$("#rows").addEventListener("click", (ev) => {
  if (ev.target.type === "checkbox") {
    let id = +ev.target.closest("tr").dataset.id;
    selectItem(
      view.findIndex((v) => v.id === id),
      ev.target.checked,
      ev.shiftKey,
    );
  }
});
$("#cancel").onclick = () => {
  picked.clear();
  last = -1;
  sync();
  all.focus({ preventScroll: true });
};
$("#copyMany").onclick = () =>
  copyNames(view.filter((v) => picked.has(v.id)).map((v) => v.name));
q.oninput = refresh;
$("#clear").onclick = () => {
  q.value = "";
  refresh();
  q.focus();
};
$("#reset").onclick = () => {
  if (!items.length) edit();
  else {
    reset();
    q.focus();
  }
};
$$("[data-order]").forEach(
  (th) =>
    (th.querySelector("button").onclick = () => {
      asc = order === th.dataset.order ? !asc : th.dataset.order !== "time";
      order = th.dataset.order;
      last = -1;
      render();
      grid.scrollTop = 0;
    }),
);
function say(t) {
  clearTimeout(timer);
  $("#toast").textContent = t;
  $("#toast").hidden = false;
  timer = setTimeout(() => ($("#toast").hidden = true), 2800);
}
async function copyNames(list) {
  try {
    await navigator.clipboard.writeText(list.join("\n"));
    say(list.length === 1 ? "Nom copié" : list.length + " noms copiés");
  } catch {
    const temp = document.createElement("textarea");
    temp.value = list.join("\n");
    document.body.append(temp);
    temp.select();
    let ok = document.execCommand("copy");
    temp.remove();
    say(ok ? "Copie effectuée" : "Copie indisponible dans ce navigateur");
  }
}
function closePop(focus = false) {
  if (!trigger) return;
  const ref = trigger;
  trigger = null;
  ref.removeAttribute("aria-expanded");
  dropdown.hidden = true;
  if (focus && ref.isConnected) ref.focus({ preventScroll: true });
}
function show(btn, html) {
  if (trigger === btn) {
    closePop(true);
    return;
  }
  closePop();
  trigger = btn;
  btn.setAttribute("aria-expanded", "true");
  dropdown.innerHTML = html;
  dropdown.hidden = false;
  const r = btn.getBoundingClientRect(),
    width = dropdown.offsetWidth,
    height = dropdown.offsetHeight;
  let left = r.left,
    top = r.bottom + 7;
  if (left + width > innerWidth - 12) left = r.right - width;
  if (top + height > innerHeight - 10) top = r.top - height - 8;
  dropdown.style.left =
    Math.max(10, Math.min(left, innerWidth - width - 10)) + "px";
  dropdown.style.top =
    Math.max(10, Math.min(top, innerHeight - height - 10)) + "px";
  const first = dropdown.querySelector("input,button");
  if (first) first.focus({ preventScroll: true });
  else {
    dropdown.tabIndex = -1;
    dropdown.focus({ preventScroll: true });
  }
}
function info(btn, title, text) {
  show(
    btn,
    `<div class="message"><strong>${title}</strong><p>${text}</p></div>`,
  );
}
function opt(action, text, ico = "", active = false) {
  return `<button data-cmd="${action}">${ico ? icon(ico) : ""}${text}${active ? '<span class="end">' + icon("check") + "</span>" : ""}</button>`;
}
function filters(key, labels, value) {
  let title = key === "type" ? "Tous les types" : "Tous les états";
  const list = [title, ...labels].map((s, i) =>
    opt(
      key + ":" + (i - 1),
      s,
      i === 0
        ? ""
        : key === "type"
          ? ["zap", "rotate-cw"][i - 1]
          : stateIcons[i - 1],
      i - 1 === value,
    ),
  );
  show($("#" + key), list.join(""));
}
$("#type").onclick = () => filters("type", types, mode);
$("#state").onclick = () => filters("state", states, phase);
$("#view").onclick = () =>
  show(
    $("#view"),
    '<div class="label">Densité des lignes</div>' +
      opt("density:0", "Standard", "", !dense) +
      opt("density:1", "Compacte", "", dense) +
      '<hr><div class="label">Trier par</div>' +
      ["Nom", "Type", "État", "Modification"]
        .map((x, i) =>
          opt(
            "sort:" + i,
            x,
            order === ["name", "type", "state", "time"][i]
              ? asc
                ? "arrow-up"
                : "arrow-down"
              : "",
          ),
        )
        .join(""),
  );
$("#restart").onclick = () => schedule([]);
function details(el, v) {
  if (v.state === 1) return schedule([]);
  if (v.state === 2 && v.resume)
    return info(
      el,
      v.name,
      "En attente de connexion. La nouvelle valeur sera transmise dès que les applications seront disponibles.",
    );
  const msgs = [
    "La valeur active est confirmée.",
    "",
    "La demande a été envoyée. La confirmation est en cours.",
    v.reason ||
      "L’API exige un délai compris entre 100 et 30 000 ms. L’ancienne valeur a été rétablie.",
  ];
  info(el, "<code>" + v.name + "</code>", msgs[v.state]);
}
$("#rows").addEventListener("click", (event) => {
  const btn = event.target.closest("button");
  if (!btn) return;
  const v = items.find((v) => v.id === +btn.closest("tr").dataset.id);
  if (btn.classList.contains("key")) edit(v);
  else if (btn.hasAttribute("data-details")) details(btn, v);
  else if (btn.hasAttribute("data-eye")) unlock(v);
  else
    show(
      btn,
      opt("edit:" + v.id, "Modifier", "settings-2") +
        opt("details:" + v.id, "Détails de l’état", "info") +
        opt("copy:" + v.id, "Copier le nom", "copy") +
        "<hr>" +
        opt("state:" + v.state, "Même état", "list-filter") +
        opt("type:" + v.type, "Même type", "list-filter"),
    );
});
function toggleNav(on) {
  document.body.classList.toggle("open", on && narrow.matches);
  document.body.classList.toggle("closed", !on && !narrow.matches);
  $("#shade").hidden = !on || !narrow.matches;
  $("#main").inert = on && narrow.matches;
  if (narrow.matches) (on ? $("#collapse") : $("#expand")).focus();
}
$("#expand").onclick = () => toggleNav(true);
$("#collapse").onclick = $("#shade").onclick = () => toggleNav(false);
narrow.onchange = () => toggleNav(!narrow.matches);
$("#allprojects").onclick = () => {
  expanded = !expanded;
  projectNav();
};
function pickProject(btn) {
  const list = projects
    .map((n, i) => opt("project:" + i, mark(i) + n, "", i === p))
    .join("");
  show(
    btn,
    '<input type="text" aria-label="Rechercher un projet" placeholder="Rechercher un projet…">' +
      list +
      '<div class="label" hidden>Aucun projet trouvé</div>',
  );
  const input = $("#pop input");
  if (input)
    input.oninput = () => {
      $$("#pop button").forEach(
        (b) =>
          (b.hidden = !b.textContent
            .toLowerCase()
            .includes(input.value.toLowerCase())),
      );
      $("#pop .label").hidden = !!$("#pop button:not([hidden])");
    };
}
$("#findproj").onclick = $("#current").onclick = (event) =>
  pickProject(event.currentTarget);
$("#connections").onclick = () =>
  show(
    $("#connections"),
    '<div class="message"><strong>' +
      envs[e] +
      "</strong>" +
      ["api", "web", "worker"]
        .slice(0, 3 - e)
        .map(
          (n) =>
            '<div class="line"><code>' +
            projects[p].toLowerCase() +
            "-" +
            n +
            "</code><span>Connectée</span></div>",
        )
        .join("") +
      "</div>",
  );
$("#keyboard").onclick = () =>
  show(
    $("#keyboard"),
    '<div class="message"><strong>Raccourcis clavier</strong>' +
      [
        ["Rechercher", "/"],
        ["Changer de projet", "Ctrl / ⌘ K"],
        ["Changer de ligne", "↑ ↓"],
        ["Cocher une ligne", "Espace"],
        ["Sélection continue", "Maj + clic"],
        ["Fermer ou effacer", "Échap"],
      ]
        .map(
          ([a, b]) => '<div class="line">' + a + "<kbd>" + b + "</kbd></div>",
        )
        .join("") +
      "</div>",
  );
function theme() {
  const light = document.documentElement.dataset.theme === "dark";
  document.documentElement.dataset.theme = light ? "light" : "dark";
  const b = $("#theme");
  b.innerHTML = icon(light ? "moon" : "sun");
  b.title = light ? "Passer au thème sombre" : "Passer au thème clair";
  b.setAttribute("aria-label", b.title);
}
$("#theme").onclick = theme;
$("#profile").onclick = () =>
  show(
    $("#profile"),
    '<div class="label">Lucas Morel · Administrateur</div>' +
      opt("theme", "Changer de thème", "sun") +
      opt("keys", "Raccourcis clavier", "keyboard") +
      "<hr>" +
      opt("goto:charte", "Charte graphique", "layers") +
      opt("goto:systeme", "Design system", "sliders-horizontal") +
      opt("brand", "Logo et icônes SVG", "layers") +
      opt("source", "Ouvrir les sources", "braces") +
      "<hr>" +
      opt("goto:premier", "Premier lancement", "plus") +
      opt("goto:connexion", "Se déconnecter", "unplug"),
  );
function openProject(id) {
  p = id;
  e = 0;
  location.hash = "projet";
  section();
  if (narrow.matches) toggleNav(false);
  $("#current").focus();
}
document.addEventListener("click", (ev) => {
  const b = ev.target.closest("button");
  if (!b) return;
  if (b.dataset.project != null) openProject(+b.dataset.project);
  if (b.dataset.env != null) {
    e = +b.dataset.env;
    section();
    $("#env button[aria-pressed=true]").focus();
  }
  if (b.dataset.later) navigate(b.dataset.later);
  if (!b.dataset.cmd) return;
  const [cmd, arg] = b.dataset.cmd.split(":"),
    a = +arg,
    el = trigger;
  closePop(true);
  if (cmd === "type") {
    mode = a;
    refresh();
  }
  if (cmd === "state") {
    phase = a;
    refresh();
  }
  if (cmd === "waiting") {
    q.value = "";
    mode = -1;
    phase = 1;
    refresh();
  }
  if (cmd === "edit") edit(items.find((v) => v.id === a));
  if (cmd === "copy") copyNames([items.find((v) => v.id === a).name]);
  if (cmd === "details")
    details(
      el,
      items.find((v) => v.id === a),
    );
  if (cmd === "density") {
    dense = !!a;
    document.body.classList.toggle("dense", dense);
  }
  if (cmd === "sort") $$("th[data-order] button")[a].click();
  if (cmd === "project") openProject(a);
  if (cmd === "theme") theme();
  if (cmd === "goto") go(arg);
  if (cmd === "brand") {
    const labels = [
      "Logo sur fond sombre",
      "Logo sur fond clair",
      "Symbole sur fond sombre",
      "Symbole sur fond clair",
      "Icône d’onglet",
    ];
    show(
      el,
      '<div class="label">Braise · SVG</div>' +
        labels.map((v, i) => opt("svg:" + i, v, "arrow-down")).join(""),
    );
  }
  if (cmd === "svg") exportBrand(Object.keys(brandFiles)[a]);
  if (cmd === "keys") $("#keyboard").click();
  if (cmd === "source") {
    location.href = "LIRE-MOI.txt";
    return;
    const url = URL.createObjectURL(
      new Blob([original], { type: "text/html;charset=utf-8" }),
    );
    const link = document.createElement("a");
    link.download = "Braise.html";
    link.href = url;
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 2000);
  }
});
document.addEventListener("pointerdown", (ev) => {
  if (trigger && !dropdown.contains(ev.target) && !trigger.contains(ev.target))
    closePop();
});
document.addEventListener("focusin", (ev) => {
  if (trigger && !dropdown.contains(ev.target) && !trigger.contains(ev.target))
    closePop();
});
grid.addEventListener("scroll", () => {
  if (trigger && grid.contains(trigger)) closePop();
});
window.addEventListener("resize", () => closePop());
document.addEventListener("keydown", (ev) => {
  if (!external.hidden) return;
  const key = ev.key;
  if ($("#modal").open) return;
  if (
    !trigger &&
    route !== "projet" &&
    key !== "Escape" &&
    !ev.ctrlKey &&
    !ev.metaKey
  )
    return;
  if (
    !trigger &&
    route !== "projet" &&
    key === "Escape" &&
    !document.body.classList.contains("open")
  )
    return;
  if (key === "Escape") {
    if (trigger) closePop(true);
    else if (document.body.classList.contains("open")) toggleNav(false);
    else if (picked.size) $("#cancel").click();
    else if (q.value || phase !== -1 || mode !== -1) reset();
    else q.blur();
    return;
  }
  if (trigger) {
    const options = [
        ...dropdown.querySelectorAll("input,button:not([hidden])"),
      ],
      i = options.indexOf(document.activeElement);
    if (
      key === "Tab" &&
      (!options.length ||
        (!ev.shiftKey && i === options.length - 1) ||
        (ev.shiftKey && i === 0))
    ) {
      closePop(true);
      return;
    }
    if ((key === "ArrowDown" || key === "ArrowUp") && options.length) {
      ev.preventDefault();
      options[
        (i + options.length + (key === "ArrowDown" ? 1 : -1)) % options.length
      ].focus();
    }
    if (key === "Enter" && ev.target.tagName === "INPUT") options[1]?.click();
    return;
  }
  if ((ev.metaKey || ev.ctrlKey) && key.toLowerCase() === "k") {
    ev.preventDefault();
    pickProject($("#main").inert ? $("#findproj") : $("#current"));
    return;
  }
  if ($("#main").inert) return;
  if (key === "/" && ev.target !== q) {
    ev.preventDefault();
    q.focus();
    q.select();
    return;
  }
  const row = ev.target.closest("tbody tr");
  if (row && ["ArrowDown", "ArrowUp"].includes(key)) {
    ev.preventDefault();
    const next =
      key === "ArrowDown" ? row.nextElementSibling : row.previousElementSibling;
    if (next)
      next.cells[ev.target.closest("td").cellIndex]
        .querySelector("button,input")
        ?.focus();
  }
  if (row && key === " " && ev.target.classList.contains("key")) {
    ev.preventDefault();
    selectItem(
      view.findIndex((v) => v.id === +row.dataset.id),
      !picked.has(+row.dataset.id),
      ev.shiftKey,
    );
  }
  if (ev.target === q && (key === "ArrowDown" || key === "Enter")) {
    ev.preventDefault();
    $("#rows .key")?.focus();
  }
});
const original = "<!doctype html>" + document.documentElement.outerHTML;

const cache = new Map(),
  plans = new Map(),
  scope = () => p + "-" + e,
  modal = $("#modal"),
  extra = $("#extra"),
  external = $("#external"),
  logo = $(".brand .logotype").outerHTML;
const descriptions = {
  LOG_LEVEL: "Niveau minimal des événements envoyés au journal.",
  API_TIMEOUT_MS: "Délai maximal de réponse de l’API, en millisecondes.",
  DATABASE_URL: "Adresse de la base principale.",
  FEATURE_NEW_CHECKOUT: "Active le nouveau parcours de paiement.",
};
const demoValue = (n) =>
  ({
    LOG_LEVEL: "info",
    API_TIMEOUT_MS: "5000",
    APP_PORT: "3000",
    APP_LOCALE: "fr-FR",
    DATABASE_URL: "postgres://demo.invalid/atlas",
    REDIS_URL: "redis://demo.invalid:6379",
    SMTP_HOST: "smtp.demo.invalid",
    FEATURE_NEW_CHECKOUT: "false",
    CACHE_TTL: "3600",
    MAX_UPLOAD_SIZE: "10485760",
    APP_NAME: "Atlas",
    APP_ENV: "production",
  })[n] || "demo_" + n.toLowerCase();
const esc = (t) =>
  String(t ?? "").replace(
    /[&<>"']/g,
    (c) =>
      ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[
        c
      ],
  );
const act = (id, t, ico = "", cls = "") =>
  `<button type="button" class="btn ${cls}" data-act="${id}">${ico ? icon(ico) : ""}${t}</button>`;
const tag = (i, time = "22:00") =>
  `<span class="state ${styles[i]}">${icon(stateIcons[i])}${states[i]}${i === 1 ? " · " + esc(time) : ""}</span>`;
const kind = (t) =>
  `<span class="kind ${t ? "" : "hot"}">${icon(t ? "rotate-cw" : "zap")}${types[t]}</span>`;
const field = (label, id, value = "", type = "text", other = "") =>
  `<label class="field">${label}<input type="${type}" id="${id}" autocomplete="off" value="${esc(value)}" ${other}></label>`;
const note = (t) => `<p class="note">${t}</p>`;
const actions = (primary, secondary = "Annuler", add = "") =>
  `<footer>${add}<span class="grow"></span>${secondary ? act("dismiss", secondary) : ""}<button class="btn primary" type="submit">${primary}</button></footer>`;
const failure = (t) => {
  const el = modal.open
    ? $("#modal [role=alert]")
    : $("#external [role=alert]");
  if (el) {
    el.textContent = t;
    el.hidden = false;
    el.focus();
  }
};
const warning = '<div role="alert" class="problem" tabindex="-1" hidden></div>';
let route = "",
  nextId = 120,
  account = "Lucas Morel",
  mail = "lucas@example.invalid",
  activeSetting = 0,
  backup = true,
  backupTime = "03:30",
  tokenNumber = 0,
  offline = true,
  first = false,
  modalTimer,
  historyLog = [],
  extraApps = [],
  undoFocus;
const clock = () =>
  new Date().toLocaleTimeString("fr-FR", {
    hour: "2-digit",
    minute: "2-digit",
  });
const log = (action, key, who = account, ctx = projects[p] + " · " + envs[e]) =>
  historyLog.unshift([clock(), who, action, key, ctx]);
historyLog = [
  ["14:32", "Lucas Morel", "Modification", "LOG_LEVEL", "Atlas · Production"],
  ["14:30", "atlas-api", "Lecture", "DATABASE_URL", "Atlas · Production"],
  [
    "14:25",
    "Lucas Morel",
    "Lecture",
    "STRIPE_SECRET_KEY",
    "Atlas · Production",
  ],
  ["14:21", "atlas-api", "Refus", "API_TIMEOUT_MS", "Atlas · Production"],
  ["14:14", "Lucas Morel", "Planification", "REDIS_URL", "Atlas · Production"],
  ["13:52", "Lucas Morel", "Connexion", "Compte", "Braise"],
];
function showDialog(
  title,
  body,
  ok,
  wide = false,
  eyebrow = projects[p] + " · " + envs[e],
) {
  closePop();
  clearTimeout(modalTimer);
  if (!modal.open) undoFocus = document.activeElement;
  modal.className = wide ? "wide" : "";
  modal.innerHTML = `<form method="dialog" class="form"><div class="dlghead"><div><div class="eyebrow">${esc(eyebrow)}</div><h2 id="modalName">${esc(title)}</h2></div><button type="button" data-act="dismiss" class="iconbtn" aria-label="Fermer">${icon("x")}</button></div>${warning}${body}</form>`;
  modal.querySelector("form").onsubmit = (event) => {
    event.preventDefault();
    ok?.(event);
  };
  if (!modal.open) modal.showModal();
  modal.scrollTop = 0;
  (
    modal.querySelector(
      "[autofocus],input:not([type=hidden]):not(:disabled):not([readonly]),textarea",
    ) || modal.querySelector("button")
  ).focus({ preventScroll: true });
}
modal.onclose = () => {
  clearTimeout(modalTimer);
  modal.innerHTML = "";
  if (undoFocus?.isConnected) undoFocus.focus({ preventScroll: true });
};
function go(path) {
  if (modal.open) modal.close();
  closePop();
  if (location.hash === "#" + path) router();
  else location.hash = path;
}
const pageNames = {
  accueil: "Accueil",
  applications: "Applications",
  journal: "Journal",
  reglages: "Réglages",
  connexion: "Connexion",
  premier: "Premier lancement",
  charte: "Charte graphique",
  systeme: "Design system",
  projet: "Projet",
};
function activate(key) {
  route = key;
  const project = key === "projet",
    full = ["connexion", "premier", "charte", "systeme"].includes(key);
  if (narrow.matches && document.body.classList.contains("open"))
    toggleNav(false);
  $("#side").hidden = $("#main").hidden = full;
  external.hidden = !full;
  if (!full) external.innerHTML = "";
  $(".content").hidden =
    $(".crumb").hidden =
    $("#connections").hidden =
    $("#keyboard").hidden =
      !project;
  $(".skip").hidden = !project;
  extra.hidden = full || project;
  $("#pagetitle").hidden = project;
  $("#pagetitle").textContent = pageNames[key];
  if (!project) {
    document.title = pageNames[key] + " — Braise";
    $$("#projects button").forEach((x) => x.removeAttribute("aria-current"));
    $$("#projects .live").forEach((x) => x.remove());
  }
  $$("nav [data-later]").forEach((x) => {
    x.removeAttribute("aria-current");
    if (x.dataset.later === pageNames[key])
      x.setAttribute("aria-current", "page");
  });
  if (project) extra.innerHTML = "";
  window.scrollTo(0, 0);
  extra.scrollTop = 0;
}
function router() {
  closePop();
  if (modal.open) modal.close();
  let key = location.hash.slice(1);
  if (!Object.hasOwn(pageNames, key)) key = "projet";
  if (!cache.size) {
    build();
    projectNav();
  }
  if (key === "projet") {
    section();
    return;
  }
  activate(key);
  ({
    accueil: home,
    applications: apps,
    journal: journal,
    reglages: settings,
    connexion: login,
    premier: onboard,
    charte: manual,
    systeme: manual,
  })[key]();
}
window.addEventListener("hashchange", router);
function navigate(id) {
  if (id === "Nouvelle variable") edit();
  else if (id === "Import .env") importer();
  else go(Object.keys(pageNames).find((k) => pageNames[k] === id) || "projet");
}
const planTime = (key = scope()) => plans.get(key)?.label || "22:00";
const appList = (project = p, env = e) =>
  ["api", "web", "worker"]
    .slice(0, Math.max(1, (project === 0 ? 3 : 2) - env))
    .map((s) => projects[project].toLowerCase() + "-" + s)
    .filter(() => project < 9)
    .concat(
      extraApps
        .filter((a) => a.p === project && a.e === env)
        .map((a) => a.name),
    );
function connected(i, j, name) {
  return (
    !outages.has(i + "-" + j + ":" + name) &&
    !(offline && i === 1 && j === 0 && name === "sillage-web") &&
    !extraApps.some((a) => a.name === name && i === a.p && j === a.e && !a.on)
  );
}
function statusHeader() {
  const n = appList().filter((s) => connected(p, e, s)).length;
  $("#connections").classList.toggle("noApp", !n);
  $("#connections").innerHTML =
    icon("radio") +
    "<span>" +
    n +
    (n > 1 ? " applications connectées" : " application connectée") +
    "</span>";
  $("#restart").hidden = !items.some((x) => x.state === 1);
  $("#restart").innerHTML =
    icon("clock-3") + "Redémarrage · " + planTime() + icon("chevron-right");
  $("#restart").setAttribute(
    "aria-label",
    "Redémarrage groupé · " + planTime(),
  );
}
$("#connections").onclick = () => go("applications");
const pageHead = (title, desc, buttons = "") =>
  `<div class="pageHead"><div><h1>${title}</h1>${note(desc)}</div>${buttons}</div>`;
function panel(title, body) {
  return `<section class="block"><h2>${title}</h2>${body}</section>`;
}
function line(main, sub, aside = "") {
  return `<div class="entry"><div><strong>${main}</strong>${sub ? note(sub) : ""}</div>${aside}</div>`;
}
function home() {
  const issues = [],
    later = [];
  for (const [key, ls] of cache) {
    const [pi, ei] = key.split("-").map(Number),
      label = projects[pi] + " · " + envs[ei];
    const pending = ls.filter((v) => v.state === 1);
    ls.filter((v) => v.state === 3).forEach((v) =>
      issues.push(
        line(
          icon("circle-alert") + " " + v.name + " refusée",
          label +
            " · " +
            (v.reason || "Délai hors limites. Ancienne valeur rétablie."),
          act("fix:" + key + ":" + v.id, "Examiner"),
        ),
      ),
    );
    if (pending.length)
      later.push(
        line(
          icon("clock-3") + " " + planTime(key) + " · " + label,
          pending.length +
            " modification" +
            (pending.length === 1 ? "" : "s") +
            " en attente",
          act("plan:" + key, "Gérer"),
        ),
      );
  }
  for (const item of outages) {
    const [key, svc] = item.split(":");
    const [i, j] = key.split("-").map(Number);
    issues.push(
      line(
        icon("unplug") + svc,
        projects[i] + " · " + envs[j] + " · Déconnectée",
        act("lost:" + key, "Vérifier"),
      ),
    );
  }
  for (const a of extraApps.filter((t) => !t.on)) {
    issues.push(
      line(
        icon("unplug") + a.name,
        projects[a.p] + " · " + envs[a.e] + " · Déconnectée",
        act("lost:" + a.p + "-" + a.e, "Vérifier"),
      ),
    );
  }
  if (offline)
    issues.push(
      line(
        icon("unplug") + " sillage-web",
        "Sillage · Production · Déconnectée depuis 8 min",
        act("lost", "Vérifier"),
      ),
    );
  const overview = projects
    .map((name, i) => {
      let online = appList(i, 0).filter((s) => connected(i, 0, s)).length;
      return `<button class="projectRow" data-project="${i}">${mark(i)}<strong>${name}</strong><span>${appList(i, 0).join(" · ") || "Aucune application"}</span><b class="${online && online === appList(i, 0).length ? "alive" : ""}">${icon(online && online === appList(i, 0).length ? "radio" : "unplug")}${online} / ${appList(i, 0).length}</b>${icon("chevron-right")}</button>`;
    })
    .join("");
  extra.innerHTML =
    pageHead(
      "Accueil",
      "État des projets et prochains changements.",
      act("newProj", "Nouveau projet", "plus", "primary"),
    ) +
    `<div class="split">${panel("À vérifier", issues.join("") || note("Tout est en ordre."))}${panel("Redémarrages", later.join("") || note("Aucun redémarrage prévu."))}</div>` +
    panel("Projets · Production", overview);
}
function newProject() {
  showDialog(
    "Créer un projet",
    field(
      "Nom du projet",
      "pname",
      "",
      "text",
      'maxlength="30" required placeholder="Ex. Atelier" pattern="[A-Za-z][A-Za-z0-9_-]*"',
    ) +
      note("Production, Préproduction et Développement seront créés.") +
      actions("Créer le projet"),
    () => {
      const name = $("#pname").value;
      if (projects.some((x) => name.toLowerCase() === x.toLowerCase()))
        return failure("Ce projet existe déjà.");
      projects.push(name);
      p = projects.length - 1;
      e = 0;
      log("Création", name);
      modal.close();
      go("projet");
    },
    false,
    "Braise",
  );
}
function onboard() {
  external.innerHTML = `<div class="gate">${logo}<div class="gateBody"><div class="eyebrow">Premier lancement</div><h1>Ton premier projet</h1>${note("Le coffre est vide. Crée un projet, puis importe un fichier .env ou ajoute une variable.")}${act("newProj", "Créer un projet", "plus", "primary")}<a href="#accueil">Explorer les projets de démonstration</a></div></div>`;
}
function login(step = 0) {
  external.innerHTML = `<div class="gate">${logo}<form class="gateBody form"><div class="eyebrow">Connexion · ${step + 1} / 2</div><h1>${step ? "Confirmer ton identité" : "Ouvrir Braise"}</h1>${warning}${step ? otp() : field("Mot de passe", "pwd", "", "password", 'required autocomplete="off"') + note("Mot de passe de démonstration · <code>braise</code>")}<button class="btn primary">${step ? "Se connecter" : "Continuer"}</button>${step ? act("backLogin", "Retour") : ""}<a href="#charte">Guide de style</a></form></div>`;
  $("#external input").focus();
  $("#external form").onsubmit = (ev) => {
    ev.preventDefault();
    if (!step)
      return $("#pwd").value === "braise"
        ? login(1)
        : failure("Mot de passe incorrect.");
    if (!checkCode()) return;
    log("Connexion", "Compte", account, "Braise");
    go("accueil");
  };
}
function otp() {
  return (
    field(
      "Code à six chiffres",
      "pin",
      "",
      "text",
      'inputmode="numeric" maxlength="6" required class="pin" placeholder="000000"',
    ) + note("Code de démonstration · <code>123456</code>")
  );
}
function checkCode() {
  if ($("#pin").value !== "123456") {
    failure("Code incorrect. Saisis les six chiffres.");
    return false;
  }
  return true;
}
function unlock(v, cb) {
  showDialog(
    "Confirmer ton identité",
    note(
      "Accès à <code>" +
        v.name +
        "</code>. Cette lecture sera inscrite au journal.",
    ) +
      otp() +
      actions("Afficher"),
    () => {
      if (!checkCode()) return;
      log("Lecture", v.name);
      if (cb) return cb();
      showDialog(
        v.name,
        field(
          "Valeur active",
          "visible",
          v.value,
          "text",
          'readonly class="mono"',
        ) +
          (v.state === 1
            ? field(
                "En attente · " + planTime(),
                "upcoming",
                v.pending,
                "text",
                'readonly class="mono"',
              )
            : "") +
          note("Masquage automatique dans 20 secondes.") +
          actions("Masquer", ""),
        () => modal.close(),
      );
      modalTimer = setTimeout(() => modal.close(), 20000);
    },
  );
}
function journal() {
  extra.innerHTML =
    pageHead(
      "Journal",
      "Les lectures et les changements sont consignés sans leurs valeurs.",
    ) +
    `<div class="tools"><div class="search">${icon("search")}<input type="text" id="logsearch" aria-label="Filtrer le journal" placeholder="Nom, auteur, projet…"></div><select id="logfilter" aria-label="Action"><option value="">Toutes les actions</option>${[...new Set(historyLog.map((r) => r[2]))].map((x) => "<option>" + esc(x) + "</option>").join("")}</select></div><div id="events"></div>`;
  function draw() {
    $("#events").innerHTML =
      historyLog
        .filter(
          (r) =>
            r
              .join(" ")
              .toLowerCase()
              .includes($("#logsearch").value.toLowerCase()) &&
            (!$("#logfilter").value || r[2] === $("#logfilter").value),
        )
        .map(
          ([t, w, a, k, c]) =>
            `<div class="event"><time>${t}</time><span>${esc(w)}</span><strong>${esc(a)}</strong><code>${esc(k)}</code><span>${esc(c)}</span></div>`,
        )
        .join("") || note("Aucune entrée correspondante.");
  }
  $("#logsearch").oninput = $("#logfilter").onchange = draw;
  draw();
}
const command = (n) => "braise connect --app " + n + " --token-stdin";
function apps() {
  extra.innerHTML =
    pageHead(
      "Applications",
      "Connexions simulées · " + projects[p] + " · " + envs[e],
      act("addApp", "Brancher une application", "plus", "primary"),
    ) +
    `<div class="tools"><select id="aproj" aria-label="Projet">${projects.map((n, i) => '<option value="' + i + '" ' + (i === p ? "selected" : "") + ">" + n + "</option>").join("")}</select><select id="aenv" aria-label="Environnement">${envs.map((n, i) => '<option value="' + i + '" ' + (i === e ? "selected" : "") + ">" + n + "</option>").join("")}</select></div><div id="applist"></div>`;
  const draw = () => {
    $("#applist").innerHTML =
      appList()
        .map((n, i) => {
          const on = connected(p, e, n);
          return `<article class="block"><div class="pageHead"><div><h2>${esc(n)}</h2><span class="signal ${on ? "alive" : ""}">${icon(on ? "radio" : "unplug")}${on ? "Connectée · à l’instant" : "Déconnectée · aucun signal"}</span></div>${act("toggle:" + i, on ? "Simuler une coupure" : "Simuler la reconnexion")}</div><div class="command"><code>${esc(command(n))}</code>${act("copyCmd:" + i, "Copier", "copy")}</div>${line("Jeton · ••••••••", "Visible uniquement à sa création.", act("rotate:" + i, "Renouveler"))}</article>`;
        })
        .join("") || note("Aucune application. Branche ton premier service.");
  };
  $("#aproj").onchange = $("#aenv").onchange = () => {
    p = +$("#aproj").value;
    e = +$("#aenv").value;
    build();
    projectNav();
    activate("applications");
    apps();
  };
  draw();
}
const outages = new Set();
function switchApp(i) {
  const n = appList()[i],
    a = extraApps.find((x) => x.p === p && x.e === e && x.name === n);
  if (a) a.on = !a.on;
  else if (n === "sillage-web" && p === 1 && !e) offline = !offline;
  else {
    let id = scope() + ":" + n;
    outages.has(id) ? outages.delete(id) : outages.add(id);
  }
  log(connected(p, e, n) ? "Reconnexion" : "Déconnexion", n);
  apps();
}
function token(i) {
  const adding = i === undefined;
  showDialog(
    adding ? "Brancher une application" : "Renouveler le jeton",
    adding
      ? field(
          "Nom du service",
          "aname",
          "",
          "text",
          'pattern="[a-z][a-z0-9-]{1,39}" placeholder="atlas-tasks" required',
        )
      : note(
          "Le jeton actuel de " +
            appList()[i] +
            " sera invalidé dans la simulation.",
        ) + note("Une seule copie sera affichée."),
    () => {
      let n = adding ? $("#aname").value : appList()[i];
      if (adding && appList().includes(n))
        return failure("Ce nom est déjà utilisé.");
      if (adding) extraApps.push({ p, e, name: n, on: false });
      else if (connected(p, e, n)) switchApp(i);
      log("Création du jeton", n);
      apps();
      let key =
        "br_demo_invalide_" + String(++tokenNumber).padStart(3, "0") + "_" + n;
      showDialog(
        "Copier le jeton",
        note("Ce jeton fictif disparaîtra à la fermeture.") +
          field("Jeton", "tok", key, "text", 'readonly class="mono"') +
          act("copyToken", "Copier le jeton", "copy") +
          note("Commande de démonstration") +
          '<code class="command">' +
          command(n) +
          "</code>" +
          actions("J’ai terminé", ""),
        () => modal.close(),
      );
    },
  );
  modal
    .querySelector("form")
    .insertAdjacentHTML(
      "beforeend",
      actions(adding ? "Créer le jeton" : "Renouveler"),
    );
}
function settings() {
  extra.innerHTML =
    pageHead("Réglages", "Préférences locales de la démonstration.") +
    `<div class="segment">${["Compte", "Sécurité", "Sauvegardes"].map((l, i) => act("setting:" + i, l, "", i === activeSetting ? "chosen" : "")).join("")}</div><form class="form block settings">${
      [
        field(
          "Nom affiché",
          "account",
          account,
          "text",
          'required maxlength="45"',
        ) +
          field("Adresse e-mail", "mail", mail, "email", "required") +
          line(
            "Apparence",
            "Sombre ou claire",
            act("theme", "Changer le thème"),
          ) +
          actions("Enregistrer", ""),
        line(
          "Double authentification",
          "Activée · Code à six chiffres",
          icon("circle-check"),
        ) +
          line(
            "Codes de récupération",
            "Exemples pour la maquette",
            act("recovery", "Afficher"),
          ) +
          line(
            "Session actuelle",
            "Navigateur · Cet appareil",
            act("logout", "Se déconnecter"),
          ),
        `<label class="checkline"><input id="backup" type="checkbox" ${backup ? "checked" : ""}>Sauvegarde automatique</label>` +
          field("Heure locale", "backupTime", backupTime, "time", "required") +
          note(
            "Aperçu de la planification. Aucune sauvegarde de secrets n’est créée.",
          ) +
          line(
            "Export de démonstration",
            "Liste des noms et des types du projet courant.",
            act("export", "Exporter en JSON"),
          ) +
          actions("Enregistrer", ""),
      ][activeSetting]
    }</form>`;
  $(".settings").onsubmit = (ev) => {
    ev.preventDefault();
    if (!activeSetting) {
      account = $("#account").value.trim() || account;
      mail = $("#mail").value;
      $(".profile>div:nth-child(2)").firstChild.textContent = account;
      $(".avatar").textContent = account.slice(0, 2).toUpperCase();
    } else {
      backup = $("#backup").checked;
      backupTime = $("#backupTime").value;
    }
    say("Préférences enregistrées pour cette session");
  };
}

function edit(v, draft = {}) {
  const past = v?.history || [],
    isNew = !v;
  const old =
    past[0]?.value ??
    (v?.name === "LOG_LEVEL"
      ? "warn"
      : v?.name === "API_TIMEOUT_MS"
        ? "3000"
        : "demo_precedente");
  const selectedType = draft.type ?? v?.type ?? 0;
  const detail =
    v?.state === 3
      ? `<div class="problem">${icon("circle-x")} ${v.reason || "Délai hors limites (100 à 30 000 ms)."} L’ancienne valeur a été rétablie.</div>`
      : v?.state === 1
        ? `<div class="problem">Changement prévu · ${planTime()}. La valeur actuelle reste active.</div>`
        : "";
  showDialog(
    isNew ? "Nouvelle variable" : v.name,
    detail +
      (isNew
        ? field(
            "Nom",
            "keyName",
            draft.name,
            "text",
            'required maxlength="64" pattern="[A-Za-z_][A-Za-z0-9_]*" placeholder="LOG_LEVEL" class="mono"',
          )
        : "") +
      field(
        "Nouvelle valeur",
        "newVal",
        draft.value ?? "",
        "text",
        'class="mono" placeholder="Valeur de démonstration" required',
      ) +
      note("Maquette locale · Utilise uniquement des données fictives.") +
      field(
        "Description",
        "description",
        draft.desc ?? v?.desc ?? "",
        "text",
        'maxlength="180" placeholder="Usage de la variable"',
      ) +
      `<fieldset><legend>Application</legend>${types.map((s, i) => `<label class="choice"><input name="apply" type="radio" value="${i}" ${selectedType === i ? "checked" : ""}>${kind(i)}<small>${i ? "Choisir l’heure" : "Sans coupure"}</small></label>`).join("")}</fieldset>` +
      (v
        ? `<section class="past"><h3>Historique</h3>${[...(past.length ? past : [{ value: old, time: "Hier, 17:40" }])].map((r, i) => line("Version précédente · " + (i + 1), r.time, act("compare:" + i, "Comparer"))).join("")}</section>`
        : "") +
      actions(selectedType ? "Choisir l’heure" : "Enregistrer"),
    () => {
      let d = readDraft();
      if (isNew && items.some((a) => a.name === d.name))
        return failure("Ce nom existe déjà.");
      if (d.type) schedule([d], () => edit(v, d));
      else commit([d], null);
    },
  );
  function readDraft() {
    return {
      name: v?.name || $("#keyName").value,
      value: $("#newVal").value,
      type: +$('#modal input[name="apply"]:checked').value,
      desc: $("#description").value,
    };
  }
  $$('#modal input[name="apply"]').forEach(
    (r) =>
      (r.onchange = () =>
        ($("#modal button[type=submit]").textContent = +r.value
          ? "Choisir l’heure"
          : "Enregistrer")),
  );
  $$("#modal .past button").forEach(
    (b, i) =>
      (b.onclick = () => {
        const d = readDraft(),
          value = past[i]?.value ?? old;
        unlock(v, () => {
          showDialog(
            "Comparer les versions",
            field(
              "Valeur active",
              "before",
              v.value,
              "text",
              'readonly class="mono"',
            ) +
              field(
                "Ancienne valeur",
                "after",
                value,
                "text",
                'readonly class="mono"',
              ) +
              note("Le retour prépare une modification à confirmer.") +
              actions("Reprendre cette valeur", "", act("editBack", "Retour")),
            () => edit(v, { ...d, value }),
            false,
            v.name,
          );
          $('[data-act="editBack"]').onclick = () => edit(v, d);
          modalTimer = setTimeout(() => modal.close(), 20000);
        });
      }),
  );
}
function localDate(d = new Date()) {
  return new Date(+d - d.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 10);
}
function schedule(changes = [], back = null) {
  const pending = items.filter(
    (v) =>
      v.state === 1 && !changes.some((d) => d.name === v.name && d.type === 0),
  );
  const namesToApply = [
    ...new Set([
      ...pending.map((v) => v.name),
      ...changes.filter((d) => d.type === 1).map((d) => d.name),
    ]),
  ];
  const now = new Date(),
    date = new Date();
  date.setHours(22, 0, 0, 0);
  if (date <= now) date.setDate(date.getDate() + 1);
  const preset = plans.get(scope()) || {
    label: "22:00",
    date: localDate(date),
    time: "22:00",
  };
  const when =
    preset.date === localDate()
      ? "Aujourd’hui"
      : new Date(preset.date + "T12:00").toLocaleDateString("fr-FR", {
          day: "numeric",
          month: "long",
        });
  const hot = changes.filter((d) => !d.type).length;
  showDialog(
    "Redémarrage groupé",
    note(
      "Une seule interruption pour " +
        namesToApply.length +
        " changement" +
        (namesToApply.length > 1 ? "s" : "") +
        ". Les valeurs actuelles restent actives jusque-là.",
    ) +
      `<div class="chips">${namesToApply.map((n) => "<code>" + n + "</code>").join("")}</div>${hot ? note(hot + " à chaud dès la confirmation.") : ""}
 <fieldset><legend>Heure locale</legend>${["Maintenant", when + " à " + preset.time, "Date et heure précises"].map((l, i) => `<label class="choice"><input type="radio" name="when" value="${i}" ${i === 1 ? "checked" : ""}>${l}</label>`).join("")}</fieldset>
 <div class="split" id="customWhen" hidden>${field("Date", "day", preset.date, "date", 'min="' + localDate() + '"')}${field("Heure", "hour", preset.time, "time")}</div>` +
      actions(
        changes.length ? "Confirmer" : "Enregistrer",
        "",
        back ? act("goback", "Retour") : act("cancelPlan", "Annuler le groupe"),
      ),
    () => {
      const choice = +$('#modal input[name="when"]:checked').value;
      let plan = choice === 0 ? null : { ...preset };
      if (choice === 2) {
        const day = $("#day").value,
          time = $("#hour").value;
        if (!day || !time || !(new Date(day + "T" + time) > new Date()))
          return failure("Choisis une date et une heure futures.");
        plan = {
          time,
          date: day,
          label:
            (day === localDate()
              ? ""
              : day.slice(8) + "/" + day.slice(5, 7) + " · ") + time,
        };
      }
      if (plan && new Date(plan.date + "T" + plan.time) <= new Date())
        return failure("Cette heure est passée. Choisis une autre heure.");
      commit(changes, plan, true);
    },
  );
  $$('#modal [name="when"]').forEach(
    (b) => (b.onchange = () => ($("#customWhen").hidden = b.value !== "2")),
  );
  if (back) $('[data-act="goback"]').onclick = back;
  else
    $('[data-act="cancelPlan"]').onclick = () =>
      showDialog(
        "Annuler le redémarrage ?",
        note(
          "Les " +
            pending.length +
            " changements en attente seront abandonnés. Les valeurs actives seront conservées.",
        ) + actions("Abandonner les changements", "Conserver"),
        () => {
          for (const a of pending) {
            log("Annulation", a.name);
            a.state = 0;
            a.pending = null;
            if (a.newEntry) items.splice(items.indexOf(a), 1);
          }
          plans.delete(scope());
          modal.close();
          refresh();
          say("Redémarrage annulé");
        },
      );
}
function commit(changes, plan, group = false) {
  const target = items,
    ctx = scope(),
    title = projects[p] + " · " + envs[e],
    active = [],
    appsNow = appList(),
    ready = appsNow.filter((n) => connected(p, e, n));
  if (group) {
    if (plan) plans.set(ctx, plan);
    else plans.delete(ctx);
  }
  const list = [...changes];
  if (group && !plan)
    target
      .filter((a) => a.state === 1 && !list.some((d) => d.name === a.name))
      .forEach((a) => list.push({ ...a, value: a.pending }));
  for (const d of list) {
    let a = target.find((x) => x.name === d.name);
    if (!a) {
      a = {
        id: ++nextId,
        newEntry: true,
        name: d.name,
        value: "",
        history: [],
      };
      target.unshift(a);
    } else {
      target.splice(target.indexOf(a), 1);
      target.unshift(a);
    }
    a.desc = d.desc ?? a.desc ?? "";
    a.type = d.type;
    a.pending = d.value;
    a.time = "À l’instant";
    a.reason = "";
    if (plan && a.type) {
      a.state = 1;
      log("Planification", a.name);
    } else {
      a.state = 2;
      active.push([a, d.value]);
      log("Modification", a.name);
    }
  }
  if (group && !changes.length && plan) log("Report", "Redémarrage");
  target.forEach((v, i) => (v.index = i));
  modal.close();
  reset();
  if (!active.length) {
    say("Redémarrage prévu · " + planTime());
    return;
  }
  const batch = Symbol();
  active.forEach(([a]) => (a.batch = batch));
  const good = [],
    bad = [];
  setTimeout(() => {
    for (const [a, next] of active) {
      if (a.batch !== batch || a.state !== 2) continue;
      const fail =
        a.name === "API_TIMEOUT_MS" &&
        (!Number.isInteger(+next) || +next < 100 || +next > 30000);
      if (fail) {
        a.state = 3;
        a.reason = "Délai attendu entre 100 et 30 000 ms.";
        bad.push(a);
        log("Refus", a.name, appsNow[0] || "Braise", title);
      } else if (
        appsNow.length &&
        appsNow.every((n) => connected(...ctx.split("-").map(Number), n))
      ) {
        if (!a.newEntry) a.history.unshift({ time: clock(), value: a.value });
        a.value = next;
        a.state = 0;
        a.newEntry = false;
        good.push(a);
        log("Application", a.name, "Braise", title);
      } else {
        a.resume = true;
        continue;
      }
      a.pending = null;
    }
    if (route === "accueil") {
      home();
      return;
    }
    if (ctx !== scope() || route !== "projet") return;
    const lastFocus = document.activeElement.closest("tr")?.dataset.id;
    render();
    if (lastFocus)
      $('#rows tr[data-id="' + lastFocus + '"] .key')?.focus({
        preventScroll: true,
      });
    for (const a of good)
      $('#rows tr[data-id="' + a.id + '"]')?.classList.add("applied");
    if (bad.length)
      say("Refus · " + bad[0].reason + " Ancienne valeur rétablie.");
    else if (good.length)
      confirmApplied(
        good.length === 1 ? good[0].name : good.length + " variables",
        ready.length,
      );
    else say("En attente de connexion des applications.");
  }, 1150);
}
function confirmApplied(key, num) {
  const toast = $("#toast");
  say("");
  clearTimeout(timer);
  toast.innerHTML = `<div class="receipt">${icon("circle-check")}<div><strong>${esc(key)} · ${typeof key === "string" && key.endsWith(" variables") ? "Appliquées" : "Appliquée"}</strong><small>${num} application${num > 1 ? "s" : ""} sur ${num} · Confirmation reçue</small></div></div>`;
  timer = setTimeout(() => {
    toast.hidden = true;
    toast.innerHTML = "";
  }, 4500);
}
function importer(raw = "") {
  showDialog(
    "Importer un .env",
    `<label id="drop" class="drop">${icon("upload")} Dépose un fichier ou clique pour le choisir<input type="file" id="envFile" aria-label="Choisir le fichier .env"></label><label class="field">Ou colle les lignes<textarea id="raw" class="mono" rows="7" placeholder="LOG_LEVEL=debug" required>${esc(raw)}</textarea></label>` +
      note(
        "Données fictives uniquement. Rien ne sera modifié avant la confirmation.",
      ) +
      act("sample", "Charger un exemple") +
      actions("Prévisualiser"),
    () => preview($("#raw").value),
    true,
  );
  $('[data-act="sample"]').onclick = () =>
    ($("#raw").value =
      "LOG_LEVEL=debug\nCACHE_TTL=3600\nFEATURE_REPORTS=true\nLIGNE SANS ÉGAL\nSMTP_HOST=mail.example.invalid");
  async function loadFile(f) {
    if (!f) return;
    if (f.size > 150000)
      return failure(
        "Fichier trop volumineux pour la maquette (150 ko maximum).",
      );
    try {
      $("#raw").value = await f.text();
    } catch {
      failure("Lecture impossible. Colle les lignes à la place.");
    }
  }
  $("#envFile").onchange = (ev) => loadFile(ev.target.files[0]);
  $("#drop").ondragover = (ev) => ev.preventDefault();
  $("#drop").ondrop = (ev) => {
    ev.preventDefault();
    loadFile(ev.dataTransfer.files[0]);
  };
}
function preview(raw) {
  const seen = new Set(),
    rows = [];
  raw.split(/\r?\n/).forEach((s, i) => {
    if (!s.trim() || s.trim().startsWith("#")) return;
    let m = s.trim().match(/^(?:export\s+)?([A-Za-z_]\w*)\s*=\s*(.*)$/);
    if (!m || seen.has(m[1])) {
      rows.push({
        name: "Ligne " + (i + 1),
        label: m ? "Doublon ignoré" : "Illisible",
        ok: false,
      });
      return;
    }
    let [, name, value] = m;
    if (/^['"]/.test(value)) {
      let quoted = value.match(/^(['"])(.*?)\1\s*(?:#.*)?$/);
      if (!quoted) {
        rows.push({ name: "Ligne " + (i + 1), label: "Illisible", ok: false });
        return;
      }
      value = quoted[2];
    } else value = value.replace(/\s+#.*$/, "").trim();
    seen.add(name);
    let prev = items.find((a) => a.name === name),
      ok = prev?.value !== value;
    rows.push({
      name,
      value,
      ok,
      type: prev?.type ?? 1,
      label: prev ? (ok ? "Modifiée" : "Inchangée") : "Nouvelle",
    });
  });
  const valid = rows.filter((v) => v.ok);
  showDialog(
    "Aperçu de l’import",
    note(
      valid.length +
        (valid.length > 1 ? " changements sur " : " changement sur ") +
        rows.length +
        " lignes. Les lignes inchangées ou illisibles seront ignorées.",
    ) +
      `<label class="checkline"><input id="allhot" type="checkbox">Tout appliquer à chaud</label><div class="preview">${rows.map((v, i) => `<div class="importRow"><code>${v.name}</code><span>${v.label}</span>${v.ok ? `<label><input type="checkbox" data-idx="${i}" ${!v.type ? "checked" : ""}> À chaud</label>` : "<span>Ignorée</span>"}</div>`).join("")}</div>` +
      note("Les lignes non cochées partiront au redémarrage.") +
      actions("Confirmer", "", act("backraw", "Retour")),
    () => {
      const ds = valid.map(({ name, value, type }) => ({ name, value, type }));
      if (!ds.length) return;
      ds.some((d) => d.type)
        ? schedule(ds, () => preview(raw))
        : commit(ds, null);
    },
    true,
  );
  const boxes = $$("#modal [data-idx]");
  function update() {
    valid.forEach((v, i) => (v.type = boxes[i].checked ? 0 : 1));
    const n = valid.filter((v) => !v.type).length;
    $("#allhot").checked = !!n && n === valid.length;
    $("#allhot").indeterminate = !!n && n !== valid.length;
    $("#modal button[type=submit]").disabled = !valid.length;
    $("#modal button[type=submit]").textContent =
      n === valid.length ? "Confirmer" : "Choisir l’heure";
  }
  boxes.forEach((b) => (b.onchange = update));
  $("#allhot").onchange = () => {
    boxes.forEach((b) => (b.checked = $("#allhot").checked));
    update();
  };
  update();
  $('[data-act="backraw"]').onclick = () => importer(raw);
}

function download(name, data, mime = "text/plain") {
  const a = document.createElement("a");
  a.download = name;
  a.href = URL.createObjectURL(
    new Blob([data], { type: mime + ";charset=utf-8" }),
  );
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 2000);
}
document.addEventListener("click", async (ev) => {
  const b = ev.target.closest("[data-act]");
  if (!b) return;
  const [action, arg, id] = b.dataset.act.split(":"),
    i = +arg;
  if (action === "dismiss") {
    modal.close();
    return;
  }
  if (action === "theme") {
    theme();
    if (route === "systeme" || route === "charte") {
      let y = window.scrollY;
      manual();
      window.scrollTo(0, y);
    }
    return;
  }
  if (action === "newProj") newProject();
  if (action === "backLogin") login();
  if (action === "logout") go("connexion");
  if (action === "setting") {
    activeSetting = i;
    settings();
  }
  if (action === "lost") {
    [p, e] = (arg || "1-0").split("-").map(Number);
    build();
    projectNav();
    go("applications");
  }
  if (action === "toggle") {
    switchApp(i);
    if (appList().every((n) => connected(p, e, n))) {
      items
        .filter((a) => a.resume)
        .forEach((a) => {
          a.resume = false;
          a.history.unshift({ time: clock(), value: a.value });
          a.value = a.pending;
          a.state = 0;
          a.pending = null;
          log("Application", a.name, "Braise");
        });
    }
  }
  if (action === "addApp") token();
  if (action === "rotate") token(i);
  if (action === "copyCmd") {
    await navigator.clipboard
      .writeText(command(appList()[i]))
      .then(() => say("Commande copiée"))
      .catch(() => say("Copie indisponible."));
  }
  if (action === "copyToken") {
    try {
      await navigator.clipboard.writeText($("#tok").value);
      b.textContent = "Jeton copié";
    } catch {
      $("#tok").select();
      b.textContent = "Sélectionné · Ctrl ou ⌘ C";
    }
  }
  if (action === "fix" || action === "plan") {
    [p, e] = arg.split("-").map(Number);
    history.replaceState(null, "", "#projet");
    section();
    if (action === "fix") edit(items.find((x) => x.id === +id));
    else schedule();
  }
  if (action === "recovery")
    showDialog(
      "Codes de récupération",
      otp() + actions("Vérifier"),
      () => {
        if (checkCode())
          showDialog(
            "Exemples de codes",
            "<code>demo-001 · demo-002 · demo-003</code>" +
              actions("Fermer", ""),
            () => modal.close(),
            false,
            "Sécurité",
          );
      },
      false,
      "Sécurité",
    );
  if (action === "export")
    download(
      "Braise-inventaire.json",
      JSON.stringify(
        items.map((v) => ({ nom: v.name, type: types[v.type] })),
        null,
        2,
      ),
      "application/json",
    );
});

const bookParts = {
  charte: [
    ["marque", "Identité"],
    ["logo", "Logo"],
    ["teintes", "Couleurs"],
    ["polices", "Typographie"],
    ["matiere", "Matière"],
    ["ton", "Voix"],
  ],
  systeme: [
    ["fondations", "Fondations"],
    ["controles", "Contrôles"],
    ["donnees", "Table"],
    ["statuts", "États"],
    ["dialogues", "Fenêtres"],
    ["feedback", "Retours"],
    ["acces", "Accessibilité"],
  ],
};
const sectionBook = (key, title, intro, body) =>
  `<section class="chapter" id="guide-${key}"><div class="eyebrow">Braise / ${route === "charte" ? "Charte graphique" : "Design system"}</div><h2>${title}</h2><p class="lead">${intro}</p>${body}</section>`;
const docRow = (a, b, c) =>
  `<div class="spec"><strong>${a}</strong><span>${b}</span><span>${c}</span></div>`;
const tokenCss = `:root, [data-theme="dark"] {
  color-scheme: dark;
  --bg: #111110;
  --side: #161615;
  --panel: #151514;
  --th: #1d1d1c;
  --control: #1b1b1a;
  --popover: #222221;
  --ink: #f5f4f1;
  --plain: #d1cfcc;
  --muted: #a9a7a4;
  --line: #2c2c2a;
  --edge: #393936;
  --check: #838387;
  --over: #222220;
  --selected: #2c2c2a;
  --accent: #ff7842;
  --negative: #f6f5f4;
  --neg-bg: #343431;
  --cta: #f5f4f1;
  --cta-ink: #19191b;
  --focus: #f4eee4;
  --veil: #05050599;
  --shadow: 0 12px 40px #0005,0 2px 6px #0002;
  --sans: Inter,system-ui,sans-serif;
  --mono: JetBrains,ui-monospace,monospace;
  --u: 4px;
  --r: 8px;
  --rs: 5px;
  --rl: 11px;
  --height: 55px;
  --sidebar: clamp(222px,17.4vw,264px);
  --gutter: clamp(28px,3vw,60px);
  --brand: #f8f2e9;
  --ember: #ff591d;
  --step-1: 4px;
  --step-2: 8px;
  --step-3: 12px;
  --step-4: 16px;
  --step-5: 20px;
  --step-6: 24px;
  --step-8: 32px;
  --step-12: 48px;
  --text-note: .8125rem;
  --text-label: .875rem;
  --text-body: 1rem;
  --text-section: 1.25rem;
  --text-title: 2rem;
  --motion: 160ms;
  --row-compact: 42px;
  --row-default: 55px;
  --r-round: 999px;
  --focus-width: 2px;
}
[data-theme="light"] {
  color-scheme: light;
  --bg: #fcfcfb;
  --side: #f3f3f1;
  --panel: #fff;
  --th: #f4f4f3;
  --control: #fff;
  --popover: #fff;
  --ink: #1e1e1f;
  --plain: #414146;
  --muted: #606066;
  --line: #dededc;
  --edge: #cbcbca;
  --check: #767679;
  --over: #f4f4f2;
  --selected: #e6e6e5;
  --accent: #aa390b;
  --negative: #242425;
  --neg-bg: #eeeef0;
  --cta: #202022;
  --cta-ink: #fff;
  --focus: #4a423d;
  --shadow: 0 10px 38px #211a1114,0 2px 4px #211a110a;
  --brand: #201e1c;
}
`,
  values = (str) =>
    Object.fromEntries(
      [...str.matchAll(/--([\w-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2]]),
    ),
  dark = values(tokenCss.split("}")[0]),
  light = { ...dark, ...values(tokenCss.split("}")[1]) };
function luminance(hex) {
  const t = hex.slice(1),
    rgb = (
      t.length === 3
        ? t
            .split("")
            .map((x) => x + x)
            .join("")
        : t
    )
      .match(/../g)
      .map((x) => parseInt(x, 16) / 255);
  return rgb.reduce(
    (s, n, i) =>
      s +
      [0.2126, 0.7152, 0.0722][i] *
        (n <= 0.04045 ? n / 12.92 : ((n + 0.055) / 1.055) ** 2.4),
    0,
  );
}
function contrast(a, b) {
  const x = luminance(a),
    y = luminance(b);
  return (
    ((Math.max(x, y) + 0.05) / (Math.min(x, y) + 0.05))
      .toFixed(2)
      .replace(".", ",") + " ∶ 1"
  );
}
function colors() {
  const labels = {
    bg: "Fond",
    panel: "Surface",
    selected: "Sélection",
    edge: "Filet",
    ink: "Texte",
    muted: "Secondaire",
    accent: "Activité",
    focus: "Focus",
  };
  return [dark, light]
    .map(
      (pal, i) =>
        `<div class="palette" data-theme="${i ? "light" : "dark"}"><h3>${i ? "Clair" : "Sombre"}</h3><div class="swatches">${Object.entries(
          labels,
        )
          .map(
            ([k, v]) =>
              `<button data-hex="${pal[k]}" title="Copier ${pal[k]}"><i style="background:${pal[k]}"></i><strong>${v}</strong><code>--${k}</code><code>${pal[k].toUpperCase()}</code></button>`,
          )
          .join("")}</div></div>`,
    )
    .join("");
}
function brandBook() {
  const logos = Object.keys(brandFiles);
  return (
    sectionBook(
      "logo",
      "Le cœur",
      "Deux formes minérales protègent une étincelle. Le vide entre elles laisse passer la chaleur. La silhouette reste reconnaissable à la taille d’un onglet.",
      `<div class="pair">${[0, 1].map((i) => `<div data-theme="${i ? "light" : "dark"}" class="signature"><div>${logo}</div>${act("logo:" + i, "Logo SVG", "arrow-down")}${act("logo:" + (i + 2), "Symbole SVG", "arrow-down")}</div>`).join("")}</div>
 <div class="spec sizes"><strong>Icône d’onglet</strong><span>${[16, 24, 32, 48].map((n) => '<i style="width:' + n + 'px">' + brandFiles[logos[4]] + "</i>").join("")}</span>${act("logo:4", "Icône SVG", "arrow-down")}</div>
 ${docRow("Réserve", "Un quart de la hauteur du symbole sur chaque côté.", "Pour un symbole de 32 px, conserver 8 px libres.")}
 ${docRow("Tailles minimales", "Signature complète à partir de 104 px de large.", "Sous 104 px, passer au symbole seul. À 16 px, utiliser l’icône optique.")}
 ${docRow("Intégrité", "Le lettrage est dessiné en courbes vectorielles.", "Conserver sa proportion, sa couleur et l’espace entre les deux formes.")}`,
    ) +
    sectionBook(
      "teintes",
      "Une couleur pour le vivant",
      "L’orange signale une connexion active, une application à chaud ou une valeur qui vient de changer. Clique sur une teinte pour copier son code.",
      colors() +
        docRow(
          "Étincelle du logo",
          "<code>#FF591D</code> · réservée au dessin du symbole.",
          "Pour le texte, utiliser la variable adaptée au thème, <code>--accent</code>.",
        ) +
        docRow(
          "Hiérarchie",
          "Action principale ivoire sur fond sombre, graphite sur fond clair.",
          "Un refus reste neutre et combine une croix, un libellé et une raison.",
        ),
    ) +
    sectionBook(
      "polices",
      "Une lecture à deux vitesses",
      "Inter guide le regard entre les actions. JetBrains Mono préserve la forme de chaque caractère dans les clés, les valeurs et les commandes.",
      `<div class="typeSample"><span>Inter</span><strong>Variables</strong><small>610 · 32 px · −0,048 em</small></div><div class="typeSample"><span>JetBrains Mono</span><code>LOG_LEVEL</code><small>500 · 14 px · −0,025 em</small></div>` +
        docRow(
          "Titre de page",
          "Inter 610 · 30 à 36 px",
          "Interligne 1,25. Un titre par vue.",
        ) +
        docRow(
          "Texte et contrôles",
          "Inter 400 à 550 · 14 à 16 px",
          "Interligne 1,45. Métadonnées secondaires à 13 px.",
        ) +
        docRow(
          "Code et chiffres",
          "JetBrains Mono 500 · 14 px",
          "Chiffres tabulaires pour les heures. Masque fixe à huit points.",
        ),
    ) +
    sectionBook(
      "matiere",
      "Graphite et lumière",
      "La matière se concentre aux bords de l’interface. Les surfaces qui portent du texte restent unies.",
      `<div class="pair"><div class="rock"></div><div class="rock porcelain"></div></div>` +
        docRow(
          "Surfaces",
          "Graphite en sombre. Porcelaine en clair.",
          "La fissure reste visible dans les deux thèmes.",
        ) +
        docRow(
          "Emplacements",
          "Pied de navigation, connexion et premier lancement.",
          "Éviter la matière derrière les valeurs et les contrôles.",
        ) +
        docRow(
          "Pictogrammes",
          "Lucide · trait de 1,75 à 2 unités.",
          "16 px dans la table, 18 px pour la navigation. Associer un libellé aux états.",
        ),
    ) +
    sectionBook(
      "ton",
      "Dire ce qui est actif",
      "Tutoyer avec sobriété. Nommer la variable, préciser le résultat, puis donner la prochaine action si nécessaire.",
      docRow(
        "Confirmation",
        "« LOG_LEVEL appliquée. »",
        "« 3 applications sur 3 ont confirmé. »",
      ) +
        docRow(
          "Attente",
          "« Redémarrage à 22:00. »",
          "« La valeur actuelle reste active jusque-là. »",
        ) +
        docRow(
          "Refus",
          "« Délai hors limites. »",
          "« L’ancienne valeur a été rétablie. »",
        ) +
        docRow(
          "Secret",
          "Ne citer que le nom de la variable.",
          "Aucune valeur dans le journal, les confirmations ou les messages d’erreur.",
        ),
    )
  );
}
function componentBook() {
  const showState = (i, text) =>
    `<div class="stateExample">${tag(i)}<span>${text}</span></div>`;
  const slots = [
    "step-1",
    "step-2",
    "step-3",
    "step-4",
    "step-5",
    "step-6",
    "step-8",
    "step-12",
  ];
  return (
    sectionBook(
      "fondations",
      "Rythme et dimensions",
      "Un pas de 4 px règle les espacements. Les coins restent nets sur les éléments denses et s’adoucissent sur les grandes surfaces.",
      `<div class="ruleScale">${slots.map((k) => `<div><b style="height:var(--${k})"></b><code>${dark[k]}</code><small>--${k}</small></div>`).join("")}</div><div class="radii">${[
        ["rs", "Touches"],
        ["r", "Champs"],
        ["rl", "Surfaces"],
        ["r-round", "Avatar"],
      ]
        .map(
          ([k, l]) =>
            `<div><i style="border-radius:var(--${k})"></i><strong>${l}</strong><code>--${k} · ${dark[k]}</code></div>`,
        )
        .join("")}</div>` +
        docRow(
          "Disposition",
          "Au-delà de 1 050 px, navigation fixe de 222 à 264 px, réduite à 210 px sur petit ordinateur.",
          "À 1 050 px et moins, panneau replié. À 780 px, les cellules se superposent.",
        ) +
        docRow(
          "Densité",
          "Ligne standard de 55 px, 50 px sur écran bas.",
          "Mode compact de 42 px. Marges de 12 à 60 px selon la largeur.",
        ) +
        `<div class="lineup">${act("css", "Télécharger les variables CSS", "arrow-down")}<a href="#charte" class="btn">Voir les couleurs</a></div><details><summary>Afficher les variables des deux thèmes</summary><pre>${tokenCss}</pre></details>`,
    ) +
    sectionBook(
      "controles",
      "Boutons et champs",
      "Une seule action principale par décision. Un champ conserve son libellé après la saisie. Les exemples ci-dessous sont interactifs.",
      `<div class="surface form"><div class="lineup">${act("try", "Enregistrer", "check", "primary")}${act("resetDemo", "Réinitialiser")}<button class="btn" disabled>Indisponible</button>${act("revealDemo", "Afficher", "eye")}</div><div class="split">${field("Nom", "demoName", "LOG_LEVEL", "text", 'class="mono"') + field("Valeur fictive", "demoText", "info", "password", 'class="mono"')}</div><div class="lineup"><label class="checkline"><input type="checkbox" checked> Appliquer à chaud</label><select aria-label="Environnement de démonstration"><option>Production</option><option>Préproduction</option><option>Développement</option></select></div><div id="fieldMessage" role="status"></div></div>` +
        docRow(
          "Bouton",
          "38 px de haut · rayon 8 px · icône de 16 px.",
          "Au survol, éclaircir la surface. Le focus est un trait de 2 px séparé par 2 px.",
        ) +
        docRow(
          "Champ",
          "42 px de haut · saisie 15 px, 16 px sur mobile.",
          "Préciser le format attendu et la correction à effectuer.",
        ),
    ) +
    sectionBook(
      "donnees",
      "Table des variables",
      "Les colonnes Type et État répondent à deux questions distinctes. Comment le changement part-il ? Que confirme l’application ?",
      `<div class="surface demoTable"><div class="lineup">${act("density", "Densité compacte", "sliders-horizontal")}<span id="dtcount" class="note">0 sélectionnée</span></div><div class="demoGrid">${[
        ["Nom", "Type", "État"],
        ["LOG_LEVEL", 0, 0],
        ["DATABASE_URL", 1, 1],
        ["API_TIMEOUT_MS", 0, 3],
      ]
        .map(
          ([n, t, s], i) =>
            `<div>${i ? '<input type="checkbox" aria-label="Sélectionner ' + n + '">' : "<span></span>"}<code>${n}</code>${i ? kind(t) + tag(s) : "<span>Type</span><span>État</span>"}</div>`,
        )
        .join(
          "",
        )}</div></div><a class="btn" href="#projet">Tester les 80 variables</a>`,
    ) +
    sectionBook(
      "statuts",
      "Du changement à la confirmation",
      "Le pictogramme et le texte donnent le même renseignement, même en niveaux de gris.",
      `<div class="lineup kinds">${kind(0)}${kind(1)}</div><div class="surface">${showState(0, "La nouvelle valeur est active. Chaque application a répondu.") + showState(1, "La valeur précédente reste active. L’heure ouvre le groupe de redémarrage.") + showState(2, "Le changement est envoyé. Les confirmations sont encore attendues.") + showState(3, "Le service a rejeté le changement. Donner le motif et confirmer le rétablissement.")}</div>`,
    ) +
    sectionBook(
      "dialogues",
      "Fenêtres et planification",
      "Le dialogue indique toujours le projet et l’environnement. Échap ferme la fenêtre et rend le focus au contrôle d’origine.",
      `<div class="surface lineup">${act("demoCode", "Demander le code", "eye")}${act("demoTime", "Choisir une heure", "clock-3")}${act("demoImport", "Aperçu .env", "upload")}</div>` +
        docRow(
          "Disposition",
          "Largeur de 482 px, ou 668 px pour un import.",
          "Sur téléphone, conserver 12 px de marge et faire défiler le contenu.",
        ) +
        docRow(
          "Date et heure",
          "Maintenant, créneau proposé ou instant précis.",
          "Présenter la liste des clés concernées avant la confirmation.",
        ),
    ) +
    sectionBook(
      "feedback",
      "Retour immédiat",
      "À la dernière confirmation, la ligne prend brièvement la couleur de la braise. Le message indique combien de services ont répondu.",
      `<div class="surface form">${act("feedback", "Tester l’application à chaud", "zap", "primary")}<div class="sampleRow"><code>LOG_LEVEL</code><span id="response" aria-live="polite">${tag(0)}</span></div></div><div class="segment">${["Chargement", "Vide", "Erreur"].map((l, i) => act("example:" + i, l, "", i === 0 ? "chosen" : "")).join("")}</div><div class="surface model" id="async" role="status"></div>` +
        docRow(
          "Mouvement",
          "Accent sur la ligne pendant 3 s. Confirmation visible 4,5 s.",
          "Avec la réduction des animations, conserver uniquement le texte et les icônes fixes.",
        ),
    ) +
    sectionBook(
      "acces",
      "Lecture et clavier",
      "Les rapports ci-dessous sont calculés à partir des variables CSS. Le seuil AA du texte courant est de 4,5 ∶ 1.",
      docRow("Combinaison", "Sombre", "Clair") +
        [
          ["ink", "bg"],
          ["muted", "panel"],
          ["accent", "selected"],
          ["cta-ink", "cta"],
          ["focus", "bg"],
        ]
          .map(([a, b]) =>
            docRow(
              "<code>--" + a + " / --" + b + "</code>",
              contrast(dark[a], dark[b]),
              contrast(light[a], light[b]),
            ),
          )
          .join("") +
        docRow(
          "Recherche",
          "<kbd>/</kbd> place le curseur dans la recherche.",
          "<kbd>Entrée</kbd> place le focus sur la première ligne.",
        ) +
        docRow(
          "Sélection",
          "<kbd>↑</kbd> et <kbd>↓</kbd> déplacent le focus.",
          "<kbd>Espace</kbd> coche la ligne. Maj + clic sélectionne une plage.",
        ) +
        docRow(
          "Navigation",
          "<kbd>Ctrl</kbd> ou <kbd>⌘</kbd> + <kbd>K</kbd> ouvre les projets.",
          "<kbd>Échap</kbd> ferme le menu ou réinitialise la sélection.",
        ),
    )
  );
}
function manual() {
  const brand = route === "charte",
    isDark = document.documentElement.dataset.theme === "dark";
  external.innerHTML = `<div class="book">
 <div class="docNav"><a href="#projet" aria-label="Retour à Braise">${logo}</a><div class="lineup"><a href="#charte" ${brand ? 'aria-current="page"' : ""}>Charte graphique</a><a href="#systeme" ${brand ? "" : 'aria-current="page"'}>Design system</a></div><div class="lineup"><button type="button" class="iconbtn" data-act="theme" aria-label="Changer le thème">${icon(isDark ? "sun" : "moon")}</button><a class="btn" href="#projet">Maquette</a></div></div>
 <section class="cover" id="guide-marque"><div class="photo"></div><div><div class="eyebrow">Braise / ${brand ? "Identité visuelle" : "Interface web"}</div><h1>${brand ? "Charte graphique" : "Design system"}</h1><p>${brand ? "Une braise sous la cendre. Le secret reste à l’abri, le changement se voit." : "Les composants du coffre, leurs états et leurs règles d’usage, en sombre et en clair."}</p><div class="lineup"><a class="btn primary" href="css/braise-tokens.css" download>${icon("arrow-down")}Variables CSS</a>${act("print", "Imprimer")}</div></div></section>
 <div class="under">${bookParts[route].map(([k, l]) => '<button data-scroll="' + k + '">' + l + "</button>").join("")}</div>
 ${brand ? brandBook() : componentBook()}
 <section class="docEnd"><a class="btn" href="#connexion">Connexion</a><a class="btn" href="#premier">Premier lancement</a><a class="btn primary" href="${brand ? "#systeme" : "#charte"}">${brand ? "Découvrir le design system" : "Voir la charte graphique"}</a><a class="btn" href="#projet">Ouvrir la maquette</a></section></div>`;
  if (!brand) {
    asyncExample(0);
    $$(".demoGrid input").forEach(
      (x) =>
        (x.onchange = () => {
          const n = $$(".demoGrid input:checked").length;
          $("#dtcount").textContent =
            n + (n > 1 ? " sélectionnées" : " sélectionnée");
        }),
    );
  }
}
function asyncExample(i) {
  $("#async").innerHTML = [
    `<div class="skeleton"><i></i><i></i><i></i></div>Chargement des variables…`,
    icon("search") +
      "<strong>Aucune variable trouvée</strong>" +
      act("example:0", "Effacer les filtres"),
    icon("circle-alert") +
      "<strong>Connexion interrompue</strong>Les valeurs actives sont conservées." +
      act("retry", "Réessayer"),
  ][i];
  $$("#external .segment button").forEach((b, j) =>
    b.classList.toggle("chosen", i === j),
  );
}
document.addEventListener("click", async (ev) => {
  const b = ev.target.closest("#external button");
  if (!b) return;
  if (b.dataset.scroll) {
    $("#guide-" + b.dataset.scroll).scrollIntoView();
    return;
  }
  if (b.dataset.hex) {
    try {
      await navigator.clipboard.writeText(b.dataset.hex);
      say(b.dataset.hex + " copié");
    } catch {
      say(b.dataset.hex);
    }
    return;
  }
  const [key, id] = (b.dataset.act || "").split(":");
  if (key === "print") window.print();
  if (key === "logo") exportBrand(Object.keys(brandFiles)[id]);
  if (key === "css") download("braise-tokens.css", tokenCss, "text/css");
  if (key === "try")
    $("#fieldMessage").textContent =
      /^[A-Za-z_]\w*$/.test($("#demoName").value) && $("#demoText").value
        ? "Exemple valide."
        : "Nom invalide ou valeur manquante. Exemple de nom valide : LOG_LEVEL.";
  if (key === "resetDemo") {
    $("#demoName").value = "LOG_LEVEL";
    $("#demoText").value = "info";
    $("#fieldMessage").textContent = "";
  }
  if (key === "revealDemo") {
    const field = $("#demoText");
    field.type = field.type === "text" ? "password" : "text";
    b.innerHTML =
      icon("eye") + (field.type === "text" ? "Masquer" : "Afficher");
  }
  if (key === "density") {
    const dense = $(".demoGrid").classList.toggle("short");
    b.innerHTML =
      icon("sliders-horizontal") +
      (dense ? "Densité standard" : "Densité compacte");
  }
  if (key === "example") asyncExample(+id);
  if (key === "retry") {
    asyncExample(0);
    setTimeout(() => {
      if ($("#async"))
        $("#async").innerHTML = icon("circle-check") + "Connexion rétablie.";
    }, 950);
  }
  if (key === "feedback") {
    const dest = $("#response");
    b.disabled = true;
    dest.innerHTML = tag(2);
    setTimeout(() => {
      if (!dest.isConnected) return;
      dest.innerHTML = tag(0);
      dest.parentNode.classList.add("flash");
      confirmApplied("LOG_LEVEL", 3);
      setTimeout(() => {
        dest.parentNode.classList.remove("flash");
        b.disabled = false;
      }, 3000);
    }, 1150);
  }
  if (key === "demoCode")
    showDialog(
      "Confirmer ton identité",
      otp() + actions("Afficher"),
      () => {
        if (checkCode()) {
          modal.close();
          say("Valeur fictive · info");
        }
      },
      false,
      "Aperçu · LOG_LEVEL",
    );
  if (key === "demoTime")
    showDialog(
      "Redémarrage groupé",
      '<div class="chips"><code>DATABASE_URL</code><code>REDIS_URL</code></div><fieldset><legend>Heure locale</legend>' +
        ["Maintenant", "À 22:00", "Date et heure précises"]
          .map(
            (l, i) =>
              '<label class="choice"><input name="when" type="radio" value="' +
              i +
              '" ' +
              (i === 1 ? "checked" : "") +
              ">" +
              l +
              "</label>",
          )
          .join("") +
        '</fieldset><div class="split" id="whenDocs" hidden>' +
        field("Date", "dd", localDate(), "date") +
        field("Heure", "tt", "22:00", "time") +
        "</div>" +
        actions("Confirmer"),
      () => {
        modal.close();
        say("Créneau choisi dans l’exemple.");
      },
      false,
      "Aperçu · Production",
    );
  if (key === "demoTime")
    $$('#modal [name="when"]').forEach(
      (x) => (x.onchange = () => ($("#whenDocs").hidden = x.value !== "2")),
    );
  if (key === "demoImport") {
    history.replaceState(null, "", "#projet");
    section();
    importer(
      "LOG_LEVEL=debug\nCACHE_TTL=3600\nFEATURE_REPORTS=true\nLIGNE SANS ÉGAL",
    );
  }
});

router();
