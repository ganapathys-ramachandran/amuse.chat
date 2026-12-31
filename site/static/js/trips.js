// Loads the Go trip planner. Everything runs here in the browser; nothing typed is sent anywhere.
const root = document.getElementById("trips");

function render(query) {
  root.innerHTML = window.amuseTrip(query); // escaped by Go's html/template
}

root.addEventListener("submit", (e) => {
  e.preventDefault();
  render(new URLSearchParams(new FormData(e.target)).toString());
  (root.querySelector(".error") || root.querySelector("h2")).scrollIntoView();
});

root.addEventListener("input", (e) => {
  if (e.target.id !== "to" || e.target.value.trim().length < 2) return;
  root.querySelector("#places").replaceChildren(...window.amusePlaces(e.target.value).map((v) => Object.assign(document.createElement("option"), { value: v })));
});

window.addEventListener("amuse-ready", () => render(""));

(async () => {
  try {
    const go = new Go();
    const r = await fetch("/grownups/away/trips.wasm");
    if (!r.ok) throw new Error(r.status);
    const { instance } = await WebAssembly.instantiate(await r.arrayBuffer(), go.importObject);
    go.run(instance);
  } catch {
    root.textContent = "The planner couldn't load. Check your connection and reload the page.";
  }
})();
