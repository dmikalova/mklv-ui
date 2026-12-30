// The card peek of mklv-ui: the card view of a trigger (the peek package)
// next to it on a hover, or in a dialog. Load it with defer, after ui.js,
// with peek.css:
//
//   <script src="/static/mklv-ui/js/peek.js?v=..." defer></script>
//
// - A trigger has data-mk-peek: "#<id>" of a <template> that holds the card
//   view (peek.Template), or the URL of an HTML fragment with it. The script
//   loads a URL once and keeps it. data-mk-peek-img is an image URL that
//   shows when the view does not load.
// - A mouse hover on a trigger (at once, with no delay), or a keyboard
//   focus on it, shows the peek next to the trigger. The peek stays inside
//   the screen and below the header, and never takes the pointer.
//   A scroll, Esc, or the pointer leaving hides it. The peek of a keyboard
//   focus stays when the browser scrolls the trigger into view.
// - A click on a trigger or a button with data-mk-peek-open opens the view
//   in a dialog. data-mk-peek-open="<source>" names another view.
// - On a touch screen, data-mk-peek-touch picks the gesture of a trigger:
//   "press" (the default) opens the dialog on a long press and leaves a tap
//   to the trigger, "tap" opens it on a tap, and "none" does nothing.
// - In the dialog, ← and → and a swipe step to the previous and the next
//   view of the group: the triggers in the closest [data-mk-peek-group], or
//   on the page. The steps go in the order of the screen, by row. A group
//   with data-mk-peek-group="document" steps in the document order: a
//   card list in columns goes down each column. On a narrow screen a bar
//   under the view has the step buttons and the place in the group. Esc,
//   the close button and a click on the scrim close the dialog.
// - The dialog is not modal. It covers the page below the bottom of the
//   header as it is on the screen, so the search stays usable. With no
//   header on the screen it covers the whole screen. A form submit closes it. The focus goes back to where it was, but not after a mouse
//   or touch click opened the dialog: no focus ring shows then.
// - "mklv:open" of ui.js (a dialog of the frame) hides the peek and closes
//   the dialog.
// - A trigger with data-mk-peek-link="<name>" puts the name in the URL
//   (?card=<name>) while its view is open, with replaceState, so a copy of
//   the URL opens the same view and a reload keeps it. The page opens the
//   view of the ?card= name when it loads.
// - globalThis.mklvPeek.open(source, trigger) opens the dialog from a site
//   script, and globalThis.mklvPeek.hide() hides the peek.
(() => {
  "use strict";

  const TRIGGER = "[data-mk-peek]";
  // LINK is the URL param of the open view of a trigger with a link name.
  const LINK = "card";
  // pressTime is the length of a long press in ms, and slop how far in px a
  // finger can move in it.
  const pressTime = 450;
  const slop = 10;

  const root = document.documentElement;
  const canHover = () => matchMedia("(hover: hover) and (pointer: fine)").matches;
  const source = (el) => el?.dataset.mkPeek || "";
  const visible = (el) => el.getClientRects().length > 0;
  // headerBottom is where the header ends on the screen now. A header that
  // is not sticky, or that scrolled away, leaves less or no space, so the
  // peek measures it and does not trust --mk-top.
  const headerBottom = () => {
    const h = document.getElementById("mk-header");
    if (!h || !visible(h)) return 0;
    return Math.max(0, h.getBoundingClientRect().bottom);
  };

  // ---- Loading ---------------------------------------------------------

  // fetched keeps the HTML of each URL, as a promise. A failed load is
  // tried again next time.
  const fetched = new Map();

  const fetchHTML = (url) => {
    if (!fetched.has(url)) {
      const p = fetch(url, { credentials: "omit" })
        .then((r) => (r.ok ? r.text() : null))
        .catch(() => null)
        .then((html) => {
          if (html === null) fetched.delete(url);
          return html;
        });
      fetched.set(url, p);
    }
    return fetched.get(url);
  };

  // cardOf returns the .mk-card of a template, an element or an HTML text,
  // as a new copy.
  const cardOf = (node) => node?.querySelector?.(".mk-card")?.cloneNode(true) || null;

  // fallback is a view with the data-mk-peek-img image only.
  const fallback = (el) => {
    const src = el?.dataset.mkPeekImg;
    if (!src) return null;
    const card = document.createElement("div");
    card.className = "mk-card mk-card-bare";
    const fig = document.createElement("figure");
    fig.className = "mk-card-image";
    const img = new Image(300, 420);
    img.src = src;
    img.alt = el.dataset.mkPeekTitle || el.getAttribute("aria-label") || "";
    fig.append(img);
    card.append(fig);
    return card;
  };

  // load resolves to a new copy of the card view of src, or the fallback
  // of el, or null.
  const load = async (src, el) => {
    let card = null;
    if (src.startsWith("#")) {
      const t = document.getElementById(src.slice(1));
      card = cardOf(t instanceof HTMLTemplateElement ? t.content : t);
    } else if (src) {
      const html = await fetchHTML(src);
      if (html !== null) {
        const t = document.createElement("template");
        t.innerHTML = html;
        card = cardOf(t.content);
      }
    }
    return card || fallback(el);
  };

  // ---- The peek --------------------------------------------------------

  let tip = null;
  // pending is the trigger whose peek shows or is about to, and token
  // tells an old load from the current one.
  let pending = null;
  let token = 0;
  // byFocus is true when a keyboard focus started the current peek.
  let byFocus = false;

  const tipEl = () => {
    if (!tip) {
      tip = document.createElement("div");
      tip.className = "mk-peek";
      tip.setAttribute("aria-hidden", "true");
      tip.hidden = true;
      document.body.append(tip);
    }
    return tip;
  };

  const hide = () => {
    token++;
    pending = null;
    byFocus = false;
    if (tip) {
      tip.hidden = true;
      tip.replaceChildren();
    }
  };

  // place puts the peek next to the trigger: at its right, or at its left,
  // or else under or over it. It stays inside the screen and below the
  // header.
  const place = (el) => {
    const t = tipEl();
    const r = el.getBoundingClientRect();
    const w = t.offsetWidth;
    const h = t.offsetHeight;
    const gap = 12;
    const edge = 8;
    const top = headerBottom() + edge;
    const clamp = (v, lo, hi) => Math.max(lo, Math.min(v, hi));
    let x;
    let y;
    if (r.right + gap + w <= innerWidth - edge) {
      x = r.right + gap;
    } else if (r.left - gap - w >= edge) {
      x = r.left - gap - w;
    }
    if (x !== undefined) {
      y = clamp(r.top + r.height / 2 - h / 2, top, innerHeight - h - edge);
    } else {
      x = clamp(r.left + r.width / 2 - w / 2, edge, innerWidth - w - edge);
      y = r.bottom + gap + h <= innerHeight - edge ? r.bottom + gap : r.top - gap - h;
      y = clamp(y, top, innerHeight - h - edge);
    }
    t.style.left = `${Math.max(edge, x)}px`;
    t.style.top = `${Math.max(top, y)}px`;
  };

  // put shows card in the peek next to el, if the hover is still current.
  const put = (el, card, mine) => {
    if (mine !== token || !card || !el.isConnected || dialogOpen()) return;
    const t = tipEl();
    t.replaceChildren(card);
    t.classList.toggle("mk-peek-bare", !card.querySelector(".mk-card-info"));
    t.hidden = false;
    place(el);
    // The image can change the size when it loads.
    card.querySelector("img")?.addEventListener(
      "load",
      () => {
        if (mine === token) place(el);
      },
      { once: true },
    );
  };

  // show loads the view of el. A slow URL shows the data-mk-peek-img image
  // first.
  const show = async (el) => {
    const mine = token;
    const src = source(el);
    const slow = src.startsWith("#")
      ? 0
      : setTimeout(() => put(el, fallback(el), mine), 250);
    const card = await load(src, el);
    clearTimeout(slow);
    put(el, card, mine);
  };

  // intend shows the peek of a trigger at once: a delay slows down a user
  // who browses the cards.
  const intend = (el) => {
    // A site turns the hover peek off with data-mk-peek-hover="off" on the
    // root. A click or a tap still opens the dialog.
    if (document.documentElement.dataset.mkPeekHover === "off") return;
    if (el === pending) return;
    hide();
    pending = el;
    const src = source(el);
    if (src && !src.startsWith("#")) fetchHTML(src);
    show(el);
  };

  document.addEventListener("pointerover", (e) => {
    if (e.pointerType !== "mouse" || !canHover()) return;
    const el = e.target.closest?.(TRIGGER);
    if (el) intend(el);
    else if (pending) hide();
  });

  document.addEventListener("pointerout", (e) => {
    if (e.pointerType !== "mouse") return;
    const el = e.target.closest?.(TRIGGER);
    if (el && el === pending && !el.contains(e.relatedTarget)) hide();
  });

  // A keyboard focus shows the peek. A focus that the dialog gives back
  // when it closes does not.
  let restoring = false;
  document.addEventListener("focusin", (e) => {
    const el = e.target.closest?.(TRIGGER);
    if (!el || restoring || dialogOpen()) return;
    if (e.target.matches(":focus-visible")) {
      intend(el);
      byFocus = true;
    }
  });
  document.addEventListener("focusout", (e) => {
    if (e.target.closest?.(TRIGGER) === pending) hide();
  });

  // A scroll hides the peek. A keyboard focus on a trigger off the screen
  // scrolls the trigger into view: that peek stays and moves with it.
  addEventListener(
    "scroll",
    () => {
      if (byFocus && pending?.contains(document.activeElement)) {
        if (tip && !tip.hidden) place(pending);
        return;
      }
      hide();
    },
    { passive: true, capture: true },
  );

  // ---- The dialog ------------------------------------------------------

  let dlg = null;
  // opener is the trigger of the open view, and openSrc its source.
  let opener = null;
  let openSrc = "";
  // byPointer is true when a mouse or touch click opened the dialog.
  let byPointer = false;

  const dialogOpen = () => Boolean(dlg?.open);

  const navButton = (cls, label, path) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = `mk-peek-step ${cls}`;
    b.setAttribute("aria-label", label);
    b.title = label;
    b.innerHTML =
      '<svg viewBox="0 0 24 24" width="20" height="20" aria-hidden="true" fill="none" ' +
      `stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="${path}"/></svg>`;
    return b;
  };

  // fitTop starts the dialog where the header ends, so it covers the whole
  // screen when no header shows.
  const fitTop = () => {
    dlg?.style.setProperty("--mk-peek-top", `${headerBottom()}px`);
  };
  addEventListener("resize", () => {
    if (dlg?.open) fitTop();
  });
  addEventListener("scroll", () => {
    if (dlg?.open) fitTop();
  }, { passive: true });

  const dialog = () => {
    if (dlg) return dlg;
    dlg = document.createElement("dialog");
    dlg.className = "mk-peek-dialog";
    // The dialog is the scrim, and not modal: the header stays usable.
    // aria-modal keeps the scroll lock of ui.js on the page under it.
    dlg.setAttribute("aria-modal", "true");
    const box = document.createElement("div");
    box.className = "mk-peek-box";
    const body = document.createElement("div");
    body.className = "mk-peek-body";
    const prev = navButton("mk-peek-prev", "Previous", "M15 6l-6 6 6 6");
    const next = navButton("mk-peek-next", "Next", "M9 6l6 6-6 6");
    prev.addEventListener("click", () => step(-1));
    next.addEventListener("click", () => step(1));
    const count = document.createElement("span");
    count.className = "mk-peek-count";
    const bar = document.createElement("div");
    bar.className = "mk-peek-bar";
    bar.append(prev, count, next);
    box.append(body, bar);
    dlg.append(box);

    // A click on the scrim, outside of the box, closes the dialog.
    dlg.addEventListener("click", (e) => {
      if (e.target === dlg) dlg.close();
    });
    dlg.addEventListener("keydown", (e) => {
      if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) return;
      const d = { ArrowLeft: -1, ArrowRight: 1 }[e.key];
      if (d && step(d)) e.preventDefault();
    });
    let touch = null;
    dlg.addEventListener(
      "touchstart",
      (e) => {
        touch = e.touches.length === 1 ? { x: e.touches[0].clientX, y: e.touches[0].clientY } : null;
      },
      { passive: true },
    );
    dlg.addEventListener("touchend", (e) => {
      if (!touch || e.changedTouches.length !== 1) return;
      const dx = e.changedTouches[0].clientX - touch.x;
      const dy = e.changedTouches[0].clientY - touch.y;
      touch = null;
      // A pinch-zoomed page pans instead.
      if ((visualViewport?.scale ?? 1) > 1.01) return;
      if (Math.abs(dx) > 60 && Math.abs(dx) > 2 * Math.abs(dy)) step(dx < 0 ? 1 : -1);
    });
    dlg.addEventListener("close", () => {
      // The close event comes later than close(). A view that opened in
      // between stays.
      if (dlg.open) return;
      setLink("");
      body.replaceChildren();
      opener = null;
      openSrc = "";
      restoring = true;
      setTimeout(() => (restoring = false), 0);
      // The dialog gives the focus back to the trigger. After a click,
      // that focus would show a focus ring that the user did not ask for.
      if (byPointer && document.activeElement?.closest?.(TRIGGER)) document.activeElement.blur();
      byPointer = false;
    });
    document.body.append(dlg);
    return dlg;
  };

  // group returns the views of the group of el, one trigger for each
  // source, in the order of the screen: by row, then from the left. A grid
  // that CSS orders (order, a shuffle) steps as it looks. A "document"
  // group keeps the document order.
  const group = (el) => {
    const box = el?.isConnected ? el.closest("[data-mk-peek-group]") || document : null;
    if (!box) return [];
    const at = (t) => {
      const r = t.getBoundingClientRect();
      return { t, top: Math.round(r.top + scrollY), mid: r.top + r.height / 2, left: r.left };
    };
    const items = [...box.querySelectorAll(TRIGGER)].filter((t) => source(t) && visible(t)).map(at);
    // Two triggers are on one row when their middles are less than 8 px apart.
    if (box === document || box.dataset.mkPeekGroup !== "document") {
      items.sort((a, b) =>
        Math.abs(a.mid - b.mid) < 8 ? a.left - b.left : a.top - b.top || a.left - b.left,
      );
    }
    const seen = new Set();
    return items
      .map((i) => i.t)
      .filter((t) => {
        const s = source(t);
        if (seen.has(s)) return false;
        seen.add(s);
        return true;
      });
  };

  // live returns a trigger of src on the page. A patch of the page can
  // replace the opener.
  const live = (el, src) => {
    if (el?.isConnected) return el;
    return [...document.querySelectorAll(TRIGGER)].find((t) => source(t) === src) || null;
  };

  const updateSteps = () => {
    const list = group(live(opener, openSrc));
    const i = list.findIndex((t) => source(t) === openSrc);
    dlg.querySelector(".mk-peek-prev").hidden = i <= 0;
    dlg.querySelector(".mk-peek-next").hidden = i < 0 || i >= list.length - 1;
    dlg.querySelector(".mk-peek-bar").hidden = i < 0 || list.length < 2;
    dlg.querySelector(".mk-peek-count").textContent = i < 0 ? "" : `${i + 1} / ${list.length}`;
  };

  // step opens the view d places away in the group. It returns false when
  // there is none.
  const step = (d) => {
    const el = live(opener, openSrc);
    const list = group(el);
    const i = list.findIndex((t) => source(t) === openSrc);
    const to = i >= 0 ? list[i + d] : null;
    if (!to) return false;
    open(source(to), to);
    return true;
  };

  // setLink puts the link name of the open view in the URL, or takes it
  // out. It keeps the other params and the history.
  const setLink = (name) => {
    const u = new URL(location.href);
    if ((u.searchParams.get(LINK) || "") === name) return;
    if (name) u.searchParams.set(LINK, name);
    else u.searchParams.delete(LINK);
    history.replaceState(history.state, "", u);
  };

  // openLinked opens the view that the URL names, once the page loads.
  const openLinked = () => {
    const name = new URL(location.href).searchParams.get(LINK);
    if (!name) return;
    const el = [...document.querySelectorAll(TRIGGER)].find((t) => t.dataset.mkPeekLink === name);
    if (el) open(source(el), el);
  };

  const open = async (src, el) => {
    hide();
    const card = await load(src, el);
    if (!card) return;
    const d = dialog();
    if (!card.querySelector(".mk-card-close")) {
      const info = card.querySelector(".mk-card-info") || card;
      const close = document.createElement("button");
      close.type = "button";
      close.className = "mk-card-close";
      close.setAttribute("data-mk-close", "");
      close.setAttribute("aria-label", "Close");
      close.title = "Close (Esc)";
      close.innerHTML =
        '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" ' +
        'stroke="currentColor" stroke-width="2.6" stroke-linecap="round"><path d="M6 6l12 12M18 6L6 18"/></svg>';
      info.prepend(close);
    }
    const title = card.querySelector(".mk-card-title")?.textContent?.trim();
    d.setAttribute("aria-label", title || el?.dataset.mkPeekTitle || "Details");
    d.querySelector(".mk-peek-body").replaceChildren(card);
    opener = el || null;
    openSrc = src;
    setLink(el?.dataset.mkPeekLink || "");
    updateSteps();
    fitTop();
    if (!d.open) d.show();
    card.querySelector(".mk-card-close")?.focus({ preventScroll: true });
  };

  // ---- Clicks and presses ----------------------------------------------

  const gesture = (el) => el.dataset.mkPeekTouch || "press";

  // suppress swallows the click that ends a long press, wherever it lands:
  // the dialog can open under the finger.
  let suppress = false;
  let pressTimer = 0;
  let pressAt = null;

  const cancelPress = () => {
    clearTimeout(pressTimer);
    pressTimer = 0;
  };

  document.addEventListener("pointerdown", (e) => {
    if (e.pointerType === "mouse") return;
    const el = e.target.closest?.(TRIGGER);
    if (!el || gesture(el) !== "press") return;
    cancelPress();
    pressAt = { x: e.clientX, y: e.clientY };
    pressTimer = setTimeout(() => {
      pressTimer = 0;
      suppress = true;
      open(source(el), el);
    }, pressTime);
  });
  document.addEventListener("pointermove", (e) => {
    if (pressTimer && pressAt && Math.hypot(e.clientX - pressAt.x, e.clientY - pressAt.y) > slop) {
      cancelPress();
    }
  });
  // The click of a long press comes right after its pointerup, if at all.
  const endPress = () => {
    cancelPress();
    if (suppress) setTimeout(() => (suppress = false), 100);
  };
  document.addEventListener("pointerup", endPress);
  document.addEventListener("pointercancel", endPress);

  // A long press opens no context menu on a trigger, nor on the image of
  // the dialog, on a touch screen.
  document.addEventListener("contextmenu", (e) => {
    if (canHover()) return;
    const el = e.target.closest?.(TRIGGER);
    if ((el && gesture(el) === "press") || e.target.closest?.(".mk-peek-dialog .mk-card-image")) {
      e.preventDefault();
    }
  });

  // The capture phase runs before the click handlers of the page, such as
  // Datastar's.
  document.addEventListener(
    "click",
    (e) => {
      if (suppress) {
        suppress = false;
        e.preventDefault();
        e.stopImmediatePropagation();
        return;
      }
      const t = e.target;
      if (!(t instanceof Element) || t.closest(".mk-peek-dialog")) return;
      const btn = t.closest("[data-mk-peek-open]");
      if (btn) {
        e.preventDefault();
        byPointer = e.detail > 0;
        const el = btn.closest(TRIGGER) || btn;
        open(btn.dataset.mkPeekOpen || source(el), el);
        return;
      }
      const el = t.closest(TRIGGER);
      if (el && !canHover() && gesture(el) === "tap") {
        e.preventDefault();
        e.stopImmediatePropagation();
        byPointer = true;
        open(source(el), el);
      }
    },
    true,
  );

  // Esc hides the peek, and closes the dialog. A dialog that is not modal
  // does not close on Esc by itself. Esc in a field of the page, such as
  // the search, is the field's.
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && dialogOpen() && !e.defaultPrevented) {
      const t = e.target;
      const field = t instanceof Element && t.closest("input, textarea, select");
      if (!field || t.closest(".mk-peek-dialog")) {
        dlg.close();
        return;
      }
    }
    if (e.key === "Escape" && pending && !dialogOpen()) hide();
  });

  // A dialog of the frame opens over the page.
  document.addEventListener("submit", () => {
    if (dialogOpen()) dlg.close();
  });
  document.addEventListener("mklv:open", () => {
    hide();
    if (dialogOpen()) dlg.close();
  });

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", openLinked, { once: true });
  } else {
    openLinked();
  }

  globalThis.mklvPeek = {
    open: (src, el) => open(src, el),
    hide,
  };
})();
