// The image, the compose file and the examples as they are delivered, on the real clock.
// Run with IMAGE=1 (make e2e-image): it needs Docker.
import { test as base, expect } from "@playwright/test";
import { execFileSync } from "node:child_process";
import { chmodSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { createAccount, createApp, createProject, freePort, importLines, totp } from "../harness";

base.skip(!process.env.IMAGE, "needs Docker");
base.setTimeout(150_000);

const root = fileURLToPath(new URL("../..", import.meta.url));

base("installed with the image, with a Node and a Python application", async ({ page }) => {
  // Docker Desktop shares the home directory, not always the temporary one.
  const dir = mkdtempSync(join(process.env.CI ? "/tmp" : homedir(), ".braise-image-test-"));
  const name = `braise-test-${process.pid}`;
  const port = await freePort();
  const env = {
    ...process.env,
    BRAISE_HOSTS: "localhost,braise",
    BRAISE_BIND: "127.0.0.1",
    BRAISE_PORT: String(port),
    BRAISE_KEY_FILE: join(dir, "master.key"),
    VAULT_NETWORK: `${name}_default`,
    SECRETS: dir,
    NODE_PORT: String(await freePort()),
    PYTHON_PORT: String(await freePort()),
  };
  const docker = (...args: string[]) => execFileSync("docker", args, { env, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"], cwd: root });
  const vault = (...args: string[]) => docker("compose", "-p", name, "-f", "compose.yaml", ...args);
  const apps = (...args: string[]) => docker("compose", "-p", `${name}-apps`, "-f", "examples/compose.yaml", ...args);
  const secret = (file: string, text: string | Buffer) => {
    writeFileSync(join(dir, file), text);
    chmodSync(join(dir, file), 0o444); // read by another user in the container; the directory is closed
  };
  const get = async (p: string) => (await fetch(`http://127.0.0.1:${p}/`).catch(() => null))?.json().catch(() => null);

  try {
    secret("master.key", docker("run", "--rm", "ghcr.io/deltacorporate/braise:1", "keygen"));
    vault("up", "-d", "--wait", "--no-build");
    const log = execFileSync("docker", ["compose", "-p", name, "-f", "compose.yaml", "logs", "braise"], { env, encoding: "utf8", cwd: root });
    const url = `https://localhost:${port}`;
    secret("braise_ca.pem", await (await page.request.get(url + "/ca.pem")).body());

    // Three codes at once: the previous step, this one and the next.
    let step = -1;
    let key = "";
    const code = async () => totp(key, Date.now() + 30_000 * step++);
    await page.goto(url);
    await createAccount(page, /\b([A-Z0-9]{4}(?:-[A-Z0-9]{4})+)\b/.exec(log)![1]!, (s) => ((key = s), code()));
    await createProject(page, "Demo");
    await importLines(page, "GREETING=bonjour\nCOLOR=orange", ["GREETING"]);
    secret("node.token", await createApp(page, "node", code));
    await page.getByRole("button", { name: "Demo", exact: true }).click();
    secret("python.token", await createApp(page, "python", code));
    apps("up", "-d", "--no-build");
    for (const p of [env.NODE_PORT, env.PYTHON_PORT]) await expect.poll(() => get(p), { timeout: 20_000 }).toEqual({ greeting: "bonjour", color: "orange" });

    await base.step("live", async () => {
      await page.getByRole("button", { name: "Demo", exact: true }).click();
      await page.getByRole("button", { name: "GREETING", exact: true }).click();
      await page.getByLabel("Nouvelle valeur").fill("salut");
      await page.getByRole("button", { name: "Enregistrer" }).click();
      await expect(page.locator("#toast")).toContainText("2 applications sur 2 · Confirmation reçue");
      for (const p of [env.NODE_PORT, env.PYTHON_PORT]) expect(await get(p)).toEqual({ greeting: "salut", color: "orange" });
    });

    await base.step("refused by the applications", async () => {
      await page.getByRole("button", { name: "GREETING", exact: true }).click();
      await page.getByLabel("Nouvelle valeur").fill("x".repeat(81));
      await page.getByRole("button", { name: "Enregistrer" }).click();
      await expect(page.locator("#toast")).toContainText("80 caractères au plus");
      for (const p of [env.NODE_PORT, env.PYTHON_PORT]) await expect.poll(() => get(p)).toEqual({ greeting: "salut", color: "orange" });
    });

    await base.step("measures", async () => {
      if (!process.env.MEASURE) return;
      const { csrf } = await (await page.request.get(url + "/api/session")).json();
      const save = async (changes: object[]) => {
        const res = await page.request.post(url + "/api/envs/1/changes", { data: { changes, when: {} }, headers: { "X-CSRF-Token": csrf, Origin: url } });
        expect(res.status(), await res.text()).toBeLessThan(300);
      };
      const until = async (field: "greeting" | "color", value: string) => {
        while ((await get(env.NODE_PORT))?.[field] !== value) await new Promise((r) => setTimeout(r, 1));
      };
      const live: number[] = [];
      for (let i = 0; i < 40; i++) {
        const t = performance.now();
        await save([{ name: "GREETING", value: `n${i}`, hot: true }]);
        await until("greeting", `n${i}`);
        live.push(performance.now() - t);
        await new Promise((r) => setTimeout(r, 300));
      }
      live.sort((a, b) => a - b);
      await save(Array.from({ length: 78 }, (_, i) => ({ name: `FILL_${i}`, value: "x".repeat(60), hot: true })));
      await new Promise((r) => setTimeout(r, 1000));
      const id = vault("ps", "-q", "braise").trim();
      // Anonymous memory: what the program holds, without the file cache the system can take back.
      const memory = () => docker("run", "--rm", "--pid", `container:${id}`, "alpine:3.22", "grep", "-E", "VmHWM|VmRSS|RssAnon", "/proc/1/status").replace(/\s+/g, " ");
      const launchers = [`${name}-apps-node-1`].map((c) => docker("exec", c, "grep", "-E", "VmHWM|VmRSS|RssAnon", "/proc/1/status").replace(/\s+/g, " "));
      console.log(`live: median ${live[20]!.toFixed(0)} ms, 95th ${live[37]!.toFixed(0)} ms, max ${live[39]!.toFixed(0)} ms`);
      console.log(`server, 80 variables, 2 applications: ${memory()}| docker stats ${docker("stats", "--no-stream", "--format", "{{.MemUsage}}", id).trim()}`);
      console.log(`launcher: ${launchers}`);
      await save([{ name: "GREETING", value: "salut", hot: true }]);
      await until("greeting", "salut");
    });

    await base.step("restart", async () => {
      await page.getByRole("button", { name: "COLOR", exact: true }).click();
      await page.getByLabel("Nouvelle valeur").fill("bleu");
      await page.getByRole("button", { name: "Choisir l’heure" }).click();
      await page.getByLabel("Maintenant").check();
      const t = performance.now();
      await page.getByRole("button", { name: "Confirmer" }).click();
      for (const p of [env.NODE_PORT, env.PYTHON_PORT]) await expect.poll(() => get(p), { timeout: 15_000 }).toEqual({ greeting: "salut", color: "bleu" });
      if (process.env.MEASURE) console.log(`restart now, both applications back: ${(performance.now() - t).toFixed(0)} ms at most`);
      await expect(page.getByRole("button", { name: /^COLOR · .*Appliquée/ })).toBeVisible({ timeout: 20_000 });
    });

    await base.step("backup, then restore on an empty volume", async () => {
      vault("exec", "-T", "braise", "/braise-server", "backup", "/data/copy.db");
      vault("exec", "-T", "braise", "/braise-server", "check", "/data/copy.db");
      vault("cp", "braise:/data/copy.db", join(dir, "copy.db"));
      chmodSync(join(dir, "copy.db"), 0o444);
      vault("rm", "-sf", "braise"); // the network stays: the applications are on it
      docker("volume", "rm", `${name}_data`);
      vault("run", "--rm", "--no-deps", "-v", `${join(dir, "copy.db")}:/copy.db:ro`, "braise", "restore", "/copy.db");
      vault("up", "-d", "--wait", "--no-build");
      await page.goto(url);
      await expect(page.getByRole("heading", { name: "Variables" }).or(page.getByRole("heading", { name: "Ouvrir Braise" }))).toBeVisible();
      for (const p of [env.NODE_PORT, env.PYTHON_PORT]) expect(await get(p)).toEqual({ greeting: "salut", color: "bleu" });
    });
    await base.step("the container is closed", async () => {
      const id = vault("ps", "-q", "braise").trim();
      const [c] = JSON.parse(docker("inspect", id));
      expect(c.Config.User).toBe("65532:65532");
      expect(c.HostConfig.ReadonlyRootfs).toBe(true);
      expect(Object.values(c.HostConfig.PortBindings).flat()).toEqual([{ HostIp: "127.0.0.1", HostPort: String(port) }]);
    });
  } catch (error) {
    console.log(vault("logs", "--tail", "30"), apps("logs", "--tail", "30"));
    throw error;
  } finally {
    apps("down", "--volumes");
    vault("down", "--volumes");
    rmSync(dir, { recursive: true, force: true });
  }
});
