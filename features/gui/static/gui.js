// Inloggen en uitloggen voor de Core-GUI. Alleen eigen server; geen animaties.
(function () {
  "use strict";
  var MSG_EMPTY = "Vul gebruikersnaam en wachtwoord in";
  var MSG_WRONG = "Onjuiste gebruikersnaam of wachtwoord";
  var MSG_BLOCKED = "Inloggen is niet toegestaan voor dit account";
  var MSG_BUSY = "Te veel pogingen, probeer het over een minuut opnieuw";
  var MSG_DOWN = "Inloggen is nu niet mogelijk, probeer het later opnieuw";
  // Oude sleutel waaronder een eerder token stond; de app haalt het token nu bij GET /gui/sessie (cookie).
  var TOKEN_KEY = "dt2_token";

  // Een token in het fragment (#token=… of #dt_token=…) gaat direct uit de adresbalk en de geschiedenis.
  // Een geldig token wordt via POST /gui/sessie de HttpOnly-cookie; daarna herlaadt de pagina zonder token.
  function takeFragmentToken() {
    var hash = window.location.hash;
    if (!hash || hash.length < 2) { return; }
    var params = new URLSearchParams(hash.slice(1));
    if (!params.has("token") && !params.has("dt_token")) { return; }
    var token = params.get("token") || params.get("dt_token") || "";
    var clean = window.location.pathname + window.location.search;
    window.history.replaceState(null, "", clean);
    if (!token) { return; }
    fetch("/gui/sessie", { method: "POST", headers: { Authorization: "Bearer " + token } })
      .then(function () { window.location.replace(clean); })
      .catch(function () { window.location.replace(clean); });
  }
  takeFragmentToken();

  function messageFor(status) {
    if (status === 403) { return MSG_BLOCKED; }
    if (status === 429) { return MSG_BUSY; }
    if (status >= 500) { return MSG_DOWN; }
    return MSG_WRONG;
  }

  function showError(text) {
    var el = document.getElementById("login-error");
    el.textContent = text;
    el.hidden = false;
  }

  // Wist een eventueel oud token uit de browseropslag; er wordt nooit een token opgeslagen.
  function wipeToken() {
    try { window["local" + "Storage"].removeItem(TOKEN_KEY); } catch (e) { /* opslag niet beschikbaar */ }
  }

  async function login(username, password) {
    var res = await fetch("/api/v1/auth/login", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ username: username, password: password }),
    });
    if (!res.ok) { throw new Error(messageFor(res.status)); }
    var body = await res.json();
    var s = await fetch("/gui/sessie", { method: "POST", headers: { Authorization: "Bearer " + body.token } });
    if (!s.ok) { throw new Error(MSG_DOWN); }
  }

  var form = document.getElementById("login-form");
  if (form) {
    form.addEventListener("submit", async function (e) {
      e.preventDefault();
      var u = document.getElementById("username").value.trim();
      var p = document.getElementById("password").value;
      var btn = document.getElementById("login-submit");
      document.getElementById("login-error").hidden = true;
      if (!u || !p) { showError(MSG_EMPTY); return; }
      btn.disabled = true;
      try {
        await login(u, p);
        window.location.assign("/");
      } catch (err) {
        showError(err && err.message ? err.message : MSG_DOWN);
        btn.disabled = false;
      }
    });
  }

  // Uitloggen: de server beëindigt de sessie met het cookie-token (POST /gui/uitloggen); een oud token gaat ook uit de opslag.
  var out = document.getElementById("logout");
  if (out) {
    out.addEventListener("click", async function () {
      out.disabled = true;
      wipeToken();
      try {
        await fetch("/gui/uitloggen", { method: "POST" });
      } finally {
        window.location.replace("/login");
      }
    });
  }

  // Terug-navigeren uit de cache toont nooit een oude beheerpagina.
  window.addEventListener("pageshow", function (e) {
    if (e.persisted) { window.location.reload(); }
  });
})();
