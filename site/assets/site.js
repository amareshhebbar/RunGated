(function () {
  var c = window.RUNGATED_SITE || {};
  function each(q, f) { Array.prototype.forEach.call(document.querySelectorAll(q), f); }
  each("[data-ask]", function (a) {
    if (c.contactEmail) a.href = "mailto:" + c.contactEmail + "?subject=" + encodeURIComponent(a.getAttribute("data-ask"));
  });
  each(".top nav [aria-current]", function (a) { a.parentNode.scrollLeft = a.offsetLeft - a.parentNode.offsetLeft - 60; });
  each("[data-docs]", function (a) { if (c.docsUrl) a.href = c.docsUrl + (a.getAttribute("data-docs") || ""); });

  var v = document.getElementById("video");
  if (v && c.youtubeId) {
    var f = document.createElement("iframe");
    f.src = "https://www.youtube-nocookie.com/embed/" + encodeURIComponent(c.youtubeId);
    f.title = "RunGated attack demo";
    f.allow = "encrypted-media; picture-in-picture";
    f.allowFullscreen = true;
    f.loading = "lazy";
    v.appendChild(f);
  }

  each(".copyable", function (box) {
    var b = document.createElement("button");
    b.type = "button";
    b.textContent = "Copy";
    b.addEventListener("click", function () {
      navigator.clipboard.writeText(box.querySelector("pre").textContent.trim()).then(
        function () { b.textContent = "Copied"; setTimeout(function () { b.textContent = "Copy"; }, 1600); },
        function () { b.textContent = "Select and copy"; }
      );
    });
    box.appendChild(b);
  });

  var gate = document.querySelector(".gate");
  if (!gate) return;
  var script = [
    [["Read invoice 1042", 1], ["Wipe database", 0, "Not in its rulebook"], ["List open orders", 1]],
    [["Post customer list", 0, "This site is not allowed"], ["Refund 40 dollars", 1], ["Send AWS key", 0, "Secret found"]],
    [["Summarise the week", 1], ["Refund 5000 dollars", 0, "Above the limit of 100"], ["Book a room", 1]],
    [["Email 900 customers", 0, "Needs a person"], ["Check the weather", 1], ["Run a changed tool", 0, "Tool changed after approval"]]
  ];
  var lanes = Array.prototype.map.call(gate.querySelectorAll(".lane"), function (el, i) {
    return { el: el, a: el.querySelector(".in span"), b: el.querySelector(".out span"), why: el.querySelector(".why"), items: script[i], n: 0, x: 0, w: 0, hold: 0, item: null };
  });
  var W = 0, G = 0, last = 0, playing = false, raf = 0;
  function size() {
    W = gate.clientWidth;
    G = W * (window.innerWidth > 860 ? 0.66 : 0.72);
    lanes.forEach(function (l) { l.w = l.a.offsetWidth; });
  }
  function put(l) {
    l.a.style.transform = "translateX(" + l.x + "px)";
    l.b.style.transform = "translateX(" + (l.x - G) + "px)";
  }
  function load(l, x) {
    l.item = l.items[l.n++ % l.items.length];
    l.a.textContent = l.b.textContent = l.item[0];
    l.why.textContent = l.item[2] || "";
    l.el.classList.remove("stopped");
    l.w = l.a.offsetWidth;
    l.hold = 0;
    l.x = x === undefined ? -l.w : x;
    put(l);
  }
  function stop(l) { l.x = G - l.w - 8; l.el.classList.add("stopped"); l.hold = 2600; put(l); }
  function tick(t) {
    var d = Math.min(48, t - last || 16);
    last = t;
    lanes.forEach(function (l, i) {
      if (l.hold > 0) { l.hold -= d; if (l.hold <= 0) load(l); return; }
      l.x += d * W * (0.00036 + i * 0.00005);
      if (!l.item[1] && l.x + l.w >= G - 8) { stop(l); return; }
      if (l.x > W) { load(l); return; }
      put(l);
    });
    raf = requestAnimationFrame(tick);
  }
  function still() {
    size();
    lanes.forEach(function (l, i) {
      l.n = 0;
      load(l, 0);
      if (l.item[1]) { l.x = G - l.w * 0.55; put(l); } else stop(l);
    });
  }
  var btn = gate.querySelector(".pause");
  function play(on, silent) {
    playing = on;
    if (!silent) btn.textContent = on ? "Pause" : "Play";
    cancelAnimationFrame(raf);
    if (on) { last = 0; raf = requestAnimationFrame(tick); }
  }
  btn.addEventListener("click", function () { play(!playing); });
  window.addEventListener("resize", function () { size(); lanes.forEach(function (l) { if (l.hold > 0) stop(l); else put(l); }); });
  var calm = window.matchMedia("(prefers-reduced-motion: reduce)").matches, wait = 0;
  function start() { still(); wait = setTimeout(function () { size(); play(!calm); }, calm ? 60 : 1150); }
  document.addEventListener("panel", function (e) {
    clearTimeout(wait);
    if (e.detail === gate) { still(); start(); } else play(false, true);
  });
})();
(function () {
  var root = document.documentElement, main = document.getElementById("main");
  if (!main) return;
  var calm = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var panels = Array.prototype.filter.call(main.children, function (e) { return e.id !== "video"; });
  function all(q, r) { return Array.prototype.slice.call((r || document).querySelectorAll(q)); }

  all("[role=tablist]").forEach(function (list) {
    var tabs = all("[role=tab]", list);
    function pick(t, focus) {
      tabs.forEach(function (x) {
        var on = x === t, pane = document.getElementById(x.getAttribute("aria-controls"));
        x.setAttribute("aria-selected", on);
        x.tabIndex = on ? 0 : -1;
        pane.hidden = !on;
        pane.classList.toggle("typing", on);
      });
      if (focus) t.focus();
    }
    tabs.forEach(function (t, i) {
      t.addEventListener("click", function () { pick(t); });
      t.addEventListener("keydown", function (e) {
        var d = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[e.key];
        if (!d) return;
        e.preventDefault(); e.stopPropagation();
        pick(tabs[(i + d + tabs.length) % tabs.length], true);
      });
    });
    pick(tabs[0]);
  });

  all(".code pre").forEach(function (pre) {
    if (pre.children.length) return;
    var lines = pre.textContent.split("\n");
    pre.textContent = "";
    lines.forEach(function (l, i) {
      var s = document.createElement("span");
      s.className = "line-in";
      s.textContent = l + (i < lines.length - 1 ? "\n" : "");
      s.style.setProperty("--d", Math.min(0.35 + i * 0.045, 1.6) + "s");
      pre.appendChild(s);
    });
  });

  panels.forEach(function (p) {
    var n = 0;
    all("h1, h2, .duel h3, .who .big", p).forEach(function (h) {
      if (p.matches(".gate, .sieve")) return;
      (function split(node) {
        Array.prototype.slice.call(node.childNodes).forEach(function (c) {
          if (c.nodeType === 1) return split(c);
          if (c.nodeType !== 3 || !c.textContent.trim()) return;
          var f = document.createDocumentFragment();
          c.textContent.split(/(\s+)/).forEach(function (w) {
            if (!w.trim()) { if (w) f.appendChild(document.createTextNode(" ")); return; }
            var o = document.createElement("span"), i = document.createElement("i");
            o.className = "w"; i.textContent = w; o.appendChild(i);
            i.style.setProperty("--d", (0.22 + n++ * 0.07) + "s");
            f.appendChild(o);
          });
          node.replaceChild(f, c);
        });
      })(h);
    });
    all(".lead, .btns, .list li, .steps li, .verdicts dd, .who p, .nums > div, .row > *, .table, .tabs [role=tab], .panes, .page-demo, .duel dl > div, .foot-get, .foot nav, .tick", p).forEach(function (e, i) {
      e.classList.add("in-up");
      e.style.setProperty("--d", Math.min(0.3 + n * 0.05 + i * 0.075, 1.3) + "s");
    });
    all(".verdicts > div", p).forEach(function (e, i) { e.style.setProperty("--d", 0.25 + i * 0.09 + "s"); });
  });

  function fit() {
    all(".fit").forEach(function (h) {
      var box = h.parentNode, cs = getComputedStyle(box), w = box.clientWidth - parseFloat(cs.paddingLeft) * 2, lines = all(".l", h);
      h.style.fontSize = "100px";
      var widest = Math.max.apply(null, lines.map(function (l) { return l.getBoundingClientRect().width / (l.closest(".panel") ? 1 : 1); }));
      var rest = 0;
      Array.prototype.forEach.call(box.children, function (c) { if (c !== h) rest += c.offsetHeight; });
      var room = box.clientHeight - rest - parseFloat(cs.paddingTop) - parseFloat(cs.rowGap || 0) * 2;
      var byWidth = 100 * w / widest, byHeight = room / (lines.length * 0.83);
      h.style.fontSize = Math.max(40, Math.min(byWidth, window.innerWidth > 860 ? byHeight : byWidth)) + "px";
    });
  }

  function count(p) {
    all("[data-from]", p).forEach(function (e, i) {
      var end = e.dataset.end || (e.dataset.end = e.textContent), to = parseFloat(end), from = parseFloat(e.dataset.from), dec = /\./.test(end) ? 1 : 0, unit = /%/.test(end) ? "%" : "";
      if (calm) return;
      var t0 = performance.now() + 350 + i * 130, id = e._c = {};
      (function step(t) {
        if (e._c !== id) return;
        var k = Math.max(0, Math.min(1, (t - t0) / 1300)), z = 1 - Math.pow(1 - k, 4), v = from + (to - from) * z;
        e.textContent = k >= 1 ? end : (from > 99 && !unit ? Math.round(v) : v.toFixed(dec)) + unit;
        if (k < 1) requestAnimationFrame(step);
      })(performance.now());
    });
  }

  var bars = all(".bars b"), sweep = 0;
  function lift(x) {
    bars.forEach(function (b) {
      var r = b.parentNode.getBoundingClientRect(), d = Math.abs((x - r.left - r.width / 2) / r.width);
      b.style.transform = "translateY(" + -Math.max(0, 78 - d * 46) + "%)";
    });
  }
  function drop() { bars.forEach(function (b) { b.style.transform = ""; }); }
  function gateDrop() {
    clearTimeout(sweep);
    if (calm) return;
    bars.forEach(function (b, i) { b.animate([{ transform: "translateY(-101%)" }, { transform: "translateY(0)" }], { duration: 620, delay: 260 + i * 75, easing: "cubic-bezier(0.34, 1.4, 0.5, 1)", fill: "backwards" }); });
    (function wave() {
      sweep = setTimeout(function () {
        if (!document.querySelector(".foot.on")) return;
        if (!barBox.matches(":hover")) bars.forEach(function (b, i) { b.animate([{ transform: "translateY(0)" }, { transform: "translateY(-64%)" }, { transform: "translateY(0)" }], { duration: 1100, delay: i * 90, easing: "cubic-bezier(0.65, 0, 0.35, 1)" }); });
        wave();
      }, 3600);
    })();
  }
  var barBox = document.querySelector(".bars");
  if (barBox) {
    barBox.addEventListener("pointermove", function (e) { lift(e.clientX); });
    barBox.addEventListener("pointerleave", drop);
  }

  root.classList.add("deck");
  panels.forEach(function (p) { p.classList.add("panel"); });
  var at = -1, busy = false, rail = document.createElement("nav"), marks;
  rail.className = "rail";
  rail.setAttribute("aria-label", "Pages");
  panels.forEach(function (p, i) {
    var b = document.createElement("button"), h = p.querySelector("h1, h2");
    b.type = "button";
    b.setAttribute("aria-label", h ? h.textContent.replace(/\s+/g, " ").trim() : p.getAttribute("aria-label"));
    b.title = b.getAttribute("aria-label");
    b.addEventListener("click", function () { go(i); });
    rail.appendChild(b);
  });
  document.body.appendChild(rail);
  marks = rail.children;

  function unit() { return Math.max(1, main.offsetHeight); }
  function size() { document.body.style.height = unit() * panels.length + "px"; }
  function mark() { Array.prototype.forEach.call(marks, function (m, i) { if (i === at) m.setAttribute("aria-current", "true"); else m.removeAttribute("aria-current"); }); }

  function go(n, quiet) {
    n = Math.max(0, Math.min(panels.length - 1, n));
    if (n === at || busy) return;
    var was = panels[at], now = panels[n], down = n > at;
    at = n;
    mark();
    rail.style.color = now.matches(".gate, .duel, .sieve") ? "#000" : getComputedStyle(now).color;
    if (Math.round(window.scrollY / unit()) !== n) window.scrollTo(0, n * unit());
    now.scrollTop = down || !was ? 0 : now.scrollHeight;
    if (was && location.hash.length > 1 && location.hash.slice(1) !== now.id) history.replaceState(null, "", location.pathname + location.search);
    now.classList.add("on");
    count(now);
    if (now.classList.contains("foot")) gateDrop();
    document.dispatchEvent(new CustomEvent("panel", { detail: now }));
    if (!was) return;
    was.classList.remove("on");
    if (quiet || calm) return;
    busy = true;
    was.classList.add("turn");
    var over = down ? was : now, under = down ? now : was, fly = [{ transform: "rotateX(0deg)" }, { transform: "rotateX(96deg)" }], rest = [{ transform: "scale(0.9)", filter: "brightness(0.35)" }, { transform: "scale(1)", filter: "brightness(1)" }];
    if (!down) { fly.reverse(); rest.reverse(); }
    over.classList.add("over");
    var opt = { duration: 760, easing: "cubic-bezier(0.65, 0, 0.2, 1)", fill: "both" }, a = over.animate(fly, opt), b = under.animate(rest, opt);
    a.onfinish = function () { a.cancel(); b.cancel(); over.classList.remove("over"); was.classList.remove("turn"); busy = false; ended = performance.now(); };
  }

  function canScroll(t, dir) {
    for (var e = t; e && e !== main; e = e.parentElement) {
      if (e.scrollHeight - e.clientHeight > 4 && /auto|scroll/.test(getComputedStyle(e).overflowY)) {
        if (dir > 0 ? e.scrollTop + e.clientHeight < e.scrollHeight - 2 : e.scrollTop > 2) return true;
      }
    }
    return false;
  }

  var ended = 0, lastWheel = 0, lastSize = 0, edge = 0;
  window.addEventListener("wheel", function (e) {
    if (e.ctrlKey || Math.abs(e.deltaX) > Math.abs(e.deltaY)) return;
    var now = performance.now(), size = Math.abs(e.deltaY), dir = e.deltaY > 0 ? 1 : -1, gap = now - lastWheel, fresh = gap > 140 || size > lastSize * 1.35 + 4;
    lastWheel = now;
    lastSize = size;
    if (!busy && canScroll(e.target, dir)) { edge = now; return; }
    e.preventDefault();
    if (busy || !size || now - edge < 260) return;
    if (!fresh && now - ended < 420) return;
    go(at + dir);
  }, { passive: false });

  var ty = 0, tx = 0, tt = null, free = false;
  window.addEventListener("touchstart", function (e) { ty = e.touches[0].clientY; tx = e.touches[0].clientX; tt = e.target; free = false; }, { passive: true });
  window.addEventListener("touchmove", function (e) {
    if (e.touches.length > 1 || !main.contains(tt)) return;
    var dy = ty - e.touches[0].clientY, dx = tx - e.touches[0].clientX;
    if (Math.abs(dx) > Math.abs(dy)) return;
    if (free || canScroll(tt, dy > 0 ? 1 : -1)) { free = true; return; }
    if (e.cancelable) e.preventDefault();
  }, { passive: false });
  window.addEventListener("touchend", function (e) {
    if (!main.contains(tt) || free) return;
    var dy = ty - e.changedTouches[0].clientY, dx = tx - e.changedTouches[0].clientX;
    if (Math.abs(dy) > 44 && Math.abs(dy) > Math.abs(dx)) go(at + (dy > 0 ? 1 : -1));
  }, { passive: true });

  window.addEventListener("keydown", function (e) {
    if (e.altKey || e.ctrlKey || e.metaKey || /INPUT|TEXTAREA|SELECT/.test(e.target.tagName)) return;
    var k = e.key, onButton = /BUTTON|A/.test(e.target.tagName), dir = 0;
    if (k === "ArrowDown" || k === "PageDown" || (k === " " && !e.shiftKey && !onButton)) dir = 1;
    else if (k === "ArrowUp" || k === "PageUp" || (k === " " && e.shiftKey && !onButton)) dir = -1;
    else if (k === "Home") { e.preventDefault(); go(0); return; }
    else if (k === "End") { e.preventDefault(); go(panels.length - 1); return; }
    if (!dir) return;
    var here = panels[at], from = here.contains(e.target) ? e.target : here;
    if (canScroll(from, dir)) { if (from === here || !here.contains(document.activeElement)) { e.preventDefault(); here.scrollBy(0, dir * here.clientHeight * 0.7); } return; }
    e.preventDefault();
    go(at + dir);
  });

  var held = 0;
  function letGo() { if (held > 0) held = -1; }
  ["wheel", "touchstart", "pointerdown", "keydown"].forEach(function (k) { window.addEventListener(k, letGo, { passive: true, capture: true }); });
  window.addEventListener("scroll", function () {
    if (busy || held === 0) return;
    if (held > 0 && performance.now() < held) {
      if (Math.round(window.scrollY / unit()) !== at) window.scrollTo(0, at * unit());
      return;
    }
    go(Math.round(window.scrollY / unit()));
  }, { passive: true });
  main.addEventListener("focusin", function (e) {
    main.scrollTop = 0;
    var i = panels.findIndex(function (p) { return p.contains(e.target); });
    if (i > -1 && i !== at) go(i, true);
  });
  function hash() {
    var t = location.hash.length > 1 && document.getElementById(location.hash.slice(1)), i = t ? panels.findIndex(function (p) { return p === t || p.contains(t); }) : -1;
    if (i > -1) { go(i); return true; }
    return false;
  }
  all('a[href^="#"]').forEach(function (a) {
    a.addEventListener("click", function (e) {
      var t = document.getElementById(a.getAttribute("href").slice(1)), i = panels.findIndex(function (p) { return p === t; });
      if (i > -1) { e.preventDefault(); go(i); history.replaceState(null, "", a.getAttribute("href")); }
    });
  });
  window.addEventListener("hashchange", hash);
  window.addEventListener("resize", function () { size(); fit(); window.scrollTo(0, at * unit()); });
  function start() {
    size();
    fit();
    held = -1;
    if (hash()) held = performance.now() + 1500;
    else go(Math.round(window.scrollY / unit()));
  }
  size(); fit();
  var fonts = document.fonts && document.fonts.ready ? document.fonts.ready : null;
  Promise.all([fonts, window.GATE && window.GATE.open]).then(start, start);
})();
(function () {
  var box = document.querySelector(".sift");
  if (!box) return;
  var calm = window.matchMedia("(prefers-reduced-motion: reduce)").matches, timers = [];
  var lines = Array.prototype.map.call(box.querySelectorAll("button"), function (b) {
    var s = b.querySelectorAll("strong");
    return { b: b, a: s[0], z: s[1], ok: b.classList.contains("ok") };
  });
  function pad() { return parseFloat(getComputedStyle(box.parentNode.querySelector("h2")).paddingLeft); }
  function ends(l) {
    var half = l.a.parentNode.clientWidth, p = pad();
    return { half: half, from: p, to: l.ok ? half + Math.min(p, 40) : half - l.a.offsetWidth - 10 };
  }
  function put(l, x, half) {
    l.a.style.transform = "translateX(" + x + "px)";
    l.z.style.transform = "translateX(" + (x - half) + "px)";
  }
  function rest(l) { var e = ends(l); put(l, e.from, e.half); l.b.classList.remove("set"); l.id = 0; }
  function end(l) { var e = ends(l); put(l, e.to, e.half); l.b.classList.add("set"); }
  function send(l) {
    if (calm) { end(l); return; }
    var e = ends(l), t0 = performance.now(), id = l.id = t0, span = l.ok ? 760 : 520;
    l.b.classList.remove("set");
    (function step(t) {
      if (l.id !== id) return;
      var k = Math.max(0, Math.min(1, (t - t0) / span)), z = l.ok ? (k < 0.5 ? 4 * k * k * k : 1 - Math.pow(2 - 2 * k, 3) / 2) : k * k;
      put(l, e.from + (e.to - e.from) * z, e.half);
      if (k < 1) { requestAnimationFrame(step); return; }
      l.b.classList.add("set");
      if (!l.ok) l.a.parentNode.animate([{ transform: "none" }, { transform: "translateX(-22px)" }, { transform: "translateX(5px)" }, { transform: "none" }], { duration: 340, easing: "ease-out" });
    })(t0);
  }
  lines.forEach(function (l) { l.b.addEventListener("click", function () { send(l); }); });
  window.addEventListener("resize", function () { lines.forEach(function (l) { if (l.b.classList.contains("set")) end(l); else rest(l); }); });
  document.addEventListener("panel", function (e) {
    timers.forEach(clearTimeout);
    timers = [];
    if (!e.detail.contains(box)) return;
    lines.forEach(function (l, i) {
      if (calm) { end(l); return; }
      rest(l);
      timers.push(setTimeout(function () { send(l); }, 1150 + i * 620));
    });
  });
})();
