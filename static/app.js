// Beerio Kart UI: report-scores modal with a reorderable player list, and the
// reset confirmation. The server's /record endpoint expects one `order` field
// per player, holding the player's *original* slot index, in finishing order.

(function () {
  "use strict";

  const reportModal = document.getElementById("report-modal");
  const resetModal = document.getElementById("reset-modal");
  const playersModal = document.getElementById("players-modal");
  const reorderList = document.getElementById("reorder-list");
  const reportHeat = document.getElementById("report-heat");
  const reportForm = document.getElementById("report-form");

  function openModal(m) { m.hidden = false; }
  function closeModal(m) { m.hidden = true; }

  // --- build the reorder rows for a heat ---
  function buildRows(players) {
    reorderList.innerHTML = "";
    players.forEach((name, originalIndex) => {
      const li = document.createElement("li");
      li.draggable = true;
      li.dataset.index = String(originalIndex); // original slot index, never changes
      li.innerHTML = `
        <span class="rank"></span>
        <span class="grip">⠿</span>
        <span class="rname"></span>
        <span class="arrows">
          <button type="button" data-up aria-label="Move up">▲</button>
          <button type="button" data-down aria-label="Move down">▼</button>
        </span>`;
      li.querySelector(".rname").textContent = name;
      reorderList.appendChild(li);
    });
    refreshRanks();
  }

  // Renumber the rank badges and disable end-of-list arrows.
  function refreshRanks() {
    const rows = [...reorderList.children];
    rows.forEach((li, i) => {
      li.querySelector(".rank").textContent = String(i + 1);
      li.querySelector("[data-up]").disabled = i === 0;
      li.querySelector("[data-down]").disabled = i === rows.length - 1;
    });
  }

  // --- arrow reordering ---
  reorderList.addEventListener("click", (e) => {
    const li = e.target.closest("li");
    if (!li) return;
    if (e.target.matches("[data-up]") && li.previousElementSibling) {
      reorderList.insertBefore(li, li.previousElementSibling);
      refreshRanks();
    } else if (e.target.matches("[data-down]") && li.nextElementSibling) {
      reorderList.insertBefore(li.nextElementSibling, li);
      refreshRanks();
    }
  });

  // --- drag reordering ---
  let dragging = null;
  reorderList.addEventListener("dragstart", (e) => {
    dragging = e.target.closest("li");
    if (dragging) dragging.classList.add("dragging");
  });
  reorderList.addEventListener("dragend", () => {
    if (dragging) dragging.classList.remove("dragging");
    dragging = null;
    refreshRanks();
  });
  reorderList.addEventListener("dragover", (e) => {
    e.preventDefault();
    if (!dragging) return;
    const after = [...reorderList.querySelectorAll("li:not(.dragging)")].find((li) => {
      const box = li.getBoundingClientRect();
      return e.clientY < box.top + box.height / 2;
    });
    if (after) reorderList.insertBefore(dragging, after);
    else reorderList.appendChild(dragging);
  });

  // --- open report modal ---
  document.querySelectorAll("[data-report]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const players = JSON.parse(btn.dataset.players);
      reportHeat.value = btn.dataset.heat;
      document.getElementById("report-heading").textContent = btn.dataset.title;
      buildRows(players);
      openModal(reportModal);
    });
  });

  // --- on submit, emit hidden `order` inputs in current visual order ---
  reportForm.addEventListener("submit", () => {
    reportForm.querySelectorAll("input[name=order]").forEach((n) => n.remove());
    [...reorderList.children].forEach((li) => {
      const hidden = document.createElement("input");
      hidden.type = "hidden";
      hidden.name = "order";
      hidden.value = li.dataset.index;
      reportForm.appendChild(hidden);
    });
  });

  // --- reset modal ---
  const resetBtn = document.querySelector("[data-reset]");
  if (resetBtn) resetBtn.addEventListener("click", () => openModal(resetModal));

  // --- leaderboard collapse ---
  const leaderboard = document.getElementById("leaderboard");
  const leaderToggle = document.querySelector("[data-leaderboard-toggle]");
  if (leaderboard && leaderToggle) {
    leaderToggle.addEventListener("click", () => {
      const collapsed = leaderboard.classList.toggle("collapsed");
      leaderToggle.textContent = collapsed ? "+" : "–";
    });
  }

  // --- edit-players modal ---
  const playersBtn = document.querySelector("[data-players-edit]");
  if (playersBtn) playersBtn.addEventListener("click", () => openModal(playersModal));

  function closeAll() { closeModal(reportModal); closeModal(resetModal); closeModal(playersModal); }

  // --- generic cancel / overlay-click / escape close ---
  document.querySelectorAll("[data-cancel]").forEach((b) =>
    b.addEventListener("click", closeAll)
  );
  document.querySelectorAll(".modal-overlay").forEach((ov) => {
    ov.addEventListener("click", (e) => { if (e.target === ov) closeModal(ov); });
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") closeAll();
  });
})();
