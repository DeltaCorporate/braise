// Pictures of every screen, in both themes, next to the same screen of the mock-up.
// Run with LOOK=1, then look at e2e/.tmp/look.
import { mkdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { expect, test } from "../harness";

test.skip(!process.env.LOOK, "pictures for a human eye");
test.setTimeout(60_000);

const out = fileURLToPath(new URL("../.tmp/look/", import.meta.url));
const design = new URL("../../docs/design/index.html", import.meta.url).href;

test("mock-up", async ({ page }) => {
  mkdirSync(out, { recursive: true });
  for (const theme of ["dark", "light"]) {
    for (const screen of ["projet", "accueil", "applications", "journal", "reglages", "connexion", "premier"]) {
      await page.goto("about:blank");
      await page.goto(`${design}#${screen}`);
      await page.evaluate((t) => (document.documentElement.dataset.theme = t), theme);
      await page.waitForTimeout(150);
      await page.screenshot({ path: `${out}${screen}-${theme}-design.png` });
    }
  }
});

test("product", async ({ page, vault }) => {
  mkdirSync(out, { recursive: true });
  const shot = async (name: string) => {
    for (const theme of ["dark", "light"]) {
      await page.evaluate((t) => (document.documentElement.dataset.theme = t), theme);
      await page.waitForTimeout(80);
      await page.screenshot({ path: `${out}${name}-${theme}.png` });
    }
  };
  await page.goto(vault.url);
  await expect(page.getByRole("heading")).toBeVisible();
  await shot("premier-1");
  await vault.createAccount();
  await expect(page.getByRole("heading", { name: "Ton premier projet" })).toBeVisible();
  await shot("premier");
  await vault.createProject("Atlas");
  const names = "API_TIMEOUT_MS REDIS_URL MAX_UPLOAD_SIZE JWT_SECRET SMTP_HOST CACHE_TTL SENTRY_DSN SESSION_SECRET APP_NAME APP_URL APP_LOCALE API_BASE_URL ALLOWED_ORIGINS ASSETS_URL CDN_URL DEBUG_MODE LOG_FORMAT QUEUE_NAME".split(" ");
  const text = ["LOG_LEVEL=info", "LIMIT=5000", "PORT_MODE=standard", ...names.map((n) => `${n}=fake`)].join("\n");
  await page.getByRole("button", { name: "Importer un fichier .env" }).click();
  await shot("import");
  await page.getByLabel("Ou colle les lignes").fill(text + "\nNOT A LINE");
  await page.getByRole("button", { name: "Prévisualiser" }).click();
  for (const n of ["LOG_LEVEL", "LIMIT", "APP_NAME", "CACHE_TTL"]) await page.locator(".importRow", { hasText: n }).getByRole("checkbox").check();
  await shot("apercu");
  await page.getByRole("button", { name: "Confirmer" }).click();
  const app = await vault.demo(await vault.createApp("atlas-api"));
  await expect.poll(() => app.sees("LIMIT").catch(() => null)).toBeTruthy();
  await vault.createProject("Sillage").catch(async () => {
    await page.getByRole("button", { name: "Accueil" }).click();
    await vault.createProject("Sillage");
  });
  await vault.createApp("sillage-web");
  await page.getByRole("button", { name: "Atlas", exact: true }).click();
  const edit = async (name: string, value: string, button: string) => {
    await page.getByRole("button", { name, exact: true }).click();
    await page.getByLabel("Nouvelle valeur").fill(value);
    if (name === "LIMIT") await shot("modifier");
    await page.getByRole("button", { name: button }).click();
  };
  await edit("LIMIT", "10", "Enregistrer");
  await vault.answers();
  await expect(vault.state("LIMIT")).toContainText("Refusée");
  await edit("APP_NAME", "Atlas", "Enregistrer");
  await vault.answers();
  await expect(vault.state("APP_NAME")).toContainText("Transmise");
  await edit("REDIS_URL", "fake-2", "Choisir l’heure");
  await shot("heure");
  await page.getByRole("button", { name: "Confirmer" }).click();
  await edit("LOG_LEVEL", "debug", "Enregistrer");
  await vault.answers();
  await expect(vault.state("LOG_LEVEL")).toContainText("Appliquée");
  await page.waitForTimeout(300);
  await shot("projet");
  await page.getByRole("button", { name: "Actions pour LIMIT" }).click();
  await shot("menu");
  await page.keyboard.press("Escape");
  for (const [name, key] of [["Accueil", "accueil"], ["Applications", "applications"], ["Journal", "journal"], ["Réglages", "reglages"]] as const) {
    await page.getByRole("button", { name, exact: true }).click();
    await page.waitForTimeout(250);
    await shot(key);
  }
  await page.getByRole("button", { name: "Sécurité" }).click();
  await shot("securite");
  await page.getByRole("button", { name: "Sauvegardes" }).click();
  await shot("sauvegardes");
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(vault.url + "/#projet/1");
  await expect(page.getByRole("heading", { name: "Variables" })).toBeVisible();
  await page.waitForTimeout(300);
  await shot("mobile-projet");
  await page.goto(vault.url + "/#accueil");
  await shot("mobile-accueil");
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.getByRole("button", { name: "Menu du compte" }).click();
  await page.getByRole("button", { name: "Se déconnecter" }).click();
  await expect(page.getByRole("heading", { name: "Ouvrir Braise" })).toBeVisible();
  await shot("connexion");
});
