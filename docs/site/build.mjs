// Builds the public site from docs/guide, in both languages, into docs/site/dist.
// A link to a missing page, heading, file or picture stops the build.
import { cpSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { basename, dirname, join, relative, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { Marked } from "marked";

const here = dirname(fileURLToPath(import.meta.url));
const root = resolve(here, "../..");
const guide = join(root, "docs/guide");
const out = join(here, "dist");
const site = "https://deltacorporate.github.io/braise/";
const repo = "https://github.com/DeltaCorporate/braise";

const pages = ["install", "connect", "variables", "live", "operate", "settings", "security"];
const languages = {
  en: {
    dir: "",
    other: "fr",
    otherName: "Français",
    nav: ["Install the vault", "Connect an application", "Variables and restarts", "Live changes", "Day to day", "Every setting", "Security"],
    home: "Change a variable. The application follows.",
    about: "A vault you host for the environment variables of your applications. Change a value in a web page: the running application receives it.",
    words: { skip: "Go to the content", guide: "Guide", menu: "Pages of the guide", here: "On this page", next: "Next", previous: "Previous", edit: "Improve this page", changelog: "What changes in each version", licence: "MIT licence", copy: "Copy", copied: "Copied" },
  },
  fr: {
    dir: "fr/",
    other: "en",
    otherName: "English",
    nav: ["Installer le coffre", "Brancher une application", "Variables et redémarrages", "À chaud", "Au quotidien", "Tous les réglages", "Sécurité"],
    home: "Change une variable. L’application suit.",
    about: "Un coffre que tu héberges pour les variables d’environnement de tes applications. Change une valeur dans une page web : l’application qui tourne la reçoit.",
    words: { skip: "Aller au contenu", guide: "Guide", menu: "Pages du guide", here: "Sur cette page", next: "Ensuite", previous: "Avant", edit: "Améliorer cette page", changelog: "Ce qui change à chaque version", licence: "Licence MIT", copy: "Copier", copied: "Copié" },
  },
};

const problems = [];
const escape = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

/** The same rule as GitHub, so that a link works at both places. */
const slug = (text) =>
  text
    .replace(/<[^>]+>|`/g, "")
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s_-]/gu, "")
    .trim()
    .replace(/\s/g, "-");

const size = (file) => {
  const b = readFileSync(file);
  return `width="${b.readUInt32BE(16)}" height="${b.readUInt32BE(20)}"`;
};

/** A picture in both themes: NAME-light.png and NAME-dark.png. */
function picture(name, alt, up) {
  const file = join(root, "docs/images", `${name}-light.png`);
  if (!existsSync(file) || !existsSync(file.replace("-light", "-dark"))) problems.push(`picture ${name}`);
  return `<picture><source media="(prefers-color-scheme: dark)" srcset="${up}images/${name}-dark.png"><img src="${up}images/${name}-light.png" alt="${escape(alt)}" ${size(file)} loading="lazy"></picture>`;
}

function render(lang, page) {
  const file = join(guide, lang, `${page}.md`);
  const up = lang === "en" ? "" : "../";
  const headings = [];
  const links = [];
  const { words } = languages[lang];
  const marked = new Marked({
    renderer: {
      heading({ tokens, depth, text }) {
        const id = slug(text);
        const html = this.parser.parseInline(tokens);
        headings.push({ depth, id, html });
        return depth === 1 ? `<h1 id="${id}">${html}</h1>\n` : `<h${depth} id="${id}"><a href="#${id}">${html}</a></h${depth}>\n`;
      },
      code({ text, lang: syntax }) {
        let html = escape(text);
        if (/^(sh|yaml|dockerfile|python)$/.test(syntax ?? "")) html = html.replace(/(^|\s)(# .*)$/gm, "$1<i>$2</i>");
        return `<div class="code"><pre tabindex="0"><code>${html}</code></pre><button type="button" data-done="${words.copied}" hidden>${words.copy}</button></div>\n`;
      },
      image({ href, text }) {
        return picture(basename(href).replace("-light.png", ""), text, up);
      },
      link({ href, tokens }) {
        return `<a href="${escape(target(href))}">${this.parser.parseInline(tokens)}</a>`;
      },
    },
  });
  function target(href) {
    if (/^https?:/.test(href)) return href;
    const [path, anchor] = href.split("#");
    if (!path) {
      links.push({ from: `${lang}/${page}`, to: `${lang}/${page}`, anchor });
      return href;
    }
    const full = resolve(dirname(file), path);
    if (dirname(dirname(full)) === guide) {
      const [toLang, name] = [basename(dirname(full)), basename(full, ".md")];
      links.push({ from: `${lang}/${page}`, to: `${toLang}/${name}`, anchor });
      return `${name}.html${anchor ? `#${anchor}` : ""}`;
    }
    if (!existsSync(full)) problems.push(`${lang}/${page}: ${href}`);
    return `${repo}/blob/main/${relative(root, full)}`;
  }
  const html = marked
    .parse(readFileSync(file, "utf8"))
    .replace(/<table>/g, '<div class="table" tabindex="0"><table>')
    .replace(/<\/table>/g, "</table></div>");
  return { html, headings, links };
}

function layout(lang, page, { title, main, body }) {
  const l = languages[lang];
  const up = lang === "en" ? "" : "../";
  const name = page === "index" ? "" : `${page}.html`;
  const address = (x) => `${site}${languages[x].dir}${name}`;
  const across = `${up}${languages[l.other].dir}${name}` || "./";
  return `<!doctype html>
<html lang="${lang}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'self'; script-src 'self'; font-src 'self'; img-src 'self'; base-uri 'none'; form-action 'none'">
<title>${escape(title)}</title>
<meta name="description" content="${escape(l.about)}">
<meta name="color-scheme" content="light dark">
<link rel="canonical" href="${address(lang)}">
<link rel="alternate" hreflang="en" href="${address("en")}">
<link rel="alternate" hreflang="fr" href="${address("fr")}">
<meta property="og:title" content="${escape(title)}">
<meta property="og:description" content="${escape(l.about)}">
<meta property="og:image" content="${site}images/projet-light.png">
<meta property="og:type" content="website">
<link rel="icon" href="${up}icon.svg" type="image/svg+xml">
<link rel="preload" href="${up}Inter.woff2" as="font" type="font/woff2" crossorigin>
<link rel="stylesheet" href="${up}style.css">
<script src="${up}site.js" defer></script>
</head>
<body class="${body}">
<a class="skip" href="#main">${l.words.skip}</a>
<header>
<a class="logo" href="./"><picture><source media="(prefers-color-scheme: dark)" srcset="${up}logo-dark.svg"><img src="${up}logo-light.svg" alt="Braise" width="113" height="34"></picture></a>
<nav>
<a class="toguide" href="install.html"${page === "index" ? "" : ' aria-current="true"'}>${l.words.guide}</a>
<a href="${repo}">GitHub</a>
<a href="${across}" lang="${l.other}" hreflang="${l.other}">${l.otherName}</a>
</nav>
</header>
${main}
<footer>
<a href="${repo}/blob/main/CHANGELOG.md">${l.words.changelog}</a>
<a href="${repo}/blob/main/LICENSE">${l.words.licence}</a>
</footer>
</body>
</html>
`;
}

rmSync(out, { recursive: true, force: true });
mkdirSync(join(out, "fr"), { recursive: true });
const done = new Map();
for (const [lang, l] of Object.entries(languages)) {
  const extra = readdirSync(join(guide, lang)).map((f) => basename(f, ".md")).filter((f) => !pages.includes(f));
  if (extra.length) problems.push(`${lang}: not in the menu: ${extra}`);
  const up = lang === "en" ? "" : "../";
  const home = readFileSync(join(here, `home.${lang}.html`), "utf8").replace(/\{\{picture (\S+) "([^"]+)"\}\}/g, (_, name, alt) => picture(name, alt, up));
  writeFileSync(join(out, l.dir, "index.html"), layout(lang, "index", { title: `Braise | ${l.home}`, main: home, body: "home" }));
  pages.forEach((page, i) => {
    const { html, headings, links } = render(lang, page);
    done.set(`${lang}/${page}`, { headings, links });
    const item = (p, n) => `<li><a href="${p}.html"${p === page ? ' aria-current="page"' : ""}>${l.nav[n]}</a></li>`;
    const sections = headings.filter((h) => h.depth === 2);
    const near = (n, word, cls) => (pages[n] ? `<a class="${cls}" href="${pages[n]}.html"><small>${word}</small>${l.nav[n]}</a>` : "");
    const main = `<div class="book">
<nav class="menu" aria-label="${l.words.menu}"><details open><summary>${l.nav[i]}</summary><ul>${pages.map(item).join("")}</ul></details></nav>
<main id="main"><article>
${html}</article>
<div class="near">${near(i - 1, l.words.previous, "before")}${near(i + 1, l.words.next, "after")}</div>
<p class="edit"><a href="${repo}/edit/main/docs/guide/${lang}/${page}.md">${l.words.edit}</a></p>
</main>
<nav class="toc" aria-label="${l.words.here}"><p>${l.words.here}</p><ul>${sections.map((h) => `<li><a href="#${h.id}">${h.html}</a></li>`).join("")}</ul></nav>
</div>`;
    writeFileSync(join(out, l.dir, `${page}.html`), layout(lang, page, { title: `${l.nav[i]} | Braise`, main, body: "guide" }));
  });
}
for (const [, { links }] of done)
  for (const { from, to, anchor } of links) {
    const page = done.get(to);
    if (!page) problems.push(`${from}: no page ${to}`);
    else if (anchor && !page.headings.some((h) => h.id === anchor)) problems.push(`${from}: no heading ${to}#${anchor}`);
  }
if (problems.length) {
  console.error(`Broken:\n${problems.join("\n")}`);
  process.exit(1);
}

for (const f of ["style.css", "site.js"]) cpSync(join(here, f), join(out, f));
for (const f of ["Inter.woff2", "JetBrainsMono.woff2"]) cpSync(join(root, "web/src/assets", f), join(out, f));
cpSync(join(root, "web/public/icon.svg"), join(out, "icon.svg"));
cpSync(join(root, "web/public/licenses.txt"), join(out, "licenses.txt"));
cpSync(join(root, "docs/design/logos/Braise-clair.svg"), join(out, "logo-light.svg"));
cpSync(join(root, "docs/design/logos/Braise-sombre.svg"), join(out, "logo-dark.svg"));
cpSync(join(root, "docs/images"), join(out, "images"), { recursive: true });
console.log(`${pages.length * 2 + 2} pages in ${relative(root, out)}`);
