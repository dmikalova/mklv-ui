// Autosave of a field that a signed-in reader types into (T-89).
//   const a = mklvAutosave({ key, url, read, write, onState });
//   a.touch()  the reader changed the field: save after the idle time
//   a.flush()  save now (blur); a.flush(true) is for the page exit
// - read() gives the text to save; write(text) puts a restored draft into the
//   field (optional); url is the endpoint that takes the text in a POST (or
//   the method in `method`); key names the field on this page.
// - One save is on its way at a time, so the server gets the saves in order.
//   A save never writes into the field, so a slow answer cannot undo keys
//   that the reader typed after the post.
// - A save that fails keeps the text in localStorage ("mk-autosave:" + key),
//   and a save that works removes it. A session that expired (401) or
//   a network that is down leaves the draft there, and the state is "signin"
//   or "error". The draft comes back on the next visit when the server's text
//   differs, and a sign-in link (signInURL()) returns to this page.
// - user (optional) is the id of the signed-in reader. A draft of another
//   reader, and a draft whose base text is not the server's text any more
//   (another tab or device saved), is dropped and not restored. Sign out
//   removes all drafts (account.js).
// - onState(state, label): "saving", "saved", "signin", "error" or "" (none).
// - The draft is restored once at the start, and only into a field that still
//   has the text of the server (`saved`), so text typed since is not
//   overwritten. A draft equal to the saved text is dropped.
// - globalThis.mklvAutosave.signInURL() is the sign-in URL that comes back
//   to this page, or "" when the page has no sign-in.
(() => {
  "use strict";

  const PREFIX = "mk-autosave:";

  const store = {
    get: (k) => {
      try {
        const v = JSON.parse(localStorage.getItem(PREFIX + k));
        return v && typeof v.text === "string" ? v : null;
      } catch {
        return null;
      }
    },
    set: (k, v) => {
      try {
        localStorage.setItem(PREFIX + k, JSON.stringify(v));
      } catch {
        /* storage is full or blocked: the draft is lost */
      }
    },
    drop: (k) => {
      try {
        localStorage.removeItem(PREFIX + k);
      } catch {
        /* nothing to drop */
      }
    },
  };

  const signInURL = () => {
    const base = document.querySelector("[data-signin]")?.dataset.signin;
    return base ? base + encodeURIComponent(location.href) : "";
  };

  const create = (o) => {
    const idle = o.idle ?? 800;
    const method = o.method || "POST";
    const type = o.contentType || "text/plain;charset=utf-8";
    const show = (s, label = "") => o.onState?.(s, label);

    let saved = o.saved ?? o.read();
    let sent = null;
    let seq = 0;
    let pending = 0;
    let again = false;
    let timer = 0;

    const save = async (keepalive = false) => {
      clearTimeout(timer);
      const text = o.read();
      // A save on its way sends the newest text when it ends. Only the page
      // exit sends at once, because the page may not live to the end.
      if (pending > 0) {
        if (text === sent) return;
        if (!keepalive) {
          again = true;
          return;
        }
      } else if (text === saved) {
        // Typed back to the saved text: no draft is left, and no error.
        store.drop(o.key);
        show("");
        return;
      }
      const n = ++seq;
      pending++;
      sent = text;
      // The draft is on disk before the post, so a closed tab keeps it.
      store.set(o.key, { text, base: saved, user: o.user || "" });
      // A body over 64 KiB cannot go with keepalive: the draft stays.
      const keep = keepalive && text.length < 20000;
      show("saving", "Saving…");
      try {
        const r = await fetch(o.url, {
          method,
          body: text,
          headers: { "Content-Type": type },
          credentials: "same-origin",
          keepalive: keep,
        });
        if (r.ok) {
          saved = text;
          if (o.read() === saved) store.drop(o.key);
        }
        // A newer save owns the state. A text typed after the post is not
        // saved yet, so it shows no state.
        if (n === seq) {
          if (r.ok) {
            const same = o.read() === saved;
            show(same ? "saved" : "", same ? "Saved" : "");
          } else if (r.status === 401) {
            show("signin", "Your session ended. The text is kept in this browser. Sign in to save it.");
          } else {
            show("error", (await r.text().catch(() => "")).trim() || "It did not save. Try again.");
          }
        }
      } catch {
        if (n === seq) show("error", "It did not save. The text is kept in this browser.");
      } finally {
        pending--;
        if (pending === 0) sent = null;
        if (again && pending === 0) {
          again = false;
          save();
        }
      }
    };

    // A draft that differs from the server's text is restored and saved: the
    // reader typed it and the save did not finish.
    const draft = store.get(o.key);
    if (draft !== null) {
      // A draft of another reader, or one that the server has moved past
      // (another tab or device saved), is dropped.
      if (draft.text === saved || draft.user !== (o.user || "") || draft.base !== saved) {
        store.drop(o.key);
      } else if (o.write && o.read() === saved) {
        o.write(draft.text);
        timer = setTimeout(save, 0);
      }
    }

    // A tab that comes back to the front sends a kept draft, for a reader who
    // signed in again in another tab.
    document.addEventListener("visibilitychange", () => {
      if (document.visibilityState === "hidden") save(true);
      else if (store.get(o.key) !== null) save();
    });
    addEventListener("pagehide", () => save(true));

    return {
      touch() {
        clearTimeout(timer);
        timer = setTimeout(save, idle);
      },
      flush: (keepalive = false) => save(keepalive),
    };
  };

  globalThis.mklvAutosave = Object.assign(create, { signInURL });
})();
