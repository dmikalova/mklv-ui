// The tz cookie tells the server the IANA time zone of the reader, so the
// server can pick the local day. The localday Go package reads it. Load the
// script before the site script:
//
//   <script src="/static/mklv-ui/js/tz.js?v=..." data-domain="keyforge.cards"></script>
//
// The script writes the cookie on each page load when the zone changed:
//
//   tz=<IANA zone name>; Domain=<data-domain>; Path=/; Max-Age=31536000;
//   SameSite=Lax; Secure
//
// - Domain applies only on data-domain and its subdomains, so every site of
//   the domain shares one cookie. On another host, such as localhost, the
//   cookie is for that host only.
// - Secure applies only on https.
// - The value is the zone name as it is. IANA names use only letters,
//   digits, "/", "_", "+" and "-", which a cookie can hold.
//
// globalThis.mklvTZ holds the result and the helpers:
//
// - zone: the zone of the browser, or "".
// - before: the zone in the cookie before the script ran, or undefined.
// - changed: true if the script wrote a new zone and the browser kept it.
// - read(), sync(), localDay(date) and reloadOnce(key).
//
// data-day is the local day that the server made the page for, as
// YYYY-MM-DD. If the script wrote a new zone and the local day of the reader
// is another day, it loads the page again at once, one time each day. The
// script runs in the head, so the reload comes before the page loads its
// images.
(() => {
  const script = document.currentScript;
  const domain = script?.dataset.domain || "";
  const day = script?.dataset.day || "";
  const name = script?.dataset.cookie || "tz";
  const maxLen = 64;

  // read returns the zone in the cookie, or undefined. Another site can
  // escape the name, so read compares the decoded name. Then the sites do
  // not write the cookie in turns.
  const read = () => {
    const prefix = name + "=";
    const raw = document.cookie.split("; ").find((p) => p.startsWith(prefix));
    if (raw === undefined) {
      return undefined;
    }
    const value = raw.slice(prefix.length);
    try {
      return decodeURIComponent(value);
    } catch {
      return value;
    }
  };

  // browserZone returns the IANA zone of the browser, or "".
  const browserZone = () => {
    try {
      return Intl.DateTimeFormat().resolvedOptions().timeZone || "";
    } catch {
      return "";
    }
  };

  // sync writes the zone of the browser to the cookie if it changed.
  const sync = () => {
    const zone = browserZone();
    const before = read();
    if (!zone || zone.length > maxLen || before === zone) {
      return { zone, before, changed: false };
    }
    let c = name + "=" + zone + "; Path=/; Max-Age=31536000; SameSite=Lax";
    const host = location.hostname;
    if (domain && (host === domain || host.endsWith("." + domain))) {
      c += "; Domain=" + domain;
    }
    if (location.protocol === "https:") {
      c += "; Secure";
    }
    document.cookie = c;
    return { zone, before, changed: read() === zone };
  };

  // localDay returns the local date as YYYY-MM-DD.
  const localDay = (d = new Date()) => d.toLocaleDateString("en-CA");

  // reloadOnce loads the page again, one time each local day for key. A
  // site calls it when the page was made for another zone, for example when
  // changed is true and the served day is not localDay(). It returns false
  // if it did not reload.
  const reloadOnce = (key) => {
    try {
      if (sessionStorage.getItem(key) === localDay()) {
        return false;
      }
      sessionStorage.setItem(key, localDay());
    } catch {
      return false;
    }
    location.reload();
    return true;
  };

  const result = sync();
  globalThis.mklvTZ = { ...result, read, sync, localDay, reloadOnce };

  if (day && result.changed && day !== localDay()) {
    reloadOnce("mklv-tz-reload");
  }
})();
