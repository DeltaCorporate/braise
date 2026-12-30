// The demonstration of the home page, the copy buttons and the menu on a phone.
for (const button of document.querySelectorAll(".code button")) {
  if (!navigator.clipboard) break;
  const label = button.textContent;
  button.hidden = false;
  button.addEventListener("click", async () => {
    await navigator.clipboard.writeText(button.parentElement.querySelector("code").textContent);
    button.textContent = button.dataset.done;
    setTimeout(() => (button.textContent = label), 1600);
  });
}

const menu = document.querySelector(".menu details");
if (menu) {
  const small = matchMedia("(max-width: 820px)");
  const fold = () => (menu.open = !small.matches);
  small.addEventListener("change", fold);
  fold();
}

const demo = document.querySelector(".demo");
if (demo) {
  const text = demo.dataset;
  const $ = (s) => demo.querySelector(s);
  const [form, input, greeting, pid, since, answer] = ["form", "#greeting", ".greeting", ".process b", ".process span", ".answer"].map($);
  const wait = (ms) => new Promise((done) => setTimeout(done, ms));
  let run = 0;

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const mine = ++run;
    const value = input.value.trim();
    const restart = form.elements.how.value === "restart";
    demo.classList.remove("sending", "busy");
    if (value === greeting.textContent) {
      answer.textContent = text.same;
      return;
    }
    void demo.offsetWidth; // starts the animation again
    demo.classList.add("sending");
    answer.textContent = text.sending;
    await wait(560);
    if (mine !== run) return;
    if (restart) {
      demo.classList.add("busy");
      answer.textContent = text.restarting;
      await wait(900);
      if (mine !== run) return;
      pid.textContent = Number(pid.textContent) + 1;
      since.textContent = text.seconds;
    }
    demo.classList.remove("sending", "busy");
    if (value.length > 20) {
      answer.textContent = text.refused;
      input.value = greeting.textContent;
      return;
    }
    greeting.textContent = value;
    answer.textContent = restart ? text.restart : text.live;
  });
}
