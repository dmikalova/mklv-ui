// The account items of a shared sign-in service (layout.Account). The
// script asks the service who the reader is, with the cookie of the service.
// - A signed-in reader sees the avatar in place of the menu icon, or a person
//   icon without an avatar. The menu has Account, Admin for an admin, and
//   Sign out at the end.
// - Any other reader sees the menu icon. The menu has Sign in, which comes
//   back to this page.
// The menu item stays hidden until the answer is known, so a signed-in
// reader never sees Sign in.
(() => {
  "use strict";

  const item = document.querySelector("[data-mk-account]");
  if (!item) return;

  const { me, refresh, signin } = item.dataset;
  const label = item.querySelector(".mk-account-label");
  const button = document.getElementById("mk-menu-button");
  const burger = button?.querySelector(".mk-burger");
  const avatar = button?.querySelector(".mk-avatar");
  const img = avatar?.querySelector("img");
  const person = button?.querySelector(".mk-person");
  const signOut = document.querySelector("[data-mk-signout]");

  // Sign out posts to the service, then loads the page again, signed out.
  signOut?.addEventListener("click", async () => {
    signOut.disabled = true;
    try {
      await fetch(signOut.dataset.mkSignout, { method: "POST", credentials: "include" });
    } finally {
      location.reload();
    }
  });

  const ask = () =>
    fetch(me, { credentials: "include", headers: { Accept: "application/json" } });

  const signedOut = () => {
    item.href = signin + encodeURIComponent(location.href);
    label.textContent = "Sign in";
    item.hidden = false;
  };

  // The menu button shows only the picture. The name is in its title and
  // its label.
  const signedIn = (data) => {
    const user = data.user || {};
    const name = user.name || "Your account";
    item.href = data.urls?.account || item.href;
    label.textContent = "Account";
    item.hidden = false;
    const admin = document.querySelector("[data-mk-admin]");
    if (admin) admin.hidden = user.admin !== true;
    if (signOut) signOut.hidden = false;
    if (button) {
      button.title = name;
      button.setAttribute("aria-label", "Menu: " + name);
    }
    if (img && user.avatar?.image) {
      img.src = user.avatar.image;
      img.style.cssText = user.avatar.style || "";
      avatar.hidden = false;
      burger.hidden = true;
      button.classList.add("mk-has-avatar");
    } else if (person) {
      person.hidden = false;
      burger.hidden = true;
    }
    followUp(data);
  };

  // followUp shows the follow-up choice of the feedback form: email when an
  // account sign-in has an email, Discord when Discord is a sign-in.
  const followUp = (data) => {
    const box = document.querySelector("[data-mk-feedback-contact]");
    if (!box) return;
    const ids = Array.isArray(data.identities) ? data.identities : [];
    const has = { email: ids.some((i) => i.email), discord: ids.some((i) => i.provider === "discord") };
    let any = false;
    for (const label of box.querySelectorAll("[data-mk-contact]")) {
      label.hidden = !has[label.dataset.mkContact];
      any ||= !label.hidden;
    }
    box.hidden = !any;
  };

  (async () => {
    try {
      let r = await ask();
      if (r.status === 401) {
        const body = await r.json().catch(() => ({}));
        if (body.error === "expired") {
          const renewed = await fetch(refresh, { method: "POST", credentials: "include" });
          if (renewed.ok) r = await ask();
        }
      }
      if (!r.ok) return signedOut();
      signedIn(await r.json());
    } catch {
      signedOut();
    }
  })();
})();
