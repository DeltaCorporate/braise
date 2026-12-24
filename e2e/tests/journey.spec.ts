import { expect, test } from "../harness";

const envFile = `# Fake values, for the test only
LOG_LEVEL=info
LIMIT=5000
PORT_MODE="standard"
export DATABASE_URL=postgres://demo.invalid/atlas
NOT A LINE
`;

test("import, live change, planned restart", async ({ page, vault }) => {
  await vault.createAccount();
  await vault.createProject("Atlas");

  await page.getByRole("button", { name: "Importer un fichier .env" }).click();
  await page.getByLabel("Ou colle les lignes").fill(envFile);
  await page.getByRole("button", { name: "Prévisualiser" }).click();
  await expect(page.getByText("4 changements sur 5 lignes")).toBeVisible();
  await expect(page.getByText("Illisible", { exact: true })).toBeVisible();
  for (const name of ["LOG_LEVEL", "LIMIT"]) await page.locator(".importRow", { hasText: name }).getByRole("checkbox").check();
  await page.getByRole("button", { name: "Confirmer" }).click();
  await expect(vault.state("LOG_LEVEL")).toContainText("Enregistrée");

  const token = await vault.createApp("atlas-api");
  const app = await vault.demo(token);
  await expect.poll(() => app.sees("PORT_MODE").catch(() => null)).toMatchObject({ start: "standard", braise: ["BRAISE_HOT_FILE", "BRAISE_HOT_ACK"] });
  await expect(page.getByText("Connectée · démarrée à l’instant")).toBeVisible();
  const { pid } = await app.sees("LOG_LEVEL");
  await page.getByRole("button", { name: "Atlas", exact: true }).click();
  await expect(vault.state("LOG_LEVEL")).toContainText("Appliquée");

  await test.step("a live change arrives without a restart", async () => {
    await page.getByRole("button", { name: "LOG_LEVEL", exact: true }).click();
    await page.getByLabel("Nouvelle valeur").fill("debug");
    await page.getByRole("button", { name: "Enregistrer" }).click();
    await vault.answers();
    await expect(page.getByRole("status").filter({ hasText: "LOG_LEVEL · Appliquée" })).toContainText("1 application sur 1 · Confirmation reçue");
    await expect(vault.state("LOG_LEVEL")).toContainText("Appliquée");
    expect(await app.sees("LOG_LEVEL")).toMatchObject({ pid, live: "debug", start: "info" });
  });

  await test.step("the other one waits for its time", async () => {
    await page.getByRole("button", { name: "PORT_MODE", exact: true }).click();
    await page.getByLabel("Nouvelle valeur").fill("fast");
    await page.getByRole("button", { name: "Choisir l’heure" }).click();
    await expect(page.getByLabel("Aujourd’hui à 22:00")).toBeChecked();
    await page.getByRole("button", { name: "Confirmer" }).click();
    await expect(vault.state("PORT_MODE")).toContainText("En attente · 22:00");
    await vault.advance(new Date("2026-12-24T21:59:59+01:00").getTime() - vault.now);
    await page.waitForTimeout(300);
    expect(await app.sees("PORT_MODE")).toMatchObject({ pid, live: "standard" });
    await vault.advance(1000);
    await expect.poll(async () => (await app.sees("PORT_MODE").catch(() => null))?.live).toBe("fast");
    const after = await app.sees("LOG_LEVEL");
    expect(after.pid).not.toBe(pid);
    expect(after.start).toBe("debug");
    // Seven hours without a click: the session is over.
    await expect(page.getByRole("heading", { name: "Ouvrir Braise" })).toBeVisible();
    await vault.login();
    await expect(vault.state("PORT_MODE")).toContainText("Appliquée");
  });

  expect(await app.stop()).toBe(143);
  for (const text of [vault.log(), app.log()]) {
    for (const secret of ["debug", "standard", "demo.invalid", token]) expect(text).not.toContain(secret);
  }
});
