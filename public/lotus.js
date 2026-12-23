// Lotus Vegan's one script, loaded after GoFastr's colour-scheme bootstrap.
(() => {
  const root = document.documentElement;

  // Carry a colour scheme saved by the old site ("lotus-theme") over to
  // GoFastr's key, once. A visitor who already chose under the new key
  // keeps that choice.
  try {
    const legacy = localStorage.getItem("lotus-theme");
    if (legacy !== null) {
      localStorage.removeItem("lotus-theme");
      if (!localStorage.getItem("gofastr.colorScheme") && (legacy === "light" || legacy === "dark")) {
        if (window.__gofastr_colorScheme) window.__gofastr_colorScheme.set(legacy);
        else localStorage.setItem("gofastr.colorScheme", legacy);
      }
    }
  } catch (_) {}

  // The menu page filters as you type; keep its address on the same search,
  // so a refresh, a shared link or Back shows it again. The entry is
  // replaced: a letter typed is not a new page.
  document.addEventListener("input", (e) => {
    if (e.target?.id !== "menu-search" || location.pathname !== "/menu") return;
    const url = new URL(location.href);
    const words = e.target.value.trim();
    if (words) url.searchParams.set("q", words);
    else url.searchParams.delete("q");
    window.__gofastr?._pushURL?.(url.pathname + url.search, { replace: true });
  });

  // The home page used to hold the whole menu; its bookmarks to a category
  // ("/#menu-appetizers") or the allergy note now belong to the menu page.
  const old = location.hash.slice(1);
  if (location.pathname === "/" && /^(menu-|allergy-note$)/.test(old)) {
    window.addEventListener("load", () => {
      if (!document.getElementById(old)) window.__gofastr?.navigate?.("/menu#" + old, { replace: true });
    });
  }

  // A link to a dish ("/menu#dish-raw-pasta") marks it on the menu and moves
  // the focus there. Scrolling to it is the browser's and GoFastr's part.
  const pick = () => {
    const id = location.hash.slice(1);
    const dish = id.startsWith("dish-") ? document.getElementById(id) : null;
    document.querySelectorAll("[data-picked]").forEach((el) => el !== dish && el.removeAttribute("data-picked"));
    if (!dish) return;
    dish.setAttribute("data-picked", "");
    dish.tabIndex = -1;
    dish.focus({ preventScroll: true });
  };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", pick);
  else pick();
  window.addEventListener("hashchange", pick);
  window.addEventListener("gofastr:navigate", () => requestAnimationFrame(pick));

  // Keep the browser chrome colour in step with the page.
  const meta = document.querySelector('meta[name="theme-color"]');
  const sync = () => {
    meta?.setAttribute("content", root.getAttribute("data-color-scheme") === "dark" ? "#0a1711" : "#f5f0e5");
  };
  sync();
  new MutationObserver(sync).observe(root, { attributes: true, attributeFilter: ["data-color-scheme"] });
})();
