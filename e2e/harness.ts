// Starts the real server and the real launcher on a clock the test controls.
import { test as base, expect, type Page } from "@playwright/test";
import { type ChildProcess, execFileSync, spawn } from "node:child_process";
import { createHmac } from "node:crypto";
import { existsSync, mkdtempSync, mkdirSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("..", import.meta.url));
const bin = join(root, "bin/e2e");
export const password = "a fake test password";
export const start = new Date("2026-12-24T14:32:00+01:00").getTime();

export async function freePort(): Promise<number> {
  return new Promise((done) => {
    const s = createServer().listen(0, "127.0.0.1", () => {
      const { port } = s.address() as { port: number };
      s.close(() => done(port));
    });
  });
}

function base32(text: string): Buffer {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const bits = [...text].map((c) => alphabet.indexOf(c).toString(2).padStart(5, "0")).join("");
  return Buffer.from(bits.match(/.{8}/g)!.map((b) => parseInt(b, 2)));
}

export function totp(secret: string, at: number): string {
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(at / 30_000)));
  const mac = createHmac("sha1", base32(secret)).update(counter).digest();
  const offset = mac[19]! & 15;
  return String((mac.readUInt32BE(offset) & 0x7fffffff) % 1_000_000).padStart(6, "0");
}

export interface Demo {
  /** What the application sees: live value, value at start, and its process. */
  sees(name: string): Promise<{ pid: number; live: string | null; start: string | null; braise: string[] }>;
  log(): string;
  stop(): Promise<number | null>;
}

export class Vault {
  now = start;
  secret = "";
  page!: Page;
  private server?: ChildProcess;
  private logText = "";
  private children: ChildProcess[] = [];
  readonly launchers: (() => string)[] = [];

  private constructor(
    readonly dir: string,
    readonly port: number,
  ) {}

  get url(): string {
    return `https://localhost:${this.port}`;
  }

  static async open(): Promise<Vault> {
    const v = new Vault(mkdtempSync(join(tmpdir(), "braise-e2e-")), await freePort());
    mkdirSync(join(v.dir, "data"));
    v.writeClock();
    writeFileSync(join(v.dir, "master.key"), execFileSync(join(bin, "braise-server"), ["keygen"]), { mode: 0o600 });
    await v.startServer();
    return v;
  }

  private writeClock(): void {
    const file = join(this.dir, "clock");
    writeFileSync(file + ".new", new Date(this.now).toISOString());
    renameSync(file + ".new", file);
  }

  /** Moves the time of the server, of the launchers and of the page. */
  async advance(ms: number): Promise<void> {
    this.now += ms;
    this.writeClock();
    await this.page?.clock.setFixedTime(this.now);
    await new Promise((r) => setTimeout(r, 30)); // the binaries read the clock every 10 ms
  }

  /** Lets the launchers look at what the application answered, which they do on their clock. */
  async answers(): Promise<void> {
    for (let i = 0; i < 10; i++) await this.advance(60);
  }

  /** A code that was never used: each one works once. */
  async code(): Promise<string> {
    await this.advance(30_000);
    return totp(this.secret, this.now);
  }

  serverEnv(): Record<string, string> {
    return {
      BRAISE_TEST_CLOCK: join(this.dir, "clock"),
      BRAISE_HOSTS: "localhost",
      BRAISE_LISTEN: `127.0.0.1:${this.port}`,
      BRAISE_DATA: join(this.dir, "data"),
      BRAISE_MASTER_KEY_FILE: join(this.dir, "master.key"),
    };
  }

  async startServer(): Promise<void> {
    const child = spawn(join(bin, "braise-server"), [], { env: this.serverEnv(), stdio: ["ignore", "pipe", "pipe"] });
    this.server = child;
    for (const s of [child.stdout, child.stderr]) s.on("data", (d) => (this.logText += d));
    await expect.poll(() => this.healthy(), { timeout: 15_000, message: this.logText }).toBe(true);
  }

