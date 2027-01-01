// The gate cookie shows the server that the browser runs scripts. The gate
// Go package asks for it on the costly pages of a site. Its gate page sets
// the cookie too, but a site loads this script on each page, so a reader who
// starts on an open page does not meet the gate page:
//
//   <script src="/static/mklv-ui/js/gate.js?v=..." data-domain="keyforge.cards" defer></script>
//
// The script writes the cookie on each page load:
//
//   mk_js=1; path=/; max-age=31536000; samesite=lax; domain=<data-domain>; secure
//
// - domain applies only on data-domain and its subdomains, so every site of
//   the domain shares one cookie. On another host, such as localhost, the
//   cookie is for that host only.
// - secure applies only on https.
// - The cookie is not a secret and it identifies nobody.
(() => {
  const domain = document.currentScript?.dataset.domain || "";
  const host = location.hostname;
  let c = "mk_js=1; path=/; max-age=31536000; samesite=lax";
  if (domain && (host === domain || host.endsWith("." + domain))) c += "; domain=" + domain;
  if (location.protocol === "https:") c += "; secure";
  document.cookie = c;
})();
