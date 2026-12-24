import { render } from "preact";
import { App } from "./app";
import { loadSession, readHash, say } from "./store";
import "./style.css";
import { initTheme } from "./theme";

initTheme();
addEventListener("hashchange", readHash);
readHash();
render(<App />, document.getElementById("app")!);

const start = () =>
  loadSession().catch((e: Error) => {
    say(e.message);
    setTimeout(start, 5000);
  });
void start();
