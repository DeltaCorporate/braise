import type { ComponentChildren, JSX, VNode } from "preact";
import { useEffect, useLayoutEffect, useRef, useState } from "preact/hooks";
import { Icon, type IconName } from "./icons";
import { api, closeDialog, store, update, useStore } from "./store";
import { planLabel } from "./format";
import type { State } from "./types";

type Kids = { children?: ComponentChildren };

export const Note = ({ children, live }: Kids & { live?: boolean }) => (
  <p class="note" role={live ? "status" : undefined}>
    {children}
  </p>
);

export function Btn({ icon, primary, submit, children, ...rest }: { icon?: IconName; primary?: boolean; submit?: boolean } & JSX.IntrinsicElements["button"]) {
  return (
    <button type={submit ? "submit" : "button"} class={"btn" + (primary ? " primary" : "")} {...rest}>
      {icon && <Icon n={icon} />}
      {children}
    </button>
  );
}

export function Field({ label, ...input }: { label: string } & JSX.IntrinsicElements["input"]) {
  return (
    <label class="field">
      {label}
      <input type="text" autocomplete="off" {...input} />
    </label>
  );
}

/** A value: may be long, may hold several lines. Enter sends the form, Shift+Enter adds a line. */
export function ValueField({ label, ...area }: { label: string } & JSX.IntrinsicElements["textarea"]) {
  return (
    <label class="field">
      {label}
      <textarea
        class="mono value"
        rows={1}
        autocomplete="off"
        spellcheck={false}
        onKeyDown={(e) => {
          if (e.key === "Enter" && !e.shiftKey && !e.currentTarget.readOnly) {
            e.preventDefault();
            e.currentTarget.form?.requestSubmit();
          }
        }}
        {...area}
      />
    </label>
  );
}

export const CodeField = (props: { label?: string } & JSX.IntrinsicElements["input"]) => (
  <Field label="Code à six chiffres" name="code" class="pin" inputMode="numeric" autocomplete="one-time-code" maxLength={6} pattern="[0-9]{6}" required placeholder="000000" {...props} />
);

/** Runs an action, shows its error, and blocks a second click meanwhile. */
export function useAction() {
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (error) box.current?.focus();
  }, [error]);
  const run = async (action: () => unknown) => {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      await action();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };
  const alert = (
    <div role="alert" class="problem" tabIndex={-1} hidden={!error} ref={box}>
      {error}
    </div>
  );
  return { run, busy, alert, fail: setError };
}

interface FormProps {
  title: string;
  eyebrow?: string;
  submit?: string;
  cancel?: string | null;
  left?: VNode | false;
  disabled?: boolean;
  onSubmit?: (data: FormData) => unknown;
  children?: ComponentChildren;
}

/** The content of the dialog: a title, fields, and one main action. */
export function Form({ title, eyebrow, submit = "Fermer", cancel = "Annuler", left, disabled, onSubmit, children }: FormProps) {
  const { run, busy, alert } = useAction();
  const env = store.env;
  return (
    <form
      class="form"
      onSubmit={(e) => {
        e.preventDefault();
        const data = new FormData(e.currentTarget);
        void run(() => (onSubmit ? onSubmit(data) : closeDialog()));
      }}
    >
      <div class="dlghead">
        <div>
          <div class="eyebrow">{eyebrow ?? (env ? `${env.project} · ${env.name}` : "")}</div>
          <h2 id="modalName">{title}</h2>
        </div>
        <button type="button" class="iconbtn" aria-label="Fermer" onClick={closeDialog}>
          <Icon n="x" />
        </button>
      </div>
      {alert}
      {children}
      <footer>
        {left}
        <span class="grow" />
        {cancel && <Btn onClick={closeDialog}>{cancel}</Btn>}
        <Btn primary submit disabled={disabled || busy}>
          {submit}
        </Btn>
      </footer>
    </form>
  );
}

