// The filter sidebar of the facets package: the order of the values, the
// long press that excludes a value, and the Space key of a value. The site
// runs the action of a click with Datastar, and mkfacets.term(el, evt)
// gives it the term of the value.
(() => {
  // A long press excludes the value as soon as it is long enough: it
  // clicks the value with pressed set, so the site's click action takes
  // the minus. A phone often sends no click after a long press (iOS shows
  // its link menu, Android cancels the touch), so the press cannot wait
  // for one. The real click that can follow the release is dropped.
  // A site can mark more buttons with data-mk-exclude, such as the
  // filters of a card view.
  let pressed = null;
  let pressTimer = 0;
  let swallow = null;
  let swallowTimer = 0;
  const longPress = 500;
  const pressable = ".mk-facets a[data-term], [data-mk-exclude]";

  document.addEventListener("pointerdown", (e) => {
    const b = e.target.closest?.(pressable);
    clearTimeout(pressTimer);
    pressed = null;
    if (!b || !e.isPrimary || e.button !== 0) return;
    pressTimer = setTimeout(() => {
      pressed = b;
      b.click();
      pressed = null;
      swallow = b;
      clearTimeout(swallowTimer);
      swallowTimer = setTimeout(() => {
        swallow = null;
      }, 1000);
    }, longPress);
  });
  for (const t of ["pointerup", "pointercancel", "pointermove"]) {
    document.addEventListener(t, (e) => {
      if (t !== "pointermove" || Math.abs(e.movementX) + Math.abs(e.movementY) > 4) {
        clearTimeout(pressTimer);
      }
    });
  }
  // The click of the release after a long press would add the value
  // again, so it does nothing.
  document.addEventListener(
    "click",
    (e) => {
      if (!swallow || !e.isTrusted || !swallow.contains(e.target)) return;
      swallow = null;
      e.preventDefault();
      e.stopImmediatePropagation();
    },
    true,
  );
  // A long press opens no context menu on a value.
  document.addEventListener("contextmenu", (e) => {
    if (e.target.closest?.(pressable)) e.preventDefault();
  });

  // A value is a link with role="button". Enter follows a link. Space
  // presses a button, so Space clicks it too.
  document.addEventListener("keydown", (e) => {
    if (e.defaultPrevented || e.key !== " " || e.repeat) return;
    if (e.metaKey || e.ctrlKey || e.altKey) return;
    const a = e.target.closest?.('.mk-facets a[role="button"]');
    if (!a) return;
    e.preventDefault();
    a.click();
  });

  globalThis.mkfacets = {
    // term returns the term of a value, with a minus before it for an
    // Alt-click or a long press.
    term(el, evt) {
      const exclude = Boolean(evt?.altKey) || pressed === el;
      pressed = null;
      return (exclude ? "-" : "") + (el.dataset.term || "");
    },
    // excluding reports whether a click on el excludes, and forgets the
    // long press, for a site that builds its own URL.
    excluding(el, evt) {
      const exclude = Boolean(evt?.altKey) || pressed === el;
      pressed = null;
      return exclude;
    },
  };

  // ---- The order of the values -----------------------------------------

  // A click on a section heading changes the order of its values: by
  // name, by name backward, by count, by count backward, and the server
  // order ("natural") for the sections that have one. The browser keeps
  // the choice for each section, under the key in data-mk-facets. The
  // query does not hold it, because it does not change the results.
  const modes = ["alpha", "ralpha", "count", "rcount"];
  const names = {
    natural: "in the default order",
    alpha: "A to Z",
    ralpha: "Z to A",
    count: "most first",
    rcount: "fewest first",
  };
  const storeOf = (sec) => sec.closest("[data-mk-facets]")?.dataset.mkFacets || "mkfacets.order";
  const load = (key) => {
    try {
      return JSON.parse(localStorage.getItem(key) || "{}") || {};
    } catch {
      return {};
    }
  };
  const save = (key, m) => {
    try {
      localStorage.setItem(key, JSON.stringify(m));
    } catch {
      // Storage can be off. The order then lasts for this page only.
    }
  };
  const cache = {};
  const ordersOf = (key) => (cache[key] ??= load(key));

  const modesOf = (sec) => (sec.dataset.sort === "natural" ? ["natural", ...modes] : modes);
  const modeOf = (sec) => {
    const m = ordersOf(storeOf(sec))[sec.dataset.facet];
    return modesOf(sec).includes(m) ? m : sec.dataset.sort || "count";
  };

  const byMode = {
    natural: (a, b) => a.o - b.o,
    alpha: (a, b) => a.label.localeCompare(b.label, undefined, { numeric: true }) || a.o - b.o,
    ralpha: (a, b) => b.label.localeCompare(a.label, undefined, { numeric: true }) || a.o - b.o,
    count: (a, b) => b.n - a.n || a.o - b.o,
    rcount: (a, b) => a.n - b.n || a.o - b.o,
  };

  // sortSection puts the values of one section in its order. A long
  // section keeps as many values in view as before, and the rest in its
  // "more" list. It moves nothing if the order is right, so the observer
  // does not loop.
  const sortSection = (sec) => {
    const mode = modeOf(sec);
    const btn = sec.querySelector(".mk-facet-sort");
    if (btn && btn.dataset.mode !== mode) {
      btn.dataset.mode = mode;
      const title = sec.querySelector("h2")?.textContent.trim() || sec.dataset.facet;
      btn.setAttribute("aria-label", `${title}, sorted ${names[mode]}. Change the order`);
      btn.title = `Sorted ${names[mode]}. Click to change the order`;
    }
    const lists = [...sec.querySelectorAll("ul.mk-facet-values")];
    const items = lists
      .flatMap((ul) => [...ul.children])
      .map((li) => ({
        li,
        o: Number(li.dataset.o),
        n: Number(li.dataset.n),
        last: li.hasAttribute("data-last") ? 1 : 0,
        label: li.querySelector(".mk-facet-label")?.textContent.trim() || "",
      }));
    // A value with data-last, such as "(no artist)", stays at the end.
    const sorted = [...items]
      .sort((a, b) => a.last - b.last || byMode[mode](a, b))
      .map((x) => x.li);
    if (sorted.every((li, i) => li === items[i].li)) return;
    let at = 0;
    for (const ul of lists) {
      const n = ul.children.length;
      ul.append(...sorted.slice(at, at + n));
      at += n;
    }
  };
  const sortAll = () => {
    for (const sec of document.querySelectorAll(".mk-facet[data-sort]")) sortSection(sec);
  };

  document.addEventListener("click", (e) => {
    const btn = e.target.closest?.(".mk-facet-sort");
    if (!btn) return;
    const sec = btn.closest(".mk-facet");
    const key = storeOf(sec);
    const all = modesOf(sec);
    const next = all[(all.indexOf(modeOf(sec)) + 1) % all.length];
    const orders = { ...ordersOf(key), [sec.dataset.facet]: next };
    if (next === sec.dataset.sort) delete orders[sec.dataset.facet];
    cache[key] = orders;
    save(key, orders);
    sortSection(sec);
  });

  // ---- The phone button ------------------------------------------------

  // On a phone the sidebar is closed under its "Filters" button. The page
  // keeps the state, because a new query replaces the sidebar.
  let open = false;
  const showOpen = () => {
    for (const aside of document.querySelectorAll(".mk-facets")) {
      if (aside.classList.contains("mk-facets-open") !== open) {
        aside.classList.toggle("mk-facets-open", open);
      }
      const btn = aside.querySelector(".mk-facets-toggle");
      if (btn && btn.getAttribute("aria-expanded") !== String(open)) {
        btn.setAttribute("aria-expanded", String(open));
      }
    }
  };
  document.addEventListener("click", (e) => {
    if (!e.target.closest?.(".mk-facets-toggle")) return;
    open = !open;
    showOpen();
  });

  // The server sends the sections in their default order, and a new
  // query replaces them, so the order and the open state are set again
  // after each change.
  let queued = false;
  const queue = () => {
    if (queued) return;
    queued = true;
    requestAnimationFrame(() => {
      queued = false;
      sortAll();
      showOpen();
    });
  };
  const start = () => {
    sortAll();
    new MutationObserver(queue).observe(document.body, { childList: true, subtree: true });
  };
  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
})();
