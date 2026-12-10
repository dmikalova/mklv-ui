// The account slot of the header (layout.Account). It asks the shared
// sign-in service who the reader is, with the cookie of the service. A
// signed-in reader sees the avatar, or a person icon without one, which
// links to the account page. Any other reader sees a Sign in link that comes
// back to this page. The link stays hidden until the answer is known, so a
// signed-in reader never sees Sign in.
(() => {
  "use strict";

  const link = document.querySelector("[data-mk-account]");
  if (!link) return;

  const { me, refresh, signin } = link.dataset;
  const label = link.querySelector(".mk-signin-label");
  const avatar = link.querySelector(".mk-avatar");
  const img = avatar?.querySelector("img");
  const person = link.querySelector(".mk-person");

  const ask = () =>
    fetch(me, { credentials: "include", headers: { Accept: "application/json" } });

  const signedOut = () => {
    link.href = signin + encodeURIComponent(location.href);
    link.title = "Sign in";
    link.hidden = false;
  };

  // The header shows only the picture. The name is in the title and the
  // label of the link.
  const signedIn = (data) => {
    const user = data.user || {};
    const name = user.name || "Your account";
    link.href = data.urls?.account || link.href;
    link.title = name;
    link.setAttribute("aria-label", name + ": your account");
    link.classList.add("mk-signed-in");
    label.hidden = true;
    if (img && user.avatar?.image) {
      img.src = user.avatar.image;
      img.style.cssText = user.avatar.style || "";
      avatar.hidden = false;
    } else if (person) {
      person.hidden = false;
    }
    const admin = document.querySelector("[data-mk-admin]");
    if (admin) admin.hidden = user.admin !== true;
    link.hidden = false;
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
