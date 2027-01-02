// The account items of a shared sign-in service (layout.Account). The script
// asks the service who the reader is, with the cookie of the service.
// - A signed-in reader sees the avatar in place of the menu icon, or a person
//   icon without an avatar. The menu has Account, Admin for an admin, and
//   Sign out at the end.
// - Any other reader sees the menu icon. The menu has Sign in, which comes
//   back to this page.
// account-cache.js already showed the state from the server or from the
// cache before the first paint. This script changes the page and the cache
// only when the answer of the service is different, so the header stays
// still from page to page.
// With a hint cookie (data-hint), a reader without the cookie is signed out:
// the script does not ask the service, so the page sends it no request.
//
// The settings of a signed-in reader (Me answers them in "settings") follow
// the reader to each browser:
// - globalThis.mklvAccount.settings is null until the answer, then the
//   settings of the reader, or {} for a reader who is signed out.
// - The document gets the event "mklv:account" with the settings when they
//   are known.
// - globalThis.mklvAccount.save(key, value) saves a setting of a signed-in
//   reader with a PUT to Me + "/settings". It does nothing for another reader.
// - A saved theme and mode replace the theme of the browser, and a change of
//   the theme pickers is saved.
(() => {
  "use strict";

  const item = document.querySelector("[data-mk-account]");
  const cache = window.mkAccount;
  if (!item || !cache) return;

  const { me, refresh, hint } = item.dataset;
  const signOut = document.querySelector("[data-mk-signout]");

  const hinted = () =>
    !hint || document.cookie.split(/;\s*/).some((c) => c.startsWith(hint + "="));

  // dropHint expires a stale hint, so the next page does not ask again. The
  // service sets the hint on a parent domain that the script does not know,
  // so it expires the hint on each parent domain of the host.
  const dropHint = () => {
    if (!hint) return;
    const secure = location.protocol === "https:" ? "; Secure" : "";
    const parts = location.hostname.split(".");
    document.cookie = `${hint}=; Max-Age=0; Path=/${secure}`;
    for (let i = 0; i < parts.length - 1; i++) {
      document.cookie = `${hint}=; Max-Age=0; Path=/; Domain=${parts.slice(i).join(".")}${secure}`;
    }
  };

  // Sign out clears the cache, posts to the service, then loads the page
  // again, signed out.
  signOut?.addEventListener("click", async () => {
    signOut.disabled = true;
    cache.clear();
    try {
      for (const k of Object.keys(localStorage)) {
        if (k.startsWith("mk-autosave:")) localStorage.removeItem(k);
      }
    } catch {
      /* storage is blocked */
    }
    try {
      await fetch(signOut.dataset.mkSignout, { method: "POST", credentials: "include" });
    } finally {
      location.reload();
    }
  });

  const ask = () =>
    fetch(me, { credentials: "include", headers: { Accept: "application/json" } });

  // stateOf keeps the parts of the answer that the page shows. The cache
  // keeps no email address: only whether the reader has one.
  const stateOf = (data) => {
    const user = data.user || {};
    const ids = Array.isArray(data.identities) ? data.identities : [];
    return {
      v: 1,
      in: true,
      name: user.name || "",
      image: user.avatar?.image || "",
      style: user.avatar?.style || "",
      admin: user.admin === true,
      roles: Array.isArray(user.roles) ? user.roles.toSorted() : [],
      account: data.urls?.account || "",
      email: ids.some((i) => i.email),
      discord: ids.some((i) => i.provider === "discord"),
    };
  };

  let signedInNow = false;
  const account = { settings: null, save: () => {} };
  globalThis.mklvAccount = account;

  // A choice before the answer of the service waits here, and wins over the
  // saved value when the answer comes. A signed-out reader drops it.
  const pending = new Map();

  const put = (key, value) =>
    fetch(me + "/settings", {
      method: "PUT",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ key, value }),
      keepalive: true,
    }).catch(() => {
      // The browser keeps its own choice; the next change saves again.
    });

  account.save = (key, value) => {
    if (!account.settings) {
      pending.set(key, value);
      return;
    }
    if (!signedInNow) return;
    if ((account.settings[key] || "") === value) return;
    if (value) account.settings[key] = value;
    else delete account.settings[key];
    put(key, value);
  };

  // settled tells the page the settings, and applies the saved theme.
  const settled = (settings) => {
    account.settings = settings;
    const theme = globalThis.mklvTheme;
    if (theme) {
      if (settings.theme && settings.theme !== theme.get()) theme.set(settings.theme);
      if (settings.mode && settings.mode !== theme.getMode()) theme.setMode(settings.mode);
    }
    document.dispatchEvent(new CustomEvent("mklv:account", { detail: { settings } }));
  };

  // A change of a picker is the choice of the reader, so it is saved. The
  // theme script sets the cookie first.
  document.addEventListener("change", (e) => {
    const el = e.target;
    if (el.matches?.("select[data-theme-picker]")) account.save("theme", el.value);
    if (el.matches?.("select[data-mode-picker]")) account.save("mode", el.value);
  });

  // same reports whether two states look the same in the header and menu.
  const same = (a, b) =>
    ["in", "name", "image", "style", "admin", "account"].every((k) => (a || {})[k] === (b || {})[k]) &&
    String((a || {}).roles || "") === String((b || {}).roles || "");

  // followUp shows the follow-up choice of the feedback form: email when an
  // account sign-in has an email, Discord when Discord is a sign-in.
  const followUp = (st) => {
    const box = document.querySelector("[data-mk-feedback-contact]");
    if (!box) return;
    const has = { email: st?.email === true, discord: st?.discord === true };
    let any = false;
    for (const label of box.querySelectorAll("[data-mk-contact]")) {
      label.hidden = !has[label.dataset.mkContact];
      any ||= !label.hidden;
    }
    box.hidden = !any;
  };

  const signedIn = (st) => {
    if (!same(st, cache.shown())) cache.apply(st);
    cache.write(st);
    followUp(st);
  };

  const signedOut = () => {
    cache.clear();
    cache.apply(null);
    followUp(null);
  };

  // unknown keeps the state on the page when the service does not answer,
  // so a network error does not sign the reader out of the header.
  const unknown = () => {
    const st = cache.shown();
    if (st?.in) followUp(st);
    else cache.apply(null);
  };

  (async () => {
    // A state from the server of the site comes from the session cookie, so
    // the service can still set a missing hint.
    if (!hinted() && !cache.shown()?.in) {
      signedOut();
      return settled({});
    }
    let r;
    try {
      r = await ask();
      if (r.status === 401) {
        const body = await r.json().catch(() => ({}));
        if (body.error === "expired") {
          const renewed = await fetch(refresh, { method: "POST", credentials: "include" });
          if (renewed.ok) r = await ask();
        }
      }
    } catch {
      unknown();
      return settled({});
    }
    if (r.status === 401) dropHint();
    if (r.status === 401 || r.status === 403) {
      signedOut();
      return settled({});
    }
    if (!r.ok) {
      unknown();
      return settled({});
    }
    let data;
    try {
      data = await r.json();
      signedIn(stateOf(data));
    } catch {
      unknown();
      return settled({});
    }
    signedInNow = true;
    const s = data.settings;
    const mine = s && typeof s === "object" ? { ...s } : {};
    // The choice of the reader before the answer wins, so the event has it.
    const chosen = [...pending].filter(([key, value]) => (mine[key] || "") !== value);
    pending.clear();
    for (const [key, value] of chosen) {
      if (value) mine[key] = value;
      else delete mine[key];
    }
    settled(mine);
    for (const [key, value] of chosen) put(key, value);
  })();
})();