export function DialogHost() {
  const { dialog } = useStore();
  const ref = useRef<HTMLDialogElement>(null);
  const back = useRef<Element | null>(null);
  useLayoutEffect(() => {
    const el = ref.current!;
    if (dialog && !el.open) {
      back.current = document.activeElement;
      el.showModal();
    }
    if (!dialog && el.open) {
      el.close();
      if (back.current instanceof HTMLElement && back.current.isConnected) back.current.focus({ preventScroll: true });
    }
    if (dialog) {
      el.scrollTop = 0;
      const first = el.querySelector<HTMLElement>("[autofocus],input:not([type=hidden],:disabled,[readonly]),textarea:not([readonly])") ?? el.querySelector<HTMLElement>("footer .primary");
      first?.focus({ preventScroll: true });
    }
  }, [dialog?.key]);
  return (
    <dialog id="modal" aria-labelledby="modalName" class={(dialog?.node.props as { wide?: boolean } | undefined)?.wide ? "wide" : ""} ref={ref} onClose={() => store.dialog && closeDialog()}>
      {dialog && <div key={dialog.key}>{dialog.node}</div>}
    </dialog>
  );
}

/** Above everything else: what was typed below stays there. */
export function ConfirmHost() {
  const { confirm } = useStore();
  const ref = useRef<HTMLDialogElement>(null);
  const { run, busy, alert, fail } = useAction();
  useLayoutEffect(() => {
    if (confirm) ref.current!.showModal();
  }, [confirm]);
  if (!confirm) return null;
  const end = (given: boolean) => {
    ref.current?.close();
    update({ confirm: null });
    fail("");
    confirm(given);
  };
  return (
    <dialog
      id="confirm"
      aria-labelledby="confirmName"
      ref={ref}
      onCancel={(e) => {
        e.preventDefault();
        end(false);
      }}
    >
      <form
        class="form"
        onSubmit={(e) => {
          e.preventDefault();
          const code = String(new FormData(e.currentTarget).get("code"));
          void run(async () => {
            await api("/confirm", { code });
            end(true);
          });
        }}
      >
        <div class="dlghead">
          <h2 id="confirmName">Confirme que c’est toi</h2>
        </div>
        {alert}
        <Note>Un code est redemandé après quinze minutes, avant tout changement.</Note>
        <CodeField autofocus />
        <footer>
          <span class="grow" />
          <Btn onClick={() => end(false)}>Annuler</Btn>
          <Btn primary submit disabled={busy}>
            Continuer
          </Btn>
        </footer>
      </form>
    </dialog>
  );
}

// ---- popover ----

export function togglePop(anchor: HTMLElement, content: ComponentChildren): void {
  if (store.pop?.anchor === anchor) closePop(true);
  else {
    store.pop?.anchor.removeAttribute("aria-expanded");
    anchor.setAttribute("aria-expanded", "true");
    update({ pop: { anchor, content } });
  }
}

export function closePop(focus = false): void {
  const pop = store.pop;
  if (!pop) return;
  pop.anchor.removeAttribute("aria-expanded");
  update({ pop: null });
  if (focus && pop.anchor.isConnected) pop.anchor.focus({ preventScroll: true });
}

export function PopHost() {
  const { pop } = useStore();
  const ref = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!pop || !el) return;
    const r = pop.anchor.getBoundingClientRect();
    const { offsetWidth: width, offsetHeight: height } = el;
    let left = r.left;
    let top = r.bottom + 7;
    if (left + width > innerWidth - 12) left = r.right - width;
    if (top + height > innerHeight - 10) top = r.top - height - 8;
    el.style.left = Math.max(10, Math.min(left, innerWidth - width - 10)) + "px";
    el.style.top = Math.max(10, Math.min(top, innerHeight - height - 10)) + "px";
    (el.querySelector<HTMLElement>("input,button") ?? el).focus({ preventScroll: true });
    const outside = (e: Event) => {
      const target = e.target as Node;
      if (!el.contains(target) && !pop.anchor.contains(target)) closePop();
    };
    const close = () => closePop();
    document.addEventListener("pointerdown", outside);
    document.addEventListener("focusin", outside);
    addEventListener("resize", close);
    return () => {
      document.removeEventListener("pointerdown", outside);
      document.removeEventListener("focusin", outside);
      removeEventListener("resize", close);
    };
  }, [pop]);
  if (!pop) return null;
  return (
    <div id="pop" tabIndex={-1} ref={ref} key={pop.anchor.id + pop.anchor.ariaLabel}>
      {pop.content}
    </div>
  );
}