  private async healthy(): Promise<boolean> {
    try {
      execFileSync(join(bin, "braise-server"), ["health"], { env: this.serverEnv(), stdio: "ignore" });
      return true;
    } catch {
      return false;
    }
  }

  async stopServer(): Promise<void> {
    await end(this.server);
  }

  log(): string {
    return this.logText;
  }

  setupCode(): string {
    return /\b([A-Z0-9]{4}(?:-[A-Z0-9]{4})+)\b/.exec(this.logText)![1]!;
  }

  /** Starts the demonstration application with `braise run`. */
  async demo(token: string, env: Record<string, string> = {}): Promise<Demo> {
    const name = token.slice(4, 12).replace(/\W/g, "x");
    const port = env.DEMO_PORT ? Number(env.DEMO_PORT) : await freePort();
    writeFileSync(join(this.dir, name), token, { mode: 0o600 });
    const ca = join(this.dir, "ca.pem");
    if (!existsSync(ca)) writeFileSync(ca, await (await this.page.request.get(this.url + "/ca.pem")).body());
    const child = spawn(join(bin, "braise"), ["run", "--", process.execPath, join(root, "e2e/demo-app.mjs")], {
      env: {
        PATH: process.env.PATH!,
        DEMO_PORT: String(port),
        BRAISE_TEST_CLOCK: join(this.dir, "clock"),
        BRAISE_URL: this.url,
        BRAISE_TOKEN_FILE: join(this.dir, name),
        BRAISE_CA_FILE: ca,
        BRAISE_CACHE_DIR: join(this.dir, name + "-cache"),
        ...env,
      },
      stdio: ["ignore", "pipe", "pipe"],
    });
    this.children.push(child);
    let text = "";
    this.launchers.push(() => text);
    for (const s of [child.stdout, child.stderr]) s.on("data", (d) => (text += d));
    return {
      sees: async (variable) => (await fetch(`http://127.0.0.1:${port}/${variable}`)).json(),
      log: () => text,
      stop: () => end(child),
    };
  }

  async close(): Promise<void> {
    await Promise.all(this.children.map(end));
    await this.stopServer();
    rmSync(this.dir, { recursive: true, force: true });
  }

  // ---- steps in the page ----

  async createAccount(): Promise<void> {
    await this.page.goto(this.url);
    await createAccount(this.page, this.setupCode(), (secret) => ((this.secret = secret), this.code()));
  }

  async login(): Promise<void> {
    await this.page.getByLabel("Mot de passe").fill(password);
    await this.page.getByRole("button", { name: "Continuer" }).click();
    await this.page.getByLabel("Code à six chiffres").fill(await this.code());
    await this.page.getByRole("button", { name: "Se connecter" }).click();
  }

  createProject = (name: string) => createProject(this.page, name);

  createApp = (name: string) => createApp(this.page, name, () => this.code());

  importLines = (text: string, live: string[]) => importLines(this.page, text, live);

  async edit(name: string, value: string, button: string): Promise<void> {
    await this.page.getByRole("button", { name, exact: true }).click();
    await this.page.getByLabel("Nouvelle valeur").fill(value);
    await this.page.getByRole("button", { name: button }).click();
  }

  /** Fifteen minutes after the last code, the page asks again before a change. */
  async confirm(): Promise<void> {
    const dialog = this.page.getByRole("dialog", { name: "Confirme que c’est toi" });
    await dialog.getByLabel("Code à six chiffres").fill(await this.code());
    await dialog.getByRole("button", { name: "Continuer" }).click();
    await expect(dialog).toBeHidden();
  }

  /** The text of the exported .env. */
  async export(): Promise<string> {
    const { page } = this;
    await page.getByRole("button", { name: "Affichage et projet" }).click();
    await page.getByRole("button", { name: "Exporter en .env" }).click();
    await page.getByLabel("Code à six chiffres").fill(await this.code());
    const [file] = await Promise.all([page.waitForEvent("download"), page.getByRole("button", { name: "Télécharger" }).click()]);
    return readFileSync(await file.path(), "utf8");
  }

