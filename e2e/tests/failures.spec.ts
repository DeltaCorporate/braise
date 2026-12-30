import { type Demo, expect, test, type Vault } from "../harness";

const alive = (app: Demo) => app.sees("PORT_MODE").catch(() => null);

/** An application running with LOG_LEVEL (live) and PORT_MODE (restart). */
async function ready(vault: Vault): Promise<{ app: Demo; token: string; env: Record<string, string> }> {
  const { page } = vault;
  await vault.createAccount();
  await vault.createProject("Atlas");
  await vault.importLines("LOG_LEVEL=info\nPORT_MODE=standard", ["LOG_LEVEL"]);
  const token = await vault.createApp("atlas-api");
  const env = { DEMO_PORT: String(await vault.port2()) };
  const app = await vault.demo(token, env);
  await expect.poll(() => alive(app)).toBeTruthy();
  await page.getByRole("button", { name: "Atlas", exact: true }).click();
  await expect(vault.state("PORT_MODE")).toContainText("Appliquée");
  return { app, token, env };
}

test("the server goes away and comes back", async ({ page, vault }) => {
  const { app, token, env } = await ready(vault);
  const { pid } = await app.sees("LOG_LEVEL");
  await vault.edit("PORT_MODE", "fast", "Choisir l’heure");
  await page.getByLabel("Date et heure précises").check();
  await page.getByLabel("Heure", { exact: true }).fill("14:50");
  await page.getByRole("button", { name: "Confirmer" }).click();
  await expect(vault.state("PORT_MODE")).toContainText("14:50");
  await expect.poll(() => app.log()).toContain("restart planned"); // the launcher has it too

  await vault.stopServer();
  await expect(page.getByText("Connexion au serveur perdue")).toBeVisible();
  expect((await app.sees("LOG_LEVEL")).pid).toBe(pid);

  await test.step("the planned restart happens without the server", async () => {
    await vault.advance(new Date("2026-12-24T14:50:00+01:00").getTime() - vault.now);
    await expect.poll(async () => (await alive(app))?.start).toBe("fast");
    for (let i = 0; i < 12; i++) await vault.advance(1000);
  });

  await test.step("a restarted container starts from its sealed copy", async () => {
    await app.stop();
    const again = await vault.demo(token, env);
    await new Promise((r) => setTimeout(r, 300));
    await vault.advance(11_000); // the launcher waits ten seconds for the server
    await expect.poll(async () => (await alive(again))?.start).toBe("fast");
    expect(again.log()).toContain("starting from the local copy");

    await vault.startServer();
    for (let i = 0; i < 4; i++) await vault.advance(30_000); // reconnection delays, one minute at most
    await expect(page.getByText("Connexion au serveur perdue")).toBeHidden({ timeout: 15_000 });
    await expect(vault.state("PORT_MODE")).toContainText("Appliquée");
    await vault.edit("LOG_LEVEL", "debug", "Enregistrer");
    await vault.confirm();
    await expect.poll(async () => (await again.sees("LOG_LEVEL")).live).toBe("debug");
  });
});

test("a value that breaks the application is undone", async ({ page, vault }) => {
  const { app } = await ready(vault);
  await vault.edit("PORT_MODE", "broken", "Choisir l’heure");
  await page.getByLabel("Maintenant").check();
  await page.getByRole("button", { name: "Confirmer" }).click();
  await expect(vault.state("PORT_MODE")).toContainText("Refusée");
  await expect(page.locator("#toast")).toContainText("PORT_MODE refusée. L’application s’est arrêtée avec le code 3.");
  await expect.poll(async () => (await alive(app))?.start).toBe("standard");
  await page.getByRole("button", { name: "Accueil" }).click();
  await expect(page.getByText("PORT_MODE refusée", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Examiner" }).click();
  await expect(page.getByRole("dialog")).toContainText("L’ancienne valeur a été rétablie.");
});

test("a revoked token cuts the application off, not down", async ({ page, vault }) => {
  const { app, token, env } = await ready(vault);
  await page.getByRole("button", { name: "Connexions des applications" }).click();
  await page.getByRole("button", { name: "Révoquer" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Révoquer" }).click();
  await expect(page.locator(".signal")).toHaveText("Jeton révoqué");
  await expect.poll(() => app.log()).toContain("the token was revoked");
  expect(await alive(app)).toBeTruthy();
  await app.stop();
  const again = await vault.demo(token, env);
  await expect.poll(() => again.log()).toContain("create a new one in the interface");
  expect(await again.stop()).toBe(78);
});
