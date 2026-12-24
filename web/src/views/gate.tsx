// Before the vault: first launch and login.
import type { ComponentChildren } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import { Logo } from "../icons";
import { api, loadSession, say, store, update } from "../store";
import { Btn, CodeField, Field, Note, useAction } from "../ui";
import { openNewProject } from "./project";
import { RecoveryCodes } from "./pages";

function Gate({ eyebrow, title, submit, onSubmit, children, tall }: { eyebrow: string; title: string; submit: string; onSubmit: (data: FormData) => unknown; children?: ComponentChildren; tall?: boolean }) {
  const { run, busy, alert } = useAction();
  const form = useRef<HTMLFormElement>(null);
  useEffect(() => form.current?.querySelector<HTMLElement>("input")?.focus(), [title]);
  return (
    <div class={"gate" + (tall ? " tall" : "")}>
      <Logo />
      <form
        class="gateBody form"
        ref={form}
        onSubmit={(e) => {
          e.preventDefault();
          const data = new FormData(e.currentTarget);
          void run(() => onSubmit(data));
        }}
      >
        <div class="eyebrow">{eyebrow}</div>
        <h1>{title}</h1>
        {alert}
        {children}
        <Btn primary submit disabled={busy}>
          {submit}
        </Btn>
      </form>
    </div>
  );
}

export function Login() {
  const [step, setStep] = useState<"password" | "code" | "recovery">("password");
  if (step === "password") {
    return (
      <Gate
        key="password"
        eyebrow="Connexion · 1 / 2"
        title="Ouvrir Braise"
        submit="Continuer"
        onSubmit={async (data) => {
          await api("/login", { password: data.get("password") });
          setStep("code");
        }}
      >
        <Field label="Mot de passe" name="password" type="password" autocomplete="current-password" required />
      </Gate>
    );
  }
  return (
    <Gate
      key={step}
      eyebrow="Connexion · 2 / 2"
      title="Confirmer ton identité"
      submit="Se connecter"
      onSubmit={async (data) => {
        try {
          const { recovery } = await api<{ recovery: boolean }>("/login/verify", { code: String(data.get("code")).trim() });
          await loadSession();
          if (recovery) say("Code de secours utilisé. Il ne marchera plus.");
        } catch (e) {
          if ((e as { code?: string }).code === "unauthorized") setStep("password");
          throw e;
        }
      }}
    >
      {step === "code" ? <CodeField /> : <Field label="Code de secours" name="code" class="mono" required spellcheck={false} />}
      <Btn onClick={() => setStep("password")}>Retour</Btn>
      <button type="button" class="linkbtn" onClick={() => setStep(step === "code" ? "recovery" : "code")}>
        {step === "code" ? "Utiliser un code de secours" : "Utiliser mon téléphone"}
      </button>
    </Gate>
  );
}

/** The QR code comes as rows of 0 and 1. */
export function Qr({ rows, secret }: { rows: string[]; secret: string }) {
  let path = "";
  rows.forEach((row, y) => {
    for (const m of row.matchAll(/1+/g)) path += `M${m.index} ${y}h${m[0].length}v1h-${m[0].length}z`;
  });
  return (
    <>
      <Note>Scanne ce code avec ton application d’authentification.</Note>
      <svg class="qr" viewBox={`0 0 ${rows.length} ${rows.length}`} shape-rendering="crispEdges" role="img" aria-label="Code à scanner">
        <path fill="currentColor" d={path} />
      </svg>
      <Field label="Ou saisis cette clé" class="mono" readOnly value={secret} onFocus={(e) => e.currentTarget.select()} />
    </>
  );
}

export function FirstLaunch() {
  const [setupCode, setSetupCode] = useState("");
  const [totp, setTotp] = useState<{ secret: string; qr: string[] } | null>(null);
  if (!totp) {
    return (
      <Gate
        eyebrow="Premier lancement · 1 / 3"
        title="Prendre possession du coffre"
        submit="Continuer"
        onSubmit={async (data) => {
          const code = String(data.get("setup")).trim();
          setTotp(await api("/setup/start", { setupCode: code }));
          setSetupCode(code);
        }}
      >
        <Field label="Code de premier lancement" name="setup" class="mono" required spellcheck={false} />
        <Note>Il est écrit dans le journal du serveur : seul celui qui l’a installé peut créer le compte.</Note>
      </Gate>
    );
  }
  return (
    <Gate
      tall
      eyebrow="Premier lancement · 2 / 3"
      title="Créer ton compte"
      submit="Créer le compte"
      onSubmit={async (data) => {
        if (data.get("password") !== data.get("again")) throw new Error("Les deux mots de passe sont différents.");
        const { recovery } = await api<{ recovery: string[] }>("/setup/finish", { setupCode, name: data.get("name"), password: data.get("password"), code: data.get("code") });
        update({ recovery });
        await loadSession();
      }}
    >
      <Field label="Ton nom" name="name" required maxLength={45} />
      <Field label="Mot de passe" name="password" type="password" autocomplete="new-password" minLength={12} required placeholder="12 caractères au moins" />
      <Field label="Encore une fois" name="again" type="password" autocomplete="new-password" minLength={12} required />
      <Qr rows={totp.qr} secret={totp.secret} />
      <CodeField label="Code affiché par ton téléphone" />
    </Gate>
  );
}

/** Shown once, right after the account is created. */
export function FirstCodes() {
  return (
    <Gate tall eyebrow="Premier lancement · 3 / 3" title="Garde ces codes de secours" submit="Je les ai notés" onSubmit={() => update({ recovery: null })}>
      <RecoveryCodes codes={store.recovery ?? []} />
    </Gate>
  );
}

/** The vault is open, but empty. */
export const FirstProject = ({ skip }: { skip: () => void }) => (
  <div class="gate">
    <Logo />
    <div class="gateBody">
      <div class="eyebrow">Premier lancement</div>
      <h1>Ton premier projet</h1>
      <Note>Le coffre est vide. Crée un projet, puis importe un fichier .env ou ajoute une variable.</Note>
      <Btn primary icon="plus" onClick={openNewProject}>
        Créer un projet
      </Btn>
      <button type="button" class="linkbtn" onClick={skip}>
        Voir l’accueil
      </button>
    </div>
  </div>
);
