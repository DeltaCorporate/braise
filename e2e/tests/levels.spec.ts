import { type Demo, expect, test } from "../harness";

test.setTimeout(60_000);

test("globals for all, the rest for one application", async ({ page, vault }) => {
  const shot = async (name: string) => {
    if (!process.env.LOOK) return;
    for (const theme of ["dark", "light"]) {
      await page.evaluate((t) => (document.documentElement.dataset.theme = t), theme);
      await page.waitForTimeout(80);
      await page.screenshot({ path: `../e2e/.tmp/look/niveaux-${name}-${theme}.png` });
    }
  };
  await vault.createAccount();
  await vault.createProject("Atlas");
  await vault.importLines("SHARED=all\nMODE=slow", ["SHARED"]);
  const started = (app: Demo) => expect.poll(() => app.sees("SHARED").catch(() => null)).toMatchObject({ start: "all" });
  const api = await vault.demo(await vault.createApp("atlas-api"));
  // Creating the next one takes a new code, thirty seconds later: a launcher waits ten for the vault.
  await started(api);
  await page.getByRole("button", { name: "Atlas", exact: true }).click();
  const web = await vault.demo(await vault.createApp("atlas-web"));
  await started(web);
  await page.getByRole("button", { name: "Atlas", exact: true }).click();
  await expect(vault.state("SHARED")).toContainText("Appliquée");
  const pid = { api: (await api.sees("X")).pid, web: (await web.sees("X")).pid };
  const now = async () => {
    await page.getByLabel("Maintenant").check();
    await page.getByRole("button", { name: /^(Confirmer|Enregistrer)$/ }).click();
    await expect(page.getByRole("dialog")).toBeHidden();
  };

  await test.step("an import goes to one application", async () => {
    await page.getByRole("button", { name: "Importer un fichier .env" }).click();
    await page.getByLabel("Ou colle les lignes").fill("API_KEY=fake-key\nMODE=fast");
    await page.getByLabel("Ranger les variables pour").selectOption({ label: "atlas-api seulement" });
    await shot("import");
    await page.getByRole("button", { name: "Prévisualiser" }).click();
    await expect(page.locator(".importRow", { hasText: "MODE" })).toContainText("remplace la globale");
    await page.getByRole("button", { name: "Choisir l’heure" }).click();
    await expect(page.getByRole("dialog")).toContainText("Seule atlas-api redémarre.");
    await shot("heure");
    await now();
    await expect.poll(async () => (await api.sees("MODE").catch(() => null))?.start).toBe("fast");
    await vault.advance(11_000);
    await expect(vault.state("API_KEY · atlas-api")).toContainText("Appliquée");
    expect(await web.sees("API_KEY")).toMatchObject({ pid: pid.web, start: null, live: null });
    expect((await web.sees("MODE")).start).toBe("slow");
    await expect(page.locator("tbody tr", { hasText: "sauf atlas-api" })).toContainText("MODE");
    await page.mouse.move(0, 0);
    await shot("table");
  });

  await test.step("each application has its own restart", async () => {
    pid.api = (await api.sees("X")).pid;
    await page.getByRole("button", { name: "API_KEY · atlas-api", exact: true }).click();
    await page.getByLabel("Nouvelle valeur").fill("fake-key-2");
    await shot("modifier");
    await page.getByRole("button", { name: "Choisir l’heure" }).click();
    await page.getByRole("button", { name: "Confirmer" }).click();
    await expect(page.locator("#restart")).toHaveText("atlas-api · 22:00");
    await vault.edit("MODE", "slower", "Choisir l’heure");
    await page.getByLabel("Date et heure précises").check();
    await page.getByLabel("Heure", { exact: true }).fill("23:00");
    await page.getByRole("button", { name: "Confirmer" }).click();
    await page.locator("#restart").click();
    await expect(page.locator("#pop")).toContainText("Toutes les applications · 23:00");
    await shot("redemarrages");
    await page.getByRole("button", { name: "Toutes les applications · 23:00" }).click();
    await page.getByRole("button", { name: "Annuler le groupe" }).click();
    await page.getByRole("button", { name: "Abandonner les changements" }).click();
    await page.getByRole("button", { name: /^Redémarrage groupé/ }).click();
    await now();
    await expect.poll(async () => (await api.sees("API_KEY").catch(() => null))?.start).toBe("fake-key-2");
    await vault.advance(11_000);
    expect((await web.sees("X")).pid).toBe(pid.web);
  });

  await test.step("a variable changes level, with a warning", async () => {
    pid.api = (await api.sees("X")).pid;
    await page.getByRole("button", { name: "Actions pour API_KEY · atlas-api" }).click();
    await page.getByRole("button", { name: "Rendre globale" }).click();
    await expect(page.getByRole("dialog")).toContainText("Toutes les applications de Production recevront cette valeur, donc aussi atlas-web");
    await shot("globale");
    await page.getByRole("button", { name: "Choisir l’heure" }).click();
    await now();
    await expect.poll(async () => (await web.sees("API_KEY").catch(() => null))?.start).toBe("fake-key-2");
    await vault.advance(11_000);
    await page.getByRole("button", { name: "Actions pour API_KEY" }).click();
    await page.getByRole("button", { name: "Réserver à une application" }).click();
    await page.getByLabel("Application", { exact: true }).selectOption("atlas-api");
    await shot("reserver");
    await page.getByRole("button", { name: "Choisir l’heure" }).click();
    await now();
    await expect.poll(async () => (await web.sees("API_KEY").catch(() => null))?.start).toBe(null);
    await vault.advance(11_000);
    expect(await api.sees("API_KEY")).toMatchObject({ pid: pid.api, start: "fake-key-2" });
    await expect(vault.state("API_KEY · atlas-api")).toContainText("Appliquée");
  });

  await test.step("one level at a time", async () => {
    await page.getByRole("button", { name: /^Filtrer par application/ }).click();
    await page.locator("#pop").getByRole("button", { name: "atlas-api" }).click();
    await expect(page.locator("tbody tr")).toHaveCount(2);
    await page.getByRole("button", { name: "Nouvelle variable" }).click();
    await expect(page.getByLabel("Pour", { exact: true })).toHaveValue(/[1-9]/);
    await shot("nouvelle");
    await page.keyboard.press("Escape");
    await page.setViewportSize({ width: 390, height: 844 });
    await page.getByRole("button", { name: /^Filtrer par application/ }).click();
    await page.getByRole("button", { name: "Toutes les variables" }).click();
    await shot("mobile");
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.getByRole("button", { name: "Connexions des applications" }).click();
    await page.locator("article", { hasText: "atlas-api" }).getByRole("button", { name: "Retirer" }).click();
    await expect(page.getByRole("dialog")).toContainText("Ses 2 variables propres seront effacées");
    await page.keyboard.press("Escape");
  });
  for (const text of [vault.log(), web.log()]) expect(text).not.toContain("fake-key");
  expect(web.log()).not.toContain("API_KEY");
});
