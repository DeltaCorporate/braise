import { expect, password, test } from "../harness";

test.beforeEach(async ({ vault }) => {
  await vault.createAccount();
  await vault.createProject("Atlas");
  await vault.importLines('LOG_LEVEL=info\nPORT_MODE=standard\nGREETING="two words"\nSMTP_HOST=smtp.demo.invalid', ["LOG_LEVEL"]);
});

test("reading a value takes a fresh code, and does not last", async ({ page, vault }) => {
  test.setTimeout(60_000);
  await page.getByRole("button", { name: "Afficher LOG_LEVEL" }).click();
  await page.getByLabel("Code à six chiffres").fill("000000");
  await page.getByRole("button", { name: "Afficher", exact: true }).click();
  await expect(page.getByRole("alert")).toHaveText("Code incorrect. Saisis les six chiffres.");
  const code = await vault.code();
  await page.getByLabel("Code à six chiffres").fill(code);
  await page.getByRole("button", { name: "Afficher", exact: true }).click();
  await expect(page.getByLabel("Valeur active")).toHaveValue("info");
  await expect(page.getByRole("dialog")).toBeHidden({ timeout: 25_000 });

  await page.getByRole("button", { name: "Afficher PORT_MODE" }).click();
  await page.getByLabel("Code à six chiffres").fill(code);
  await page.getByRole("button", { name: "Afficher", exact: true }).click();
  await expect(page.getByRole("alert")).toContainText("a déjà servi");
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "Journal" }).click();
  await expect(page.locator(".event", { hasText: "Lecture" })).toContainText("LOG_LEVEL");
});

