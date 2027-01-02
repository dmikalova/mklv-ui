// The page frame script of mklv-ui: the header, the menu, the dialogs, the
// theme dialog and the standard keys. Load it with defer, after the theme
// script:
//
//   <script src="/static/mklv-ui/js/ui.js?v=..." defer></script>
//
// - An element with data-mk-open="<dialog id>" opens that dialog. An element
//   with data-mk-close closes its dialog. A click on the backdrop closes a
//   dialog too.
// - A dialog with a [data-mk-src] element loads that URL into it on the
//   first open.
// - The theme dialog applies a theme on a click on a tile and stays open.
//   Its radio buttons set the mode. Both use globalThis.mklvTheme.
// - The language dialog keeps the language in its cookie and loads the
//   page again.
// - The keys: / goes to the [data-mk-search] field, ? opens the help, r
//   clicks [data-mk-random], t opens the theme dialog, ← and → follow the
//   previous and the next link of the date navigation, and Esc closes the
//   menu or leaves a field. The keys do nothing while the reader types in a
//   field or a dialog is open. A site can set its own function for a key in
//   globalThis.mklvUI.keys, such as keys.r.
// - A [data-mk-focus] search field gets the focus when the page loads, on a
//   screen with a mouse. A phone would open its keyboard, so it does not.
// - The clear button of the search field ([data-mk-qclear]) shows while
//   the field has text. A click empties the field and sends "input".
// - The script sets --mk-top on the html element to the header height.
// - An open dialog keeps its id in the URL (?dialog=<id>), so a reload opens
//   it again. A site script that changes the URL with history.replaceState
//   or pushState keeps the parameter too.
// - Before a dialog opens, the script sends the event "mklv:open" on the
//   document, with the dialog id in detail.id.
// - A dialog with data-mk-beside opens beside the page, not as a modal: it
//   shows under the header, and the header stays in use. Esc or a click
//   outside the dialog and the header closes it. A dialog beside the page
//   that is open in the HTML gets the scrim and the lock when the script
//   starts.
// - While a modal is open, the page under it does not scroll. A modal is a
//   dialog of showModal, an open dialog with data-mk-beside, or an element
//   with aria-modal="true" that shows (an open popover, or a visible
//   element). The script then sets the class mk-locked on the html element.
//   On a touch screen it also stops a drag that does not scroll an element.
// - globalThis.mklvUI.toast(message, { kind, ms }) shows a toast at the
//   bottom of the page. The message is a string or a node. The kind is
//   "info" (the default) or "error". An info toast closes after ms (5000
//   by default). An error toast stays until the reader closes it, or until
//   ms if the call gives it. The call returns a function that closes the
//   toast. Screen readers announce an info toast politely and an error
//   toast at once.
// - A form with data-mk-confirm="<question>" asks in the page before it
//   sends: the first submit puts the question, Confirm and Cancel in the
//   place of the button. It runs before the other submit listeners. A
//   submit button with data-mk-confirm asks only when it sends the form,
//   so a form can have one button that asks and others that do not.
// - A form with data-mk-busy="<text>" shows that it sends: the button gets
//   a spinner and the text, and a second submit does nothing.
// - A button with data-mk-reveal="<id>" shows or hides that element, such
//   as a form. The button hides while the element shows, except in a
//   [data-mk-reveal-group] row: there it stays pressed, and opening one
//   element closes the others of the row.
// - An element with data-mk-toast="<text>" shows the text as a toast when
//   the page loads, then goes away: a done message of the server.
// - A button with data-mk-copy="<id>" copies the value or the text of that
//   element, and data-mk-copy-text="<text>" copies the text. A toast says
//   that it copied.
// - A link with data-mk-href="<base64 URL>" (package lazylink) gets its href
//   when the reader points at it, focuses it or presses it. A click with
//   Cmd, Ctrl or Shift on it, or on a filter, opens it as the browser does.
// - A switch input with data-mk-depends="<id>" sets disabled on that element
//   (a fieldset.mk-nested) while the switch is off, and when the page loads.
//   A disabled fieldset locks its inputs for the keyboard and for screen
//   readers. On an element without disabled it sets inert.
(() => {
  "use strict";

  const $ = (id) => document.getElementById(id);
  const root = document.documentElement;

  const typing = (el) =>
    el instanceof HTMLInputElement ||
    el instanceof HTMLTextAreaElement ||
    el instanceof HTMLSelectElement ||
    (el instanceof HTMLElement && el.isContentEditable);

  // ---- The menu ---------------------------------------------------------

  const menu = () => $("mk-menu");
  const menuOpen = () => {
    const m = menu();
    if (!m) return false;
    try {
      return m.matches(":popover-open");
    } catch {
      return m.classList.contains("mk-open");
    }
  };
  const closeMenu = () => {
    const m = menu();
    if (!m || !menuOpen()) return;
    if (m.hidePopover) m.hidePopover();
    else m.classList.remove("mk-open");
  };
  const syncMenuButton = () => {
    $("mk-menu-button")?.setAttribute("aria-expanded", String(menuOpen()));
  };
  menu()?.addEventListener("toggle", syncMenuButton);

  // A browser without the popover attribute gets a class instead.
  const hasPopover = typeof HTMLElement.prototype.showPopover === "function";

  // ---- The dialogs ------------------------------------------------------

  const loaded = new Set();
  const load = async (d) => {
    for (const el of d.querySelectorAll("[data-mk-src]")) {
      const src = el.dataset.mkSrc;
      if (loaded.has(src)) continue;
      try {
        const r = await fetch(src);
        if (!r.ok) throw new Error(r.statusText);
        el.innerHTML = await r.text();
        loaded.add(src);
      } catch {
        el.textContent = "The help did not load. Try again later.";
      }
    }
  };

  const beside = (d) => d.dataset.mkBeside !== undefined;

  // ---- The open dialog in the URL ------------------------------------------

  // The open dialog is in the URL, so a reload opens it again. The history
  // methods add it to each URL that a site script sets.
  const dialogParam = "dialog";
  let openDialog = new URL(location.href).searchParams.get(dialogParam) || "";
  const withDialog = (url) => {
    const u = new URL(url, location.href);
    if (u.origin !== location.origin) return url;
    if (openDialog) u.searchParams.set(dialogParam, openDialog);
    else u.searchParams.delete(dialogParam);
    return u.pathname + u.search + u.hash;
  };
  for (const m of ["pushState", "replaceState"]) {
    const orig = history[m].bind(history);
    history[m] = (state, title, url) => orig(state, title, withDialog(url ?? location.href));
  }
  const keepDialog = (id) => {
    openDialog = id;
    history.replaceState(history.state, "");
  };
  document.addEventListener(
    "close",
    (e) => {
      if (e.target instanceof HTMLDialogElement && e.target.id === openDialog) keepDialog("");
    },
    true,
  );

  const open = (id) => {
    const d = $(id);
    if (!(d instanceof HTMLDialogElement)) return false;
    closeMenu();
    // The button of a dialog beside the page closes it again.
    if (d.open && beside(d)) {
      d.close();
      return true;
    }
    for (const other of document.querySelectorAll("dialog[open]")) {
      if (other !== d) other.close();
    }
    document.dispatchEvent(new CustomEvent("mklv:open", { detail: { id } }));
    if (!d.open) {
      if (beside(d)) d.show();
      else d.showModal();
    }
    syncLock();
    load(d);
    keepDialog(id);
    if (id === "mk-theme") syncTheme();
    if (id === "mk-feedback") {
      const status = $("feedback-status");
      if (status) status.textContent = "";
      $("feedback-text")?.focus();
    }
    return true;
  };

  const close = (id) => {
    const d = $(id);
    if (d instanceof HTMLDialogElement && d.open) d.close();
  };

  // anyDialog reports a dialog that takes the keys. A dialog beside the
  // page leaves the keys to the page.
  const anyDialog = () => document.querySelector("dialog:modal") !== null;

  const besideOpen = () => document.querySelector("dialog[open][data-mk-beside]");

  // ---- The scroll lock --------------------------------------------------

  const visible = (el) =>
    el.checkVisibility ? el.checkVisibility() : el.getClientRects().length > 0;

  const modalUp = () => {
    if (document.querySelector("dialog:modal") || besideOpen()) return true;
    for (const el of document.querySelectorAll('[aria-modal="true"]')) {
      // An open dialog with aria-modal is modal for the reader, also when
      // it is shown without showModal, as the card view is.
      if (el instanceof HTMLDialogElement) {
        if (el.open) return true;
        continue;
      }
      if (el.hasAttribute("popover")) {
        if (el.matches(":popover-open")) return true;
      } else if (visible(el)) {
        return true;
      }
    }
    return false;
  };

  function syncLock() {
    root.classList.toggle("mk-zoomed", (globalThis.visualViewport?.scale ?? 1) > 1.01);
    const lock = modalUp();
    if (lock && !root.classList.contains("mk-locked")) {
      // Keep the space of a scroll bar that the lock hides, so the page
      // does not move sideways. Measure before the lock hides it.
      root.classList.toggle("mk-gutter", innerWidth > root.clientWidth);
    } else if (!lock) {
      root.classList.remove("mk-gutter");
    }
    root.classList.toggle("mk-locked", lock);
    root.classList.toggle("mk-beside", besideOpen() !== null);
  }

  // A change of the page can show or hide a modal, such as the card view of
  // a site. The check runs at most one time in a frame.
  let lockFrame = 0;
  const queueLock = () => {
    if (lockFrame) return;
    lockFrame = requestAnimationFrame(() => {
      lockFrame = 0;
      syncLock();
    });
  };
  new MutationObserver(queueLock).observe(document.body, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ["open", "hidden", "style", "class", "aria-modal"],
  });
  // The toggle event of a popover and the close event of a dialog do not
  // bubble.
  document.addEventListener("toggle", queueLock, true);
  document.addEventListener("close", queueLock, true);
  globalThis.visualViewport?.addEventListener("resize", queueLock);

  // scrolls reports whether an element from el up to the page scrolls by
  // the drag dx, dy. Then the drag moves that element, not the page.
  const scrolls = (el, dx, dy) => {
    const down = Math.abs(dy) >= Math.abs(dx);
    for (let n = el; n && n !== document.body && n !== root; n = n.parentElement) {
      const s = getComputedStyle(n);
      if (down) {
        if (!/auto|scroll/.test(s.overflowY)) continue;
        if (dy > 0 && n.scrollTop > 0) return true;
        if (dy < 0 && n.scrollTop + n.clientHeight < n.scrollHeight - 1) {
          return true;
        }
      } else {
        if (!/auto|scroll/.test(s.overflowX)) continue;
        if (dx > 0 && n.scrollLeft > 0) return true;
        if (dx < 0 && n.scrollLeft + n.clientWidth < n.scrollWidth - 1) {
          return true;
        }
      }
    }
    return false;
  };

  // On a touch screen, overflow: hidden on the page does not stop every
  // drag in every browser, and on a pinch-zoomed page it can stop the pan,
  // so the CSS does not set it there (mk-zoomed). So here a drag of one
  // finger that scrolls no element also stops. A pinch, and the pan of a
  // pinch-zoomed page, stay free.
  let touchX = 0;
  let touchY = 0;
  document.addEventListener("touchstart", (e) => {
    if (e.touches.length !== 1) return;
    touchX = e.touches[0].clientX;
    touchY = e.touches[0].clientY;
  }, { passive: true });
  document.addEventListener("touchmove", (e) => {
    if (!root.classList.contains("mk-locked") || e.touches.length !== 1) return;
    if ((globalThis.visualViewport?.scale ?? 1) > 1.01) return;
    const t = e.touches[0];
    const dx = t.clientX - touchX;
    const dy = t.clientY - touchY;
    touchX = t.clientX;
    touchY = t.clientY;
    if (e.target instanceof Element && scrolls(e.target, dx, dy)) return;
    if (e.cancelable) e.preventDefault();
  }, { passive: false });

  // ---- The theme dialog -------------------------------------------------

  const syncTheme = () => {
    const t = globalThis.mklvTheme;
    if (!t) return;
    const name = t.get();
    const mode = root.dataset.mode;
    for (const tile of document.querySelectorAll("[data-mk-tile]")) {
      tile.dataset.mode = mode;
      tile.setAttribute("aria-pressed", String(tile.dataset.mkTile === name));
    }
    for (const r of document.querySelectorAll("input[data-mk-mode]")) {
      r.checked = r.value === t.getMode();
    }
  };
  document.addEventListener("mklv:theme", syncTheme);

  // theme-color follows the surface of the theme, for the browser bar.
  const syncColor = () => {
    const c = getComputedStyle(root).getPropertyValue("--surface").trim();
    if (!c) return;
    for (const m of document.querySelectorAll('meta[name="theme-color"]')) {
      m.content = c;
    }
  };
  document.addEventListener("mklv:theme", syncColor);

  // ---- The install item -------------------------------------------------

  // The Install app item installs the app of the family (see the pwa
  // package). It hides in the installed app. It works in three ways:
  // - With navigator.install (Chromium on a desktop) it installs from any
  //   site.
  // - On the root site, a browser that sends beforeinstallprompt (Chrome on
  //   a phone) shows the install prompt on a tap on the item.
  // - On another site the item is a link to the root site with ?install=1.
  //   There the page opens the menu with the item, because a prompt needs a
  //   tap. A browser that cannot prompt gets a toast with the way to
  //   install by hand.
  const installItem = document.querySelector("[data-mk-install]");
  if (installItem) {
    // The installed app has no browser bar. A page in the minimal-ui mode
    // still has one, such as a site that a phone added to the home screen
    // without a manifest, so it keeps the item: it is the way to the app.
    const installed = ["standalone", "fullscreen", "window-controls-overlay"]
      .some((m) => matchMedia(`(display-mode: ${m})`).matches) ||
      navigator.standalone === true;
    if (installed) {
      installItem.hidden = true;
    } else {
      const root = "root" in installItem.dataset;
      const direct = "install" in navigator;
      let asked = root && new URLSearchParams(location.search).get("install") === "1";
      let deferred = null;

      const notify = (text, ms) => globalThis.mklvUI?.toast?.(text, { ms });
      const clean = () => {
        const u = new URL(location.href);
        u.searchParams.delete("install");
        history.replaceState(history.state, "", u.pathname + u.search + u.hash);
      };
      // offer opens the menu at the item. The reader taps it, and that tap
      // may start the prompt.
      const offer = () => {
        if (!asked) return;
        asked = false;
        clean();
        installItem.hidden = false;
        // Mark the item in the theme, until the menu closes or it is tapped.
        installItem.classList.add("mk-hint");
        const menu = document.getElementById("mk-menu");
        const unhint = () => installItem.classList.remove("mk-hint");
        installItem.addEventListener("click", unhint, { once: true });
        menu?.addEventListener("toggle", (e) => {
          if (e.newState === "closed") unhint();
        }, { once: true });
        try {
          document.getElementById("mk-menu")?.showPopover?.();
        } catch (_) { /* the menu is already open */ }
        notify("Tap Install app to add it to your device.", 8000);
      };

      if (direct) {
        installItem.hidden = false;
        offer();
      }

      addEventListener("beforeinstallprompt", (e) => {
        e.preventDefault();
        deferred = e;
        installItem.hidden = false;
        offer();
      });

      if (asked && !direct) {
        // No prompt in this browser: say how to install by hand.
        setTimeout(() => {
          if (!asked) return;
          asked = false;
          clean();
          notify(
            "To install, open your browser menu and choose Install app or Add to Home screen.",
            12000,
          );
        }, 2500);
      }

      installItem.addEventListener("click", async (e) => {
        if (direct) {
          e.preventDefault();
          try {
            await navigator.install({
              manifest: installItem.dataset.manifest,
              manifestId: installItem.dataset.mkInstall,
            });
          } catch (err) {
            // The reader cancelled, or the browser refused: the root site
            // is the way that always works.
            if (err && err.name !== "AbortError") location.href = installItem.href;
          }
        } else if (deferred) {
          e.preventDefault();
          const d = deferred;
          deferred = null;
          d.prompt();
          await d.userChoice;
        }
        // Otherwise the link leads to the root site.
      });
    }
  }

  // ---- The language dialog ----------------------------------------------

  // setLang keeps the language in the cookie of the dialog, on its domain
  // when the page is on that domain, and loads the page again. A page URL
  // with the language parameter gets the new language, or loses the
  // parameter for the default language.
  const storeLang = (code, cfg) => {
    let c = cfg.mkCookie + "=" + encodeURIComponent(code) +
      "; Path=/; Max-Age=31536000; SameSite=Lax";
    const host = location.hostname;
    const domain = cfg.mkDomain;
    if (domain && (host === domain || host.endsWith("." + domain))) {
      c += "; Domain=" + domain;
    }
    if (location.protocol === "https:") c += "; Secure";
    document.cookie = c;
  };

  const setLang = (code, d) => {
    if (!code || !d) return;
    const cfg = d.dataset;
    storeLang(code, cfg);
    // A signed-in reader keeps the choice in the account (account.js), so
    // each device and site of the family gets it.
    globalThis.mklvAccount?.save("lang", code);
    try {
      sessionStorage.removeItem("mk-lang-sync");
    } catch {
      // No storage, no guard to clear.
    }
    const url = new URL(location.href);
    if (url.searchParams.has(cfg.mkParam)) {
      if (code === cfg.mkDefault) url.searchParams.delete(cfg.mkParam);
      else url.searchParams.set(cfg.mkParam, code);
      location.assign(url.href);
      return;
    }
    location.reload();
  };

  // The language of the account wins on a device with another cookie: the
  // cookie is set and the page loads again, once, because the server renders
  // from the cookie. A language that the dialog does not offer is ignored.
  document.addEventListener("mklv:account", (e) => {
    const code = e.detail?.settings?.lang;
    const d = document.querySelector("dialog[data-mk-cookie]");
    if (!code || !d || !d.querySelector('[data-mk-lang="' + CSS.escape(code) + '"]')) return;
    // A URL with the language parameter shows its own language. The page
    // is already in the language of the account, or it is not the reader's
    // choice to change.
    if (new URL(location.href).searchParams.has(d.dataset.mkParam)) return;
    const shown = d.querySelector('[data-mk-lang][aria-pressed="true"]')?.dataset.mkLang;
    if (shown === code) return;
    // Once for a tab: a server that renders another language than the cookie
    // must not make a loop.
    try {
      if (sessionStorage.getItem("mk-lang-sync") === code) return;
      sessionStorage.setItem("mk-lang-sync", code);
    } catch {
      // Without storage the checks above still hold.
    }
    storeLang(code, d.dataset);
    location.reload();
  });

  // ---- Clicks -----------------------------------------------------------

  document.addEventListener("click", (e) => {
    const t = e.target;
    if (!(t instanceof Element)) return;
    if (!hasPopover && t.closest("#mk-menu-button")) {
      menu()?.classList.toggle("mk-open");
      syncMenuButton();
      return;
    }
    // A click outside a dialog beside the page and outside the header
    // closes the dialog. The scrim over the page takes that click.
    const b = besideOpen();
    if (b && !t.closest("dialog[data-mk-beside], #mk-header")) {
      b.close();
      return;
    }
    const opener = t.closest("[data-mk-open]");
    if (opener) {
      e.preventDefault();
      open(opener.dataset.mkOpen);
      return;
    }
    if (t.closest("[data-mk-close]")) {
      t.closest("dialog")?.close();
      return;
    }
    // A click on the backdrop: the target is the dialog itself.
    if (t instanceof HTMLDialogElement && t.classList.contains("mk-dialog")) {
      const r = t.getBoundingClientRect();
      const inside = e.clientX >= r.left && e.clientX <= r.right &&
        e.clientY >= r.top && e.clientY <= r.bottom;
      if (!inside) t.close();
      return;
    }
    const tile = t.closest("[data-mk-tile]");
    if (tile) {
      globalThis.mklvTheme?.set(tile.dataset.mkTile);
      return;
    }
    const lang = t.closest("[data-mk-lang]");
    if (lang) {
      setLang(lang.dataset.mkLang, lang.closest("dialog"));
      return;
    }
    // A page item of the menu closes the menu.
    if (t.closest(".mk-page-item")) closeMenu();
    if (!hasPopover && menuOpen() && !t.closest("#mk-menu")) closeMenu();
  });

  document.addEventListener("change", (e) => {
    const t = e.target;
    if (t instanceof HTMLInputElement && t.dataset.mkMode !== undefined) {
      globalThis.mklvTheme?.setMode(t.value);
    }
  });

  // ---- Keys -------------------------------------------------------------

  const focusSearch = () => {
    const q = document.querySelector("[data-mk-search]");
    if (!q) return false;
    q.focus();
    q.select?.();
    return true;
  };

  // ---- Search clear button ------------------------------------------------

  // fit sets the height of a search textarea to its text, so a long query
  // wraps onto more lines. A browser with field-sizing does it in CSS.
  const sized = globalThis.CSS?.supports?.("field-sizing", "content");
  const fit = (q) => {
    if (sized || !(q instanceof HTMLTextAreaElement)) return;
    q.style.height = "auto";
    q.style.height = `${q.scrollHeight + q.offsetHeight - q.clientHeight}px`;
  };

  // The clear button shows while its field has text. A site can set the
  // value from a script or a morph, so the setter and the value attribute
  // sync the button too.
  const clearOf = (q) => q.parentElement?.querySelector("[data-mk-qclear]");
  const syncClear = (q) => {
    const b = clearOf(q);
    if (b) b.hidden = q.value === "";
  };
  const watch = new MutationObserver((ms) => ms.forEach((m) => syncClear(m.target)));
  for (const q of document.querySelectorAll("[data-mk-search]")) {
    fit(q);
    if (!clearOf(q)) continue;
    const value = Object.getOwnPropertyDescriptor(Object.getPrototypeOf(q), "value");
    Object.defineProperty(q, "value", {
      configurable: true,
      get() {
        return value.get.call(this);
      },
      set(v) {
        value.set.call(this, v);
        syncClear(this);
        fit(this);
      },
    });
    watch.observe(q, { attributes: true, attributeFilter: ["value"] });
    syncClear(q);
  }
  document.addEventListener("input", (e) => {
    const q = e.target;
    if (!(q instanceof Element) || !q.matches("[data-mk-search]")) return;
    // The query is one line: a pasted line break is a space.
    if (/[\r\n]/.test(q.value)) {
      const at = q.selectionStart;
      q.value = q.value.replace(/\r?\n|\r/g, " ");
      q.setSelectionRange?.(at, at);
    }
    syncClear(q);
    fit(q);
  });
  // A line break never goes in the query, whatever sends it.
  document.addEventListener("beforeinput", (e) => {
    const q = e.target;
    if (!(q instanceof HTMLTextAreaElement) || !q.matches("[data-mk-search]")) return;
    if (e.inputType === "insertLineBreak" || e.inputType === "insertParagraph") {
      e.preventDefault();
    }
  });
  // Enter sends the query, as in a one-line field. The completion list
  // takes Enter first when it has a chosen item.
  document.addEventListener("keydown", (e) => {
    const q = e.target;
    if (e.key !== "Enter" || e.defaultPrevented || e.isComposing || e.shiftKey) return;
    if (!(q instanceof HTMLTextAreaElement) || !q.matches("[data-mk-search]")) return;
    e.preventDefault();
    q.form?.requestSubmit();
  });
  // Send input, so a live search runs with the empty field.
  document.addEventListener("click", (e) => {
    const b = e.target instanceof Element && e.target.closest("[data-mk-qclear]");
    const q = b && b.parentElement?.querySelector("[data-mk-search]");
    if (!q) return;
    q.value = "";
    q.dispatchEvent(new Event("input", { bubbles: true }));
    q.focus();
  });

  const clickRandom = () => {
    const r = document.querySelector("[data-mk-random]");
    if (!r) return false;
    r.click();
    return true;
  };

  // step follows the previous or the next link of the date navigation. A
  // page without it, or at the end of the range, does nothing.
  const step = (cls) => () => {
    const a = document.querySelector(`.mk-datenav a.${cls}[href]`);
    if (!a) return false;
    a.click();
    return true;
  };

  const standard = {
    "/": focusSearch,
    "?": () => open("mk-help"),
    r: clickRandom,
    t: () => open("mk-theme"),
    ArrowLeft: step("mk-prev"),
    ArrowRight: step("mk-next"),
  };

  const keys = {};

  document.addEventListener("keydown", (e) => {
    // Esc closes a dialog beside the page, also from a field that keeps
    // its text on Esc (complete.js).
    const b = besideOpen();
    if (e.key === "Escape" && b) {
      e.preventDefault();
      b.close();
      return;
    }
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey) return;
    if (e.key === "Escape") {
      if (menuOpen()) {
        closeMenu();
        return;
      }
      if (!anyDialog() && typing(e.target)) e.target.blur();
      return;
    }
    if (typing(e.target) || anyDialog()) return;
    const f = keys[e.key] || standard[e.key];
    if (f && f(e) !== false) e.preventDefault();
  });

  // ---- The header -------------------------------------------------------

  const header = $("mk-header");
  const setTop = () => {
    if (header) root.style.setProperty("--mk-top", `${header.offsetHeight}px`);
  };
  setTop();
  if (header && "ResizeObserver" in window) {
    new ResizeObserver(setTop).observe(header);
  }

  // ---- The toasts -------------------------------------------------------

  // The two live regions exist before a toast goes in, because some screen
  // readers do not announce a region that comes with its first text.
  // Both regions are in one stack, so the toasts of both kinds do not
  // overlap.
  const region = (kind) => {
    let stack = document.querySelector(".mk-toasts");
    if (!stack) {
      stack = document.createElement("div");
      stack.className = "mk-toasts";
      document.body.append(stack);
    }
    let box = stack.querySelector(`.mk-toast-region[data-kind="${kind}"]`);
    if (box) return box;
    box = document.createElement("div");
    box.className = "mk-toast-region";
    box.dataset.kind = kind;
    box.setAttribute("role", kind === "error" ? "alert" : "status");
    stack.append(box);
    return box;
  };

  const toast = (message, opts = {}) => {
    const kind = opts.kind === "error" ? "error" : "info";
    const ms = opts.ms ?? (kind === "error" ? 0 : 5000);
    const t = document.createElement("div");
    t.className = "mk-toast";
    t.dataset.kind = kind;
    const text = document.createElement("span");
    text.className = "mk-toast-text";
    text.append(message);
    const x = document.createElement("button");
    x.type = "button";
    x.className = "mk-toast-close";
    x.setAttribute("aria-label", "Close");
    t.append(text, x);
    let timer = 0;
    const done = () => {
      clearTimeout(timer);
      t.remove();
    };
    x.addEventListener("click", done);
    region(kind).append(t);
    if (ms > 0) timer = setTimeout(done, ms);
    return done;
  };

  if (document.body) {
    region("info");
    region("error");
  }

  syncTheme();
  syncColor();
  syncLock();

  // A reload opens the dialog of the URL again.
  if (openDialog && !open(openDialog)) keepDialog("");

  // The load focus waits for no other focus: a dialog or a link that the
  // reader already chose keeps it.
  const first = document.querySelector("[data-mk-focus]");
  if (
    first &&
    globalThis.matchMedia?.("(hover: hover) and (pointer: fine)").matches &&
    (document.activeElement === document.body || !document.activeElement)
  ) {
    first.focus({ preventScroll: true });
    first.setSelectionRange?.(first.value.length, first.value.length);
  }

  // A stepper field grows with its number. A browser with field-sizing
  // does it in CSS.
  if (!CSS.supports?.("field-sizing", "content")) {
    const fit = (el) => {
      el.style.width = `calc(${Math.max(el.value.length, 2) + 1}ch + 1.5rem)`;
    };
    document.addEventListener("input", (e) => {
      if (e.target.matches?.(".mk-stepper input")) fit(e.target);
    });
    const fitAll = () => document.querySelectorAll(".mk-stepper input").forEach(fit);
    fitAll();
    new MutationObserver(fitAll).observe(document.body, { childList: true, subtree: true });
  }

  // ---- The form helpers -------------------------------------------------

  // question is the question of a submit: the button's own, else the
  // form's. A button with its own question asks only for itself.
  const question = (form, submitter) =>
    submitter?.dataset.mkConfirm || form.dataset.mkConfirm || "";

  const confirmAsk = (form, submitter) => {
    const button = submitter || form.querySelector('[type="submit"]');
    const box = document.createElement("span");
    box.className = "mk-confirm";
    box.setAttribute("role", "group");
    const q = document.createElement("span");
    q.textContent = question(form, submitter);
    const yes = document.createElement("button");
    yes.type = "button";
    yes.className = "mk-button mk-primary";
    if (button?.classList.contains("mk-danger")) yes.classList.add("mk-danger");
    yes.textContent = "Confirm";
    const no = document.createElement("button");
    no.type = "button";
    no.className = "mk-button";
    no.textContent = "Cancel";
    const done = () => {
      box.remove();
      if (button) button.hidden = false;
    };
    yes.addEventListener("click", () => {
      (submitter?.dataset.mkConfirm ? submitter : form).dataset.mkConfirmed = "1";
      done();
      form.requestSubmit(button);
    });
    no.addEventListener("click", () => {
      done();
      button?.focus();
    });
    box.addEventListener("keydown", (e) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        no.click();
      }
    });
    box.append(q, yes, no);
    if (button) {
      button.hidden = true;
      button.after(box);
    } else form.append(box);
    yes.focus();
  };

  // The capture phase runs before the submit listeners of the sites.
  document.addEventListener(
    "submit",
    (e) => {
      const f = e.target;
      // A confirmed form stays confirmed: a site script may send it again,
      // such as after it renews the sign-in.
      if (!(f instanceof HTMLFormElement)) return;
      const own = e.submitter?.dataset.mkConfirm;
      if (!question(f, e.submitter) || (own ? e.submitter.dataset.mkConfirmed : f.dataset.mkConfirmed)) return;
      e.preventDefault();
      e.stopImmediatePropagation();
      if (!f.querySelector(".mk-confirm")) confirmAsk(f, e.submitter);
    },
    true,
  );

  document.addEventListener("submit", (e) => {
    const f = e.target;
    if (!(f instanceof HTMLFormElement) || !f.dataset.mkBusy || e.defaultPrevented) return;
    if (f.getAttribute("aria-busy") === "true") {
      e.preventDefault();
      return;
    }
    f.setAttribute("aria-busy", "true");
    const b = e.submitter || f.querySelector('[type="submit"]');
    if (!b) return;
    b.dataset.mkLabel = b.innerHTML;
    b.classList.add("mk-busy");
    b.setAttribute("aria-disabled", "true");
    const spin = document.createElement("span");
    spin.className = "mk-spin";
    spin.setAttribute("aria-hidden", "true");
    b.replaceChildren(spin, document.createTextNode(f.dataset.mkBusy));
  });

  // The back button can show the page from the cache with a busy form.
  addEventListener("pageshow", (e) => {
    if (!e.persisted) return;
    for (const f of document.querySelectorAll('form[aria-busy="true"]')) {
      f.removeAttribute("aria-busy");
      for (const b of f.querySelectorAll(".mk-busy")) {
        b.classList.remove("mk-busy");
        b.removeAttribute("aria-disabled");
        if (b.dataset.mkLabel) b.innerHTML = b.dataset.mkLabel;
      }
    }
  });

  const reveal = (id, show) => {
    const target = $(id);
    if (!target) return null;
    target.hidden = !show;
    for (const x of document.querySelectorAll(`[data-mk-reveal="${CSS.escape(id)}"]`)) {
      if (!x.hasAttribute("aria-expanded")) continue;
      x.setAttribute("aria-expanded", String(show));
      x.hidden = show && !x.closest("[data-mk-reveal-group]");
    }
    return target;
  };

  document.addEventListener("click", async (e) => {
    const r = e.target.closest?.("[data-mk-reveal]");
    if (r) {
      const target = $(r.dataset.mkReveal);
      if (!target) return;
      const show = target.hidden;
      const group = r.closest("[data-mk-reveal-group]");
      if (show && group) {
        for (const o of group.querySelectorAll("[data-mk-reveal][aria-expanded=true]")) {
          if (o.dataset.mkReveal !== r.dataset.mkReveal) reveal(o.dataset.mkReveal, false);
        }
      }
      reveal(r.dataset.mkReveal, show);
      if (show) target.querySelector("textarea, input:not([type=hidden]), select")?.focus();
      return;
    }
    const c = e.target.closest?.("[data-mk-copy], [data-mk-copy-text]");
    if (!c) return;
    e.preventDefault();
    let text = c.dataset.mkCopyText;
    if (text === undefined) {
      const el = $(c.dataset.mkCopy);
      text = el ? (el.value ?? el.textContent) : "";
    }
    try {
      await navigator.clipboard.writeText(text);
      toast(c.dataset.mkCopied || "Copied.");
    } catch {
      toast("The copy failed. Select the text and copy it by hand.", { kind: "error" });
    }
  });

  // ---- The lazy links ---------------------------------------------------

  // The HTML does not hold the URL, so a crawler cannot follow it. A morph
  // of the page can remove the href, so each event sets it again.
  const showHref = (e) => {
    const a = e.target.closest?.("a[data-mk-href]");
    if (a) a.setAttribute("href", atob(a.dataset.mkHref));
  };
  for (const t of ["pointerover", "pointerdown", "focusin", "click", "auxclick"]) {
    document.addEventListener(t, showHref, true);
  }
  // The click action of a filter cancels the click, so a click that opens
  // a new tab must not reach it. An Alt-click excludes the value.
  document.addEventListener(
    "click",
    (e) => {
      if (e.altKey || !(e.metaKey || e.ctrlKey || e.shiftKey)) return;
      if (e.target.closest?.("a[data-mk-href], .mk-facets a[href]")) e.stopImmediatePropagation();
    },
    true,
  );

  // A done message of the server, such as "Saved.", shows as a toast.
  for (const el of document.querySelectorAll("[data-mk-toast]")) {
    toast(el.dataset.mkToast, { kind: el.dataset.mkToastKind || "info" });
    el.remove();
  }

  // removeButton makes the remove button of an item, such as a chip: a
  // .mk-remove circle with the x mark and the label for screen readers.
  const removeButton = (label) => {
    const b = document.createElement("button");
    b.type = "button";
    b.className = "mk-icon-btn mk-remove";
    b.setAttribute("aria-label", label);
    b.title = label;
    return b;
  };

  const syncDepends = (sw) => {
    const t = $(sw.dataset.mkDepends);
    if (!t) return;
    if ("disabled" in t) t.disabled = !sw.checked;
    else t.inert = !sw.checked;
  };
  for (const sw of document.querySelectorAll("input[data-mk-depends]")) syncDepends(sw);
  document.addEventListener("change", (e) => {
    if (e.target.matches?.("input[data-mk-depends]")) syncDepends(e.target);
  });

  globalThis.mklvUI = { open, close, keys, toast, removeButton };
})();
