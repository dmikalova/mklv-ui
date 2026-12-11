// The page view counter of a shared sign-in service (layout.Account.Views).
// It posts the path of the page when the page opens, and again when a
// script puts a new path in the history. The post is text/plain with the
// cookies of the service, so the browser sends no preflight, and the
// service can count a signed-in reader once on all devices. The script sets
// no cookie and keeps nothing on the device. A browser under automation
// posts nothing.
(() => {
  "use strict";

  const url = document.currentScript?.dataset.url;
  if (!url || navigator.webdriver) return;

  // A 404 (layout.NotFoundView) shows the main view at a path that is not a
  // page. Only its first view is a 404: a new path in the history is a page.
  let notFound = document.currentScript.dataset.notFound !== undefined;
  let last = "";

  const send = () => {
    const path = location.pathname;
    if (path === last) return;
    last = path;
    const body = notFound ? JSON.stringify({ path, notFound }) : JSON.stringify({ path });
    notFound = false;
    fetch(url, {
      method: "POST",
      credentials: "include",
      keepalive: true,
      headers: { "Content-Type": "text/plain" },
      body,
    }).catch(() => {});
  };

  // A site script that opens a card or a search result with pushState
  // makes a new page view. replaceState only changes the address of the
  // same view.
  const push = history.pushState;
  history.pushState = function (...args) {
    push.apply(this, args);
    send();
  };

  send();
})();
