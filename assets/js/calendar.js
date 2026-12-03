// The calendar script of mklv-ui: the month buttons and the status of each
// day of the layout.CalendarMonth component. Load it with defer:
//
//   <script src="/static/mklv-ui/js/calendar.js?v=..." defer></script>
//
// - A button with data-mk-cal-month="<url>" fetches that URL. The answer is
//   the HTML of another month, and it takes the place of the calendar.
// - A site sets globalThis.mklvCalendar = { status(day) }. For each day
//   cell, status gets the day as YYYY-MM-DD and returns a word, such as
//   "won", "lost" or "playing", or "". The cell gets it in data-status, and
//   the CSS colors it. The site reads its own storage, such as
//   localStorage, in the hook.
// - globalThis.mklvCalendar.refresh() sets the status of the cells again,
//   such as after a game ends.
(() => {
  "use strict";

  const hooks = (globalThis.mklvCalendar = globalThis.mklvCalendar || {});

  const refresh = (scope = document) => {
    const status = hooks.status;
    if (typeof status !== "function") return;
    for (const cell of scope.querySelectorAll("[data-mk-day]")) {
      const s = status(cell.dataset.mkDay) || "";
      if (s) cell.dataset.status = s;
      else delete cell.dataset.status;
    }
  };
  hooks.refresh = refresh;

  document.addEventListener("click", async (e) => {
    const btn = e.target instanceof Element &&
      e.target.closest("[data-mk-cal-month]");
    if (!btn) return;
    e.preventDefault();
    const cal = btn.closest(".mk-calendar");
    if (!cal) return;
    btn.disabled = true;
    try {
      const r = await fetch(btn.dataset.mkCalMonth);
      if (!r.ok) throw new Error(r.statusText);
      const t = document.createElement("template");
      t.innerHTML = (await r.text()).trim();
      const next = t.content.querySelector(".mk-calendar");
      if (!next) throw new Error("no calendar");
      cal.replaceWith(next);
      refresh(next);
      next.querySelector("[data-mk-cal-month]")?.focus();
    } catch {
      btn.disabled = false;
    }
  });

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", () => refresh());
  } else {
    refresh();
  }
})();