test("a change needs a code when the last one is old", async ({ page, vault }) => {
  await vault.advance(16 * 60_000);
  await vault.edit("LOG_LEVEL", "debug", "Enregistrer");
  const dialog = page.getByRole("dialog", { name: "Confirme que c’est toi" });
  await expect(dialog.getByLabel("Code à six chiffres")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(page.getByRole("alert")).toHaveText("Rien n’a changé : le code n’a pas été saisi.");
  await expect(page.getByLabel("Nouvelle valeur")).toHaveValue("debug");
  await page.getByRole("button", { name: "Enregistrer" }).click();
  await dialog.getByLabel("Code à six chiffres").fill("000000");
  await dialog.getByRole("button", { name: "Continuer" }).click();
  await expect(dialog.getByRole("alert")).toHaveText("Code incorrect. Saisis les six chiffres.");
  if (process.env.LOOK) await page.screenshot({ path: "../e2e/.tmp/look/confirmer.png" });
  await vault.confirm();
  await expect(page.getByRole("dialog")).toBeHidden();
  expect(await vault.export()).toContain("LOG_LEVEL=debug");
});

test("an older version comes back", async ({ page, vault }) => {
  await vault.edit("LOG_LEVEL", "debug", "Enregistrer");
  await expect(page.locator("#toast")).toContainText("Aucune application");
  await page.getByRole("button", { name: "LOG_LEVEL", exact: true }).click();
  await page.getByRole("button", { name: "Comparer" }).click();
  await page.getByLabel("Code à six chiffres").fill(await vault.code());
  await page.getByRole("button", { name: "Comparer" }).click();
  await expect(page.getByLabel("Valeur active")).toHaveValue("debug");
  await expect(page.getByLabel(/^Version du/)).toHaveValue("info");
  await page.getByRole("button", { name: "Reprendre cette valeur" }).click();
  await expect(page.getByLabel("Nouvelle valeur")).toHaveValue("info");
  await page.getByRole("button", { name: "Enregistrer" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
  expect(await vault.export()).toContain("LOG_LEVEL=info");
});

test("export, removal and values of several lines", async ({ page, vault }) => {
  await vault.edit("SMTP_HOST", "first line\nsecond line", "Enregistrer");
  await expect(page.getByRole("dialog")).toBeHidden();
  await page.getByRole("button", { name: "Actions pour PORT_MODE" }).click();
  await page.getByRole("button", { name: "Supprimer", exact: true }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Supprimer" }).click();
  await expect(vault.state("PORT_MODE")).toBeHidden();
  const text = await vault.export();
  expect(text).toContain("first line");
  expect(text).toMatch(/GREETING=["']two words["']/);
  expect(text).not.toContain("PORT_MODE");
});

test("a planned restart moves and is cancelled", async ({ page, vault }) => {
  await vault.createApp("atlas-api");
  await page.getByRole("button", { name: "Atlas", exact: true }).click();
  await vault.edit("PORT_MODE", "fast", "Choisir l’heure");
  await page.getByRole("button", { name: "Confirmer" }).click();
  await vault.edit("GREETING", "hello", "Choisir l’heure");
  await expect(page.locator(".chips code")).toHaveText(["PORT_MODE", "GREETING"]);
  await page.getByLabel("Date et heure précises").check();
  await page.getByLabel("Heure", { exact: true }).fill("14:00");
  await page.getByRole("button", { name: "Confirmer" }).click();
  await expect(page.getByRole("alert")).toHaveText("Choisis une date et une heure futures.");
  await page.getByLabel("Date", { exact: true }).fill("2026-12-25");
  await page.getByLabel("Heure", { exact: true }).fill("06:30");
  await page.getByRole("button", { name: "Confirmer" }).click();
  await expect(vault.state("PORT_MODE")).toContainText("25/12 · 06:30");
  await page.getByRole("button", { name: /^Redémarrage groupé/ }).click();
  await page.getByRole("button", { name: "Annuler le groupe" }).click();
  await page.getByRole("button", { name: "Abandonner les changements" }).click();
  await expect(page.locator("#restart")).toBeHidden();
  await expect(vault.state("PORT_MODE")).toContainText("En cours"); // the application never came
});

test("the keyboard is enough", async ({ page }) => {
  await page.keyboard.press("/");
  await page.keyboard.type("o");
  await expect(page.locator("tbody tr")).toHaveCount(3);
  await page.keyboard.press("Enter");
  await expect(page.locator("tbody .key").first()).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(page.locator("tbody .key").nth(1)).toBeFocused();
  await page.keyboard.press("Space");
  await expect(page.getByText("1 sélectionnée")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.locator("#batch")).toBeHidden();
  await page.keyboard.press("Escape");
  await expect(page.locator("tbody tr")).toHaveCount(4);
  await page.keyboard.press("ControlOrMeta+k");
  await expect(page.getByLabel("Rechercher un projet").last()).toBeFocused();
  await page.keyboard.type("zzz");
  await expect(page.getByText("Aucun projet trouvé")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("button", { name: "Changer de projet" })).toBeFocused();
  await page.keyboard.press("Shift+Tab");
});

test("the account: name, password, recovery codes, sessions, backups", async ({ page, vault }) => {
  await page.getByRole("button", { name: "Réglages" }).click();
  await page.getByLabel("Nom affiché").fill("Camille");
  await page.getByRole("button", { name: "Enregistrer" }).click();
  await expect(page.locator(".profile")).toContainText("Camille");

  await page.getByRole("button", { name: "Changer", exact: true }).click();
  await page.getByLabel("Mot de passe actuel").fill(password);
  await page.getByLabel("Nouveau mot de passe").fill("another fake password");
  await page.getByLabel("Encore une fois").fill("another fake password");
  await page.getByLabel("Code à six chiffres").fill(await vault.code());
  await page.getByRole("dialog").getByRole("button", { name: "Changer", exact: true }).click();
  await expect(page.locator("#toast")).toHaveText("Mot de passe changé");

  await page.getByRole("button", { name: "Sécurité" }).click();
  await page.getByRole("button", { name: "Renouveler" }).click();
  await page.getByLabel("Code à six chiffres").fill(await vault.code());
  await page.getByRole("dialog").getByRole("button", { name: "Renouveler" }).click();
  const recovery = await page.locator(".codes li").first().innerText();
  await page.getByRole("button", { name: "Je les ai notés" }).click();

  await page.getByRole("button", { name: "Sauvegardes" }).click();
  await page.getByRole("button", { name: "Sauvegarder maintenant" }).click();
  await expect(page.getByText("1 copie")).toBeVisible();

  await page.getByRole("button", { name: "Menu du compte" }).click();
  await page.getByRole("button", { name: "Se déconnecter" }).click();
  await page.getByLabel("Mot de passe").fill(password);
  await page.getByRole("button", { name: "Continuer" }).click();
  await expect(page.getByRole("alert")).toHaveText("Mot de passe incorrect.");
  await page.getByLabel("Mot de passe").fill("another fake password");
  await page.getByRole("button", { name: "Continuer" }).click();
  await page.getByRole("button", { name: "Utiliser un code de secours" }).click();
  await page.getByLabel("Code de secours").fill(recovery);
  await page.getByRole("button", { name: "Se connecter" }).click();
  await expect(page.locator("#toast")).toContainText("Code de secours utilisé");
  await expect(page.locator(".profile")).toContainText("Camille");
});

test("a project is renamed, then deleted", async ({ page, vault }) => {
  const menu = async (name: string) => {
    await page.getByRole("button", { name: "Affichage et projet" }).click();
    await page.getByRole("button", { name }).click();
  };
  await menu("Renommer le projet");
  await page.getByLabel("Nom du projet").fill("Boussole");
  await page.getByRole("button", { name: "Renommer", exact: true }).click();
  await expect(page.locator("#current")).toHaveText("Boussole");
  await menu("Supprimer le projet");
  await page.getByLabel("Code à six chiffres").fill(await vault.code());
  await page.getByRole("dialog").getByRole("button", { name: "Supprimer le projet" }).click();
  await expect(page.getByRole("heading", { name: "Ton premier projet" })).toBeVisible();
});

test("the theme is kept", async ({ page, vault }) => {
  const html = page.locator("html");
  const before = await html.getAttribute("data-theme");
  await page.getByRole("button", { name: /^Passer au thème/ }).click();
  const after = before === "dark" ? "light" : "dark";
  await expect(html).toHaveAttribute("data-theme", after);
  await page.goto(vault.url);
  await expect(html).toHaveAttribute("data-theme", after);
});

