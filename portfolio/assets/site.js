(function () {
  "use strict";
  const data = globalThis.FV_EVIDENCE;
  const buttons = [...document.querySelectorAll("[data-case]")];
  const byId = (id) => document.getElementById(id);
  function select(id) {
    const item = data.cases.find((row) => row.id === id);
    if (!item) return;
    buttons.forEach((button) => button.setAttribute("aria-pressed", String(button.dataset.case === id)));
    byId("case-name").textContent = item.name;
    const status = byId("case-status");
    status.textContent = item.status;
    status.dataset.tone = item.tone;
    byId("success-count").textContent = item.successful + "/" + item.requests;
    byId("success-rate").textContent = (100 * item.successful / item.requests).toFixed(1) + "% success";
    byId("p95").textContent = item.p95_ms.toFixed(3) + " ms";
    byId("span-count").textContent = String(item.spans);
    byId("request-summary").textContent = item.successful + " succeeded · " + (item.requests - item.successful) + " failed";
    const tiles = [];
    for (let i = 0; i < item.requests; i++) {
      const tile = document.createElement("span");
      tile.className = i < item.successful ? "request-tile good" : "request-tile bad";
      tile.textContent = i < item.successful ? "✓" : "×";
      tiles.push(tile);
    }
    byId("request-grid").replaceChildren(...tiles);
    byId("case-finding").textContent = item.finding;
  }
  buttons.forEach((button) => button.addEventListener("click", () => select(button.dataset.case)));
  select("baseline");
  byId("copy-command").addEventListener("click", async () => {
    const status = byId("copy-status");
    try {
      if (!navigator.clipboard) throw new Error("clipboard unavailable");
      await navigator.clipboard.writeText(byId("run-command").textContent);
      status.textContent = "Commands copied.";
    } catch {
      const range = document.createRange();
      range.selectNodeContents(byId("run-command"));
      const selection = window.getSelection();
      if (selection) {
        selection.removeAllRanges();
        selection.addRange(range);
      }
      status.textContent = "Commands selected; copy them manually.";
    }
  });
}());
