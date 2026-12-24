export type Theme = "dark" | "light";

const key = "braise-theme";
const system = matchMedia("(prefers-color-scheme: light)");

export const theme = (): Theme => (document.documentElement.dataset.theme === "light" ? "light" : "dark");

export function initTheme(): void {
  const read = () => localStorage.getItem(key) as Theme | null;
  const apply = () => {
    document.documentElement.dataset.theme = read() ?? (system.matches ? "light" : "dark");
  };
  apply();
  system.addEventListener("change", apply);
}

export function toggleTheme(): void {
  const next = theme() === "dark" ? "light" : "dark";
  localStorage.setItem(key, next);
  document.documentElement.dataset.theme = next;
}
