// Thema en menu's van de stijlgids. Gewone JavaScript, geen bibliotheken, geen netwerk.
(function () {
  "use strict";
  var KEY = "fosyx-theme"; // dezelfde sleutel als de UI-bibliotheek
  var root = document.documentElement;

  function stored() {
    try { return localStorage.getItem(KEY); } catch (e) { return null; }
  }
  function systemDark() {
    return typeof matchMedia === "function" && matchMedia("(prefers-color-scheme: dark)").matches;
  }
  function choose() {
    var s = stored();
    if (s === "light" || s === "dark") return s;
    return systemDark() ? "dark" : "light";
  }
  function apply(theme) {
    root.dataset.fosyxTheme = theme;
    var btn = document.querySelector("[data-sg-theme-toggle]");
    if (!btn) return;
    btn.setAttribute("aria-pressed", theme === "dark" ? "true" : "false");
    btn.textContent = theme === "dark" ? "Licht thema" : "Donker thema";
  }
  apply(choose());

  function toggle() {
    var next = root.dataset.fosyxTheme === "dark" ? "light" : "dark";
    try { localStorage.setItem(KEY, next); } catch (e) { /* opslag niet beschikbaar */ }
    apply(next);
  }

  function items(menu) {
    return Array.prototype.slice.call(menu.querySelectorAll(".fx-menu-item:not([disabled])"));
  }
  function setOpen(menu, open, focusFirst) {
    var btn = menu.querySelector(".fx-menu-button");
    var panel = menu.querySelector(".fx-menu-panel");
    panel.hidden = !open;
    btn.setAttribute("aria-expanded", open ? "true" : "false");
    if (open && focusFirst) { var list = items(menu); if (list[0]) list[0].focus(); }
  }
  function isOpen(menu) { return !menu.querySelector(".fx-menu-panel").hidden; }
  function nextIndex(key, current, count) {
    if (count === 0) return -1;
    if (key === "ArrowDown") return current < 0 ? 0 : (current + 1) % count;
    if (key === "ArrowUp") return current <= 0 ? count - 1 : current - 1;
    if (key === "Home") return 0;
    if (key === "End") return count - 1;
    return current;
  }

  function wireMenu(menu) {
    var btn = menu.querySelector(".fx-menu-button");
    btn.addEventListener("click", function () { setOpen(menu, !isOpen(menu), false); });
    menu.addEventListener("keydown", function (ev) {
      if (!isOpen(menu)) {
        if (ev.key === "ArrowDown" && ev.target === btn) { ev.preventDefault(); setOpen(menu, true, true); }
        return;
      }
      if (ev.key === "Escape") { ev.preventDefault(); setOpen(menu, false, false); btn.focus(); return; }
      var list = items(menu);
      var cur = list.indexOf(document.activeElement);
      var next = nextIndex(ev.key, cur, list.length);
      if (next !== cur && next >= 0) { ev.preventDefault(); list[next].focus(); }
    });
    menu.addEventListener("focusout", function (ev) {
      if (ev.relatedTarget && !menu.contains(ev.relatedTarget)) setOpen(menu, false, false);
    });
    menu.querySelectorAll(".fx-menu-item").forEach(function (it) {
      it.addEventListener("click", function () { setOpen(menu, false, false); btn.focus(); });
    });
  }

  document.addEventListener("DOMContentLoaded", function () {
    apply(choose());
    var t = document.querySelector("[data-sg-theme-toggle]");
    if (t) t.addEventListener("click", toggle);
    document.querySelectorAll("[data-sg-menu]").forEach(wireMenu);
    var toggleBtn = document.querySelector(".fx-nav-toggle");
    if (toggleBtn) toggleBtn.addEventListener("click", function () {
      var nav = document.querySelector(".sg-nav");
      if (nav) nav.hidden = !nav.hidden;
    });
  });
  document.addEventListener("click", function (ev) {
    document.querySelectorAll("[data-sg-menu]").forEach(function (m) {
      if (isOpen(m) && !m.contains(ev.target)) setOpen(m, false, false);
    });
  });
})();
