// Injected into every page of moa's Browser pane, before the page's own
// scripts. It answers moa's requests (snapshot, click, fill, pick) and
// reports what the user should see in moa (address, title, console errors).
// Messages go to the host as JSON strings: WebView2's chrome.webview on
// Windows, a WKScriptMessageHandler named "moa" on macOS.
(() => {
  if (window.__moa) return;
  const host =
    (window.chrome && window.chrome.webview && ((m) => window.chrome.webview.postMessage(m))) ||
    (window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.moa && ((m) => window.webkit.messageHandlers.moa.postMessage(m))) ||
    null;
  const send = (o) => {
    try {
      if (host && window.top === window) host(JSON.stringify(o));
    } catch (_) {
      /* the host went away */
    }
  };

  // ---- address and title ----
  const nav = () => send({ t: "nav", url: location.href, title: document.title });
  for (const k of ["pushState", "replaceState"]) {
    const orig = history[k];
    history[k] = function (...a) {
      const r = orig.apply(this, a);
      setTimeout(nav, 0);
      return r;
    };
  }
  addEventListener("popstate", nav);
  addEventListener("hashchange", nav);
  addEventListener("DOMContentLoaded", () => {
    nav();
    new MutationObserver(nav).observe(document.querySelector("title") || document.head || document.documentElement, { childList: true, subtree: true, characterData: true });
  });

  // ---- console errors ----
  const clip = (s, n) => (s.length > n ? s.slice(0, n) + "…" : s);
  const show = (v) => {
    if (v instanceof Error) return v.stack || String(v);
    if (typeof v === "string") return v;
    try {
      return JSON.stringify(v);
    } catch (_) {
      return String(v);
    }
  };
  const report = (level, parts) => send({ t: "console", level, text: clip(parts.map(show).join(" "), 4000), url: location.href });
  for (const level of ["error", "warn"]) {
    const orig = console[level];
    console[level] = function (...a) {
      report(level, a);
      return orig.apply(this, a);
    };
  }
  addEventListener("error", (e) => report("error", [e.error || `${e.message} (${e.filename}:${e.lineno})`]));
  addEventListener("unhandledrejection", (e) => report("error", ["Unhandled rejection:", e.reason]));

  // ---- snapshot, click, fill ----
  // Controls are numbered in the last snapshot; a ref is that number or a
  // CSS selector.
  let refs = [];
  const visible = (el) => {
    const r = el.getBoundingClientRect();
    const s = getComputedStyle(el);
    return r.width > 0 && r.height > 0 && s.visibility !== "hidden" && s.display !== "none";
  };
  const nameOf = (el) =>
    clip(
      (el.getAttribute("aria-label") || el.innerText || el.value || el.getAttribute("placeholder") || el.getAttribute("title") || el.getAttribute("alt") || el.getAttribute("name") || "")
        .replace(/\s+/g, " ")
        .trim(),
      80,
    );
  const roleOf = (el) => {
    const r = el.getAttribute("role");
    if (r) return r;
    const t = el.tagName.toLowerCase();
    if (t === "a") return "link";
    if (t === "input") return (el.getAttribute("type") || "text").toLowerCase() === "checkbox" ? "checkbox" : el.type === "radio" ? "radio" : el.type === "submit" || el.type === "button" ? "button" : "textbox";
    if (t === "textarea") return "textbox";
    if (t === "select") return "select";
    return t;
  };
  function snapshot() {
    refs = [...document.querySelectorAll('a[href], button, input:not([type=hidden]), textarea, select, [role=button], [role=link], [role=tab], [role=menuitem], [role=checkbox], [contenteditable=""], [contenteditable=true]')].filter(visible);
    const text = clip((document.body ? document.body.innerText : "").replace(/\n{3,}/g, "\n\n").trim(), 12000);
    const controls = refs.map((el, i) => {
      const extra = el.tagName === "INPUT" || el.tagName === "TEXTAREA" ? ` value=${JSON.stringify(clip(el.value || "", 60))}` : el.tagName === "A" ? ` -> ${el.getAttribute("href")}` : "";
      return `[${i + 1}] ${roleOf(el)} ${JSON.stringify(nameOf(el))}${extra}${el.disabled ? " (disabled)" : ""}`;
    });
    return `Title: ${document.title}\nURL: ${location.href}\n\n${text}\n\nControls:\n${controls.join("\n") || "(none)"}`;
  }
  const find = (ref) => {
    const n = Number(ref);
    if (Number.isInteger(n) && n > 0) {
      const el = refs[n - 1];
      if (!el || !el.isConnected) throw new Error(`no control [${ref}]: take a new snapshot`);
      return el;
    }
    const el = document.querySelector(ref);
    if (!el) throw new Error(`nothing matches ${ref}`);
    return el;
  };
  function click(ref) {
    const el = find(ref);
    el.scrollIntoView({ block: "center", inline: "center" });
    el.focus && el.focus();
    el.click();
    return `clicked ${roleOf(el)} ${JSON.stringify(nameOf(el))}`;
  }
  function fill(ref, value) {
    const el = find(ref);
    el.scrollIntoView({ block: "center" });
    el.focus && el.focus();
    if (el.tagName === "SELECT") {
      const opt = [...el.options].find((o) => o.value === value || o.text.trim() === value);
      if (!opt) throw new Error(`no option ${JSON.stringify(value)}`);
      el.value = opt.value;
    } else if (el.isContentEditable) {
      el.textContent = value;
    } else {
      // Set through the prototype's setter, so frameworks that track the
      // value (React) see the change as typing.
      const proto = el.tagName === "TEXTAREA" ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
      const setter = Object.getOwnPropertyDescriptor(proto, "value").set;
      setter.call(el, value);
    }
    el.dispatchEvent(new Event("input", { bubbles: true }));
    el.dispatchEvent(new Event("change", { bubbles: true }));
    return `filled ${roleOf(el)} ${JSON.stringify(nameOf(el))}`;
  }

  // ---- pick an element (design mode) ----
  let picking = null;
  const cssPath = (el) => {
    if (el.id) return `#${CSS.escape(el.id)}`;
    const parts = [];
    for (let e = el; e && e.nodeType === 1 && e !== document.documentElement; e = e.parentElement) {
      if (e.id) {
        parts.unshift(`#${CSS.escape(e.id)}`);
        break;
      }
      let part = e.tagName.toLowerCase();
      const cls = [...e.classList].filter((c) => /^[a-zA-Z_-][\w-]*$/.test(c)).slice(0, 2);
      if (cls.length) part += "." + cls.join(".");
      const sibs = e.parentElement ? [...e.parentElement.children].filter((s) => s.tagName === e.tagName) : [];
      if (sibs.length > 1) part += `:nth-of-type(${sibs.indexOf(e) + 1})`;
      parts.unshift(part);
    }
    return parts.join(" > ");
  };
  // An element's opening tag alone, as "<div class=\"x\" />".
  const shallow = (e) => {
    const attrs = [...e.attributes].filter((a) => a.name !== "style").slice(0, 4).map((a) => ` ${a.name}="${clip(a.value, 60)}"`).join("");
    return `<${e.tagName.toLowerCase()}${attrs} />`;
  };
  // The picked element among its neighbours (two each side), marked, so the
  // agent can tell where it sits.
  const siblingsOf = (el) => {
    const all = el.parentElement ? [...el.parentElement.children] : [el];
    const i = all.indexOf(el);
    return all
      .slice(Math.max(0, i - 2), i + 3)
      .map((e) => (e === el ? `<!-- SELECTED -->${clip(e.outerHTML, 600)}` : shallow(e)))
      .join("\n");
  };
  const STYLES = ["display", "position", "width", "height", "margin", "padding", "color", "background-color", "font-family", "font-size", "font-weight", "line-height", "border", "border-radius", "gap", "flex-direction", "justify-content", "align-items"];
  function pickStart() {
    if (picking) return "picking";
    const box = document.createElement("div");
    box.style.cssText = "position:fixed;z-index:2147483647;pointer-events:none;border:2px solid #4f8cff;background:rgba(79,140,255,.12);border-radius:2px;transition:all .05s";
    document.documentElement.appendChild(box);
    const over = (e) => {
      const r = e.target.getBoundingClientRect();
      Object.assign(box.style, { left: r.left + "px", top: r.top + "px", width: r.width + "px", height: r.height + "px" });
    };
    const done = (e) => {
      e.preventDefault();
      e.stopPropagation();
      const el = e.target;
      const r = el.getBoundingClientRect();
      const cs = getComputedStyle(el);
      const styles = {};
      for (const k of STYLES) styles[k] = cs.getPropertyValue(k);
      const attributes = {};
      for (const a of el.attributes) if (a.name !== "style") attributes[a.name] = clip(a.value, 300);
      pickStop();
      send({
        t: "pick", url: location.href, selector: cssPath(el), tag: el.tagName.toLowerCase(), attributes,
        text: clip((el.innerText || el.textContent || "").trim(), 600), html: clip(el.outerHTML, 4000), siblings: siblingsOf(el),
        styles, rect: { x: r.left, y: r.top, width: r.width, height: r.height }, dpr: devicePixelRatio,
      });
    };
    const key = (e) => {
      if (e.key === "Escape") {
        pickStop();
        send({ t: "pick", cancelled: true });
      }
    };
    addEventListener("mouseover", over, true);
    addEventListener("click", done, true);
    addEventListener("keydown", key, true);
    picking = () => {
      removeEventListener("mouseover", over, true);
      removeEventListener("click", done, true);
      removeEventListener("keydown", key, true);
      box.remove();
    };
    return "picking";
  }
  function pickStop() {
    if (picking) picking();
    picking = null;
    return "stopped";
  }

  // ---- requests from moa ----
  const actions = { snapshot, click, fill, pickStart, pickStop };
  window.__moa = {
    run(id, action, args) {
      let msg;
      try {
        const f = actions[action];
        if (!f) throw new Error(`unknown action ${action}`);
        msg = { t: "result", id, ok: true, value: String(f(...(args || []))) };
      } catch (e) {
        msg = { t: "result", id, ok: false, value: String((e && e.message) || e) };
      }
      send(msg);
    },
  };
})();
