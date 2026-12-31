// Shows one item of each .deck at a time, starting with today's. Without JavaScript, all are shown.
for (const deck of document.querySelectorAll(".deck")) {
  const items = [...deck.children];
  const now = new Date();
  let at = Math.floor(Date.UTC(now.getFullYear(), now.getMonth(), now.getDate()) / 864e5) % items.length;
  const show = () => items.forEach((x, i) => {
    x.hidden = i !== at;
    const d = x.querySelector("details");
    if (d) d.open = false;
  });
  const next = document.createElement("button");
  next.className = "btn";
  next.type = "button";
  next.textContent = deck.dataset.next;
  next.addEventListener("click", () => { at = (at + 1) % items.length; show(); });
  deck.setAttribute("aria-live", "polite");
  deck.after(next);
  show();
}
