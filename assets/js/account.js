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
      roles: Array.isArray(user.roles) ? [...user.roles].sort() : [],
      account: data.urls?.account || "",
      email: ids.some((i) => i.email),
      discord: ids.some((i) => i.provider === "discord"),
    };
  };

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
    if (!hinted() && !cache.shown()?.in) return signedOut();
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
      return unknown();
    }
    if (r.status === 401) dropHint();
    if (r.status === 401 || r.status === 403) return signedOut();
    if (!r.ok) return unknown();
    try {
      signedIn(stateOf(await r.json()));
    } catch {
      unknown();
    }
  })();
})();