  /** A port that stays the same when the application starts again. */
  port2 = freePort;

  state(name: string) {
    return this.page.getByRole("button", { name: new RegExp(`^${name} · .* · Détails$`) });
  }
}

export async function createAccount(page: Page, setupCode: string, code: (secret: string) => Promise<string>): Promise<void> {
  await page.getByLabel("Code de premier lancement").fill(setupCode);
  await page.getByRole("button", { name: "Continuer" }).click();
  const secret = await page.getByLabel("Ou saisis cette clé").inputValue();
  await page.getByLabel("Ton nom").fill("Lucas Morel");
  await page.getByLabel("Mot de passe", { exact: true }).fill(password);
  await page.getByLabel("Encore une fois").fill(password);
  await page.getByLabel("Code affiché par ton téléphone").fill(await code(secret));
  await page.getByRole("button", { name: "Créer le compte" }).click();
  await page.getByRole("button", { name: "Je les ai notés" }).click();
}

export async function createProject(page: Page, name: string): Promise<void> {
  await page.getByRole("button", { name: /Créer un projet|Nouveau projet/ }).click();
  await page.getByLabel("Nom du projet").fill(name);
  await page.getByRole("button", { name: "Créer le projet" }).click();
  await expect(page.getByRole("heading", { name: "Variables" })).toBeVisible();
}

/** Creates an application in the environment on screen and returns its token. */
export async function createApp(page: Page, name: string, code: () => Promise<string>): Promise<string> {
  await page.getByRole("button", { name: "Connexions des applications" }).click();
  await page.getByRole("button", { name: "Brancher une application" }).click();
  await page.getByLabel("Nom du service").fill(name);
  await page.getByLabel("Code à six chiffres").fill(await code());
  await page.getByRole("button", { name: "Créer le jeton" }).click();
  const token = await page.getByLabel("Jeton", { exact: true }).inputValue();
  await page.getByRole("button", { name: "J’ai terminé" }).click();
  return token;
}

export async function importLines(page: Page, text: string, live: string[]): Promise<void> {
  await page.getByRole("button", { name: "Importer un fichier .env" }).click();
  await page.getByLabel("Ou colle les lignes").fill(text);
  await page.getByRole("button", { name: "Prévisualiser" }).click();
  for (const name of live) await page.locator(".importRow", { hasText: name }).getByRole("checkbox").check();
  await page.getByRole("button", { name: "Confirmer" }).click();
  await expect(page.getByRole("dialog")).toBeHidden();
}

async function end(child?: ChildProcess): Promise<number | null> {
  if (!child || child.exitCode !== null || child.signalCode !== null) return child?.exitCode ?? null;
  const ended = new Promise<number | null>((done) => child.once("exit", done));
  child.kill("SIGTERM");
  const force = setTimeout(() => child.kill("SIGKILL"), 8000);
  const code = await ended;
  clearTimeout(force);
  return code;
}

export const test = base.extend<{ vault: Vault }>({
  vault: async ({ page }, use, info) => {
    const vault = await Vault.open();
    vault.page = page;
    await page.clock.setFixedTime(vault.now);
    const problems: string[] = [];
    page.on("console", (m) => m.type() === "error" && !/status of (4|5)\d\d|WebSocket|ERR_CONNECTION/.test(m.text()) && problems.push(m.text()));
    page.on("pageerror", (e) => problems.push(e.message));
    await use(vault);
    await vault.close();
    if (info.status !== "passed") {
      await info.attach("server log", { body: vault.log() });
      await info.attach("launcher logs", { body: vault.launchers.map((log) => log()).join("\n---\n") });
    }
    expect(problems, "errors in the console of the browser").toEqual([]);
  },
});
export { expect };
