// The feedback script posts a feedback form to the feedback Go package.
// Load it with defer:
//
//   <script src="/static/mklv-ui/js/feedback.js?v=..." defer></script>
//
// The form needs these parts:
//
//   <form id="feedback-form" data-date="2026-12-03">
//     <textarea id="feedback-text"></textarea>
//     <span id="feedback-status" role="status"></span>
//     <button type="submit">Send</button>
//   </form>
//
// - The script posts JSON to data-endpoint, or to /api/feedback: the
//   message, the page URL and each other data-* attribute of the form, such
//   as data-date or data-puzzle.
// - A field with name="website" is the honeypot. The script sends its value.
// - A shown [data-mk-feedback-contact] fieldset sends its checked radio as
//   "contact": the follow-up choice of a signed-in reader.
// - The status shows "Sending…", then the result or the error of the server.
// - After a success, the script clears the text. After 1.5 seconds it closes
//   the dialog of the form and sends the event "mklv:feedback-sent" on the
//   form. A site that does not use <dialog> closes its modal on that event.
document.addEventListener("submit", async (e) => {
  const form = e.target;
  if (!(form instanceof HTMLFormElement) || form.id !== "feedback-form") {
    return;
  }
  e.preventDefault();
  const text = document.getElementById("feedback-text");
  const status = document.getElementById("feedback-status");
  const send = form.querySelector("button[type=submit]");
  const message = text.value.trim();
  if (!message) {
    return;
  }
  const { endpoint, ...extra } = form.dataset;
  const body = { ...extra, message, page: location.href };
  const honeypot = form.querySelector("[name=website]");
  if (honeypot) {
    body.website = honeypot.value;
  }
  // The follow-up choice of a signed-in reader (layout.Account).
  const contact = form.querySelector("[data-mk-feedback-contact]:not([hidden]) input:checked");
  if (contact?.value) {
    body.contact = contact.value;
  }
  if (send) {
    send.disabled = true;
  }
  status.textContent = "Sending…";
  try {
    const r = await fetch(endpoint || "/api/feedback", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!r.ok) {
      const raw = (await r.text()).trim();
      let msg = raw || r.statusText;
      try {
        msg = JSON.parse(raw).error || msg;
      } catch {
        // Not JSON: keep the text.
      }
      throw new Error(msg);
    }
    text.value = "";
    status.textContent = "Thank you! The feedback is sent.";
    setTimeout(() => {
      form.closest("dialog")?.close();
      form.dispatchEvent(new CustomEvent("mklv:feedback-sent", { bubbles: true }));
    }, 1500);
  } catch (err) {
    status.textContent = `Not sent: ${err.message}`;
  } finally {
    if (send) {
      send.disabled = false;
    }
  }
});
