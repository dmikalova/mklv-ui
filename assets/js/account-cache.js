// The first paint of the account items of a shared sign-in service
// (layout.Account). The header runs this script inline, right after the
// menu, before the page paints. It shows the last known state of the reader
// from localStorage, so a signed-in reader sees the avatar at once and the
// header does not change after the load. account.js asks the service again,
// and updates the page and the cache only when the answer is different.
// A page with the state from the server (data-mk-reader) skips the cache.
// An element with data-mk-signed-in shows to a signed-in reader only, such
// as a link to the reader's own list. An element with data-mk-admin shows to
// an admin only. An element with
// data-mk-role="a b" shows to a reader with one of the roles, or to an
// admin when the list has "admin". The pages check the sign-in again, so
// these only hide links.
(() => {
  "use strict";

  const key = "mk-account";
  const header = document.getElementById("mk-header");
  const button = document.getElementById("mk-menu-button");
  const item = document.querySelector("[data-mk-account]");
  if (!header || !button || !item) return;

  const label = item.querySelector(".mk-account-label");
  const burger = button.querySelector(".mk-burger");
  const avatar = button.querySelector(".mk-avatar");
  // The server leaves out the img of a reader without an avatar: an img
  // without a src is not valid HTML. show makes it when it has an image.
  let img = avatar?.querySelector("img");
  const person = button.querySelector(".mk-person");

  // shown is the state that the page shows now: from the server, from the
  // cache, or null when nothing is known yet.
  let shown = null;

  const read = () => {
    try {
      const st = JSON.parse(localStorage.getItem(key) || "null");
      return st && st.v === 1 && st.in === true ? st : null;
    } catch {
      return null;
    }
  };

  const write = (st) => {
    try {
      localStorage.setItem(key, JSON.stringify(st));
    } catch {
      // A browser without storage shows the state after the answer only.
    }
  };

  const clear = () => {
    try {
      localStorage.removeItem(key);
    } catch {
      // Nothing to clear.
    }
  };

  // gate shows each element of a role to a reader with the role. The script
  // runs before the body is parsed, so it runs again once the page is read.
  const gate = (st) => {
    const signedIn = st?.in === true;
    const roles = signedIn && Array.isArray(st.roles) ? st.roles : [];
    for (const el of document.querySelectorAll("[data-mk-signed-in]")) {
      el.hidden = !signedIn;
    }
    for (const el of document.querySelectorAll("[data-mk-admin]")) {
      el.hidden = !(signedIn && st.admin);
    }
    for (const el of document.querySelectorAll("[data-mk-role]")) {
      const want = el.dataset.mkRole.split(/\s+/);
      el.hidden = !(
        signedIn &&
        want.some((r) => roles.includes(r) || (r === "admin" && st.admin))
      );
    }
  };

  // apply shows a state: a signed-in reader (st.in) or any other reader.
  // The avatar slot keeps the size of the menu button, so no state moves the
  // header.
  const apply = (st) => {
    shown = st;
    const signedIn = st?.in === true;
    const signOut = document.querySelector("[data-mk-signout]");
    gate(st);
    if (signOut) signOut.hidden = !signedIn;
    item.hidden = false;
    if (!signedIn) {
      item.href = item.dataset.signin + encodeURIComponent(location.href);
      label.textContent = "Sign in";
      button.title = "Menu";
      button.setAttribute("aria-label", "Menu");
      button.classList.remove("mk-has-avatar");
      if (avatar) avatar.hidden = true;
      if (person) person.hidden = true;
      burger.hidden = false;
      return;
    }
    const name = st.name || "Your account";
    if (st.account) item.href = st.account;
    label.textContent = "Account";
    button.title = name;
    button.setAttribute("aria-label", "Menu: " + name);
    burger.hidden = true;
    if (avatar && !img && st.image) {
      img = document.createElement("img");
      img.alt = "";
      img.width = 36;
      img.height = 36;
      avatar.append(img);
    }
    if (img && st.image) {
      if (img.getAttribute("src") !== st.image) img.src = st.image;
      img.style.cssText = st.style || "";
      avatar.hidden = false;
      if (person) person.hidden = true;
      button.classList.add("mk-has-avatar");
    } else {
      if (avatar) avatar.hidden = true;
      if (person) person.hidden = false;
      button.classList.remove("mk-has-avatar");
    }
  };

  const server = header.dataset.mkReader;
  if (server) {
    try {
      shown = JSON.parse(server);
    } catch {
      shown = null;
    }
    if (shown?.in) write(shown);
    else clear();
    apply(shown);
  } else {
    // The service keeps the hint cookie (data-hint) on the whole domain
    // while a sign-in lives. Without it, the reader signed out on another
    // site, and the cache of this site is stale.
    const hint = item.dataset.hint;
    if (hint && !document.cookie.split(/;\s*/).some((c) => c.startsWith(hint + "="))) clear();
    shown = read();
    if (shown) apply(shown);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", () => gate(shown), { once: true });
  }

  window.mkAccount = { apply, read, write, clear, shown: () => shown };
})();