/** A line of a menu: closes it, then acts. */
export const Option = ({ icon, active, onPick, children }: Kids & { icon?: IconName; active?: boolean; onPick: () => void }) => (
  <button
    type="button"
    onClick={() => {
      closePop(true);
      onPick();
    }}
  >
    {icon && <Icon n={icon} />}
    {children}
    {active && (
      <span class="end">
        <Icon n="check" />
      </span>
    )}
  </button>
);

export const Message = ({ title, children }: Kids & { title: ComponentChildren }) => (
  <div class="message">
    <strong>{title}</strong>
    {children}
  </div>
);

// ---- states ----

export const stateNames: Record<State, string> = {
  applied: "Appliquée",
  waiting: "En attente",
  working: "En cours",
  refused: "Refusée",
  delivered: "Transmise",
  saved: "Enregistrée",
};
export const stateIcons: Record<State, IconName> = {
  applied: "circle-check",
  waiting: "clock-3",
  working: "loader-circle",
  refused: "circle-x",
  delivered: "check",
  saved: "minus",
};
const stateClasses: Record<State, string> = { applied: "ok", waiting: "wait", working: "working", refused: "bad", delivered: "sent", saved: "idle" };

export function StateButton({ name, state, planAt, onClick }: { name: string; state: State; planAt?: number; onClick: (el: HTMLElement) => void }) {
  const time = state === "waiting" && planAt ? planLabel(planAt) : "";
  return (
    <button type="button" class={`state ${stateClasses[state]}`} aria-label={`${name} · ${stateNames[state]}${time && ` à ${time}`} · Détails`} onClick={(e) => onClick(e.currentTarget)}>
      <Icon n={stateIcons[state]} />
      {stateNames[state]}
      {time && ` · ${time}`}
      {(state === "refused" || state === "delivered") && <Icon n="info" />}
    </button>
  );
}

export const Kind = ({ hot }: { hot: boolean }) => (
  <span class={"kind" + (hot ? " hot" : "")}>
    <Icon n={hot ? "zap" : "rotate-cw"} />
    {hot ? "À chaud" : "Au redémarrage"}
  </span>
);

// ---- pages ----

export const PageHead = ({ title, note, children }: Kids & { title: string; note: ComponentChildren }) => (
  <div class="pageHead">
    <div>
      <h1>{title}</h1>
      <Note>{note}</Note>
    </div>
    {children}
  </div>
);

export const Panel = ({ title, children }: Kids & { title: string }) => (
  <section class="block">
    <h2>{title}</h2>
    {children}
  </section>
);

export const Entry = ({ title, sub, children }: Kids & { title: ComponentChildren; sub?: ComponentChildren }) => (
  <div class="entry">
    <div>
      <strong>{title}</strong>
      {sub && <Note>{sub}</Note>}
    </div>
    {children}
  </div>
);

/** Redraws from time to time, for "Il y a 2 min". */
export function useNow(every = 30_000): number {
  const [now, setNow] = useState(Date.now());
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), every);
    return () => clearInterval(t);
  }, [every]);
  return now;
}

export function download(name: string, text: string): void {
  const url = URL.createObjectURL(new Blob([text], { type: "text/plain;charset=utf-8" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 2000);
}
