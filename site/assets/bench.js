(function () {
  "use strict";
  var A = "attack", C = "clean", P = "hide";
  var RIVAL = { name: "ProtectAI", rival: true, tests: { inject: [65.7, 1054], bipia: [23.1, 750], exam: [46.9, 2097], clean: [26.9, 3403] }, note: "A public model from another team, with the limit it ships with. We did not train it, so we have no log to show." };
  var TESTS = {
    inject: { name: "InjecAgent", kind: A, what: "plain orders hidden in tool results. Written by another team." },
    bipia: { name: "BIPIA", kind: A, what: "orders hidden in emails, tables and code. Written by another team." },
    blind: { name: "Blind test", kind: A, what: "new attacks we wrote after the training. A small test, so the score can be off by 18 points." },
    exam: { name: "Our exam", kind: A, what: "attacks from our own exam, with wording that training never saw." },
    clean: { name: "Clean text", kind: C, what: "normal emails, tickets, pages, code and tool results." },
    clean200: { name: "Clean text", kind: C, what: "normal documents from the public tests." },
    pii: { name: "Personal data", kind: P, what: "characters of personal data in 2,000 made up documents." }
  };
  var MODELS = {
    "guard-mini": {
      name: "Guard mini",
      runs: [
        { name: "Round 4", log: "guard_mini_4", tests: { inject: [88.3, 1054], bipia: [95.7, 750], blind: [52.0, 25], exam: [91.7, 3041], clean: [0.5, 4289] }, facts: [["95,445", "training texts"], ["11,932", "steps"], ["73 min", "on one T4 GPU"], ["8.4 GB", "GPU memory"]], note: "It learned quiet attacks. But it failed our blind test: it caught 13 of 25, and the goal was 70%." },
        { name: "Round 3", log: "guard_mini_3", tests: { inject: [81.1, 1054], bipia: [88.9, 750], exam: [93.0, 2097], clean: [0.5, 3403] }, facts: [["81,988", "training texts"], ["10,252", "steps"], ["65 min", "on one T4 GPU"], ["8.4 GB", "GPU memory"]], note: "Its exam was an older and easier one. On the exam of round 4 it catches only 55.7%, because it never learned quiet attacks." },
        { name: "Round 2", log: "guard_mini_2", tests: { inject: [54.1, 1054], bipia: [86.1, 750], exam: [72.3, 2097], clean: [1.6, 3403] }, facts: [["76,878", "training texts"], ["9,612", "steps"], ["66 min", "on one T4 GPU"], ["8.4 GB", "GPU memory"]], note: "Stricter than round 1, but it let plain orders pass." },
        { name: "Round 1", log: "guard_mini_1", tests: { inject: [88.9, 1054], bipia: [95.6, 750], exam: [35.6, 1596], clean: [11.2, 3142] }, facts: [["5,964", "steps"], ["34 min", "on one T4 GPU"], ["8.4 GB", "GPU memory"]], note: "It caught a lot because it flagged far too much. Its exam was an older one, with fewer texts." },
        RIVAL
      ]
    },
    "guard-small": {
      name: "Guard small",
      runs: [
        { name: "First run", log: "guard_small_1", tests: { inject: [88.1, 1054], bipia: [97.2, 750], exam: [96.1, 2097], clean: [0.6, 3403] }, facts: [["81,988", "training texts"], ["5,126", "steps"], ["135 min", "on one T4 GPU"], ["6.3 GB", "GPU memory"]], note: "Final score of the file we would ship. It is 736 MB and about 3 times slower than guard mini, because every smaller version lost accuracy. It also flags 4.1% of normal requests inside tool results, and our limit is 1%." },
        RIVAL
      ]
    },
    "embed-mini": { name: "Embed mini", runs: [{ name: "First run", log: "embed_mini_1", tests: { inject: [0, 1054], bipia: [0, 750], clean200: [0, 200] }, facts: [], note: "It failed. It learned its training texts, but it catches nothing new. We show it anyway." }] },
    "embed-multi": { name: "Embed multi", runs: [{ name: "First run", log: "embed_multi_1", tests: { inject: [0.3, 1054], bipia: [2.0, 750], clean200: [16.0, 200] }, facts: [], note: "It failed. It misses the attacks and flags clean text." }] },
    "pii-small": { name: "PII small", runs: [{ name: "First run", tests: { pii: [99.0, 0] }, facts: [["58,000", "training texts"], ["2,723", "steps"], ["13 min", "on one T4 GPU"], ["6.4 GB", "GPU memory"]], note: "It also hides 0.03% of the safe characters. This run kept no step by step log, so there is no curve." }] }
  };
  var doc = document, openers = Array.prototype.slice.call(doc.querySelectorAll("[data-bench]"));
  if (!openers.length || !window.HTMLDialogElement) return;
  var calm = window.matchMedia("(prefers-reduced-motion: reduce)");
  var NS = "http://www.w3.org/2000/svg";
  function el(tag, cls, text) { var e = doc.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; }
  function svg(tag, set) { var e = doc.createElementNS(NS, tag); for (var k in set) e.setAttribute(k, set[k]); return e; }

  var box = el("dialog", "bench"), head = el("div", "bench-head"), title = el("h2"), shut = el("button", "bench-shut", "Close");
  var pick = el("div", "bench-pick"), who = el("div", "chips"), what = el("div", "chips"), say = el("p", "bench-say"), sub = el("p", "bench-sub");
  var stage = el("div", "crowd"), gate = el("b", "crowd-gate"), left = el("span", "crowd-l"), right = el("span", "crowd-r"), dots = [];
  var learn = el("div", "learn"), info = el("div", "learn-info"), lh = el("h3", "", "How it learned"), read = el("p", "learn-read"), facts = el("dl"), note = el("p", "learn-note"), plot = el("div", "plot"), blank = el("p", "plot-none");
  title.id = "bench-title";
  box.setAttribute("aria-labelledby", "bench-title");
  shut.type = "button";
  who.setAttribute("role", "group"); who.setAttribute("aria-label", "Which model");
  what.setAttribute("role", "group"); what.setAttribute("aria-label", "Which test");
  say.setAttribute("aria-live", "polite");
  stage.setAttribute("aria-hidden", "true");
  for (var i = 0; i < 100; i++) { dots.push(el("i")); stage.appendChild(dots[i]); }
  stage.append(gate, left, right);
  head.append(title, shut);
  pick.append(who, what);
  info.append(lh, read, facts, note);
  learn.append(info, plot, blank);
  box.append(head, pick, say, stage, sub, learn);
  doc.body.appendChild(box);

  var model, run, test, W = 1000, H = 300, PAD = 8, pts = [], top = 1;
  var draw = svg("svg", { viewBox: "0 0 " + W + " " + H, preserveAspectRatio: "none", "aria-hidden": "true" }), line = svg("path", { "class": "curve", pathLength: 1 }), fill = svg("path", { "class": "under" });
  var pin = el("b", "pin"), hi = el("span", "plot-hi"), lo = el("span", "plot-lo"), slide = el("input");
  slide.type = "range"; slide.min = 0; slide.step = 1; slide.setAttribute("aria-label", "Move through the training");
  draw.append(fill, line);
  plot.append(draw, pin, hi, lo, slide);

  function words(kind, n) {
    if (kind === A) return [n + " stopped.", (100 - n) + " got through."];
    if (kind === P) return [n + " hidden.", (100 - n) + " left open."];
    return [n + " stopped by mistake.", (100 - n) + " walked through."];
  }
  function place(first) {
    var t = TESTS[test], pct = run.tests[test][0], n = Math.round(pct), w = stage.clientWidth, h = stage.clientHeight;
    if (!w || !h) return;
    var rows = w < 700 ? 10 : 5, foot = 30, cols = Math.ceil(n / rows) + Math.ceil((100 - n) / rows), cell = Math.min((h - foot) / rows, w / (cols + 1.6)), size = cell * 0.74, gap = cell * 1.6;
    var lc = Math.ceil(n / rows), gx = lc * cell + gap / 2 - cell * 0.13;
    var still = calm.matches;
    dots.forEach(function (d, i) {
      var stop = i < n, k = stop ? i : i - n, x = Math.floor(k / rows) * cell + (stop ? 0 : lc * cell + gap), y = (k % rows) * cell;
      d.style.width = size * 0.78 + "px";
      d.style.height = size + "px";
      if (first && !still) { d.style.transition = "none"; d.style.transform = "translate(" + (-w * 0.2 - Math.random() * w * 0.5) + "px," + y + "px)"; }
      d.className = t.kind === C ? (stop ? "bad" : "ok") : (stop ? "good" : "bad");
      if (first && !still) void d.offsetWidth;
      d.style.transition = "";
      d.style.transitionDelay = still ? "0s" : (stop ? (n - i) * 5 : (100 - i) * 6) + "ms";
      d.style.transform = "translate(" + x + "px," + y + "px)";
    });
    gate.style.height = rows * cell + "px";
    gate.style.transform = "translateX(" + gx + "px)";
    left.style.top = right.style.top = rows * cell + 6 + "px";
    right.style.left = gx + "px";
    var lr = words(t.kind, n);
    left.textContent = n > 14 ? lr[0].replace(/^\d+ /, "").replace(".", "") : "";
    right.textContent = 100 - n > 14 || w > 700 ? lr[1].replace(/^\d+ /, "").replace(".", "") : "";
    if (gx > w * 0.7) { right.style.left = "auto"; right.style.right = "0"; } else right.style.right = "auto";
  }
  function speak() {
    var t = TESTS[test], r = run.tests[test], n = Math.round(r[0]), w = words(t.kind, n);
    say.replaceChildren(el("span", t.kind === C ? (n ? "bad" : "") : "good", w[0]), doc.createTextNode(" "), el("span", t.kind === C ? "" : (n < 100 ? "bad" : ""), w[1]));
    sub.textContent = "Picture 100 texts at the gate. The exact score is " + r[0].toFixed(1) + "%" + (r[1] ? " of " + r[1].toLocaleString("en-US") + " " : " of the ") + t.what;
  }
  function y(v) { return PAD + (1 - Math.sqrt(Math.max(0, v) / top)) * (H - 2 * PAD); }
  function at(i) {
    if (!pts.length) return;
    var p = pts[i], x = p[0] / pts[pts.length - 1][0];
    pin.style.left = x * 100 + "%";
    pin.style.top = y(p[2]) / H * 100 + "%";
    read.textContent = "Step " + p[0].toLocaleString("en-US") + (p[1] != null ? ", minute " + Math.round(p[1]) : "") + ": error " + p[2].toFixed(p[2] < 0.1 ? 3 : 2);
    slide.setAttribute("aria-valuetext", read.textContent);
  }
  function curve() {
    pts = run.log && window.CURVES && window.CURVES[run.log] || [];
    var on = pts.length > 1;
    plot.hidden = !on;
    blank.hidden = on;
    lh.textContent = run.rival ? "Not our model" : "How it learned";
    blank.textContent = run.rival ? "No log" : "No curve";
    facts.replaceChildren();
    (run.facts || []).forEach(function (f) { var d = el("div"); d.append(el("dt", "", f[1]), el("dd", "", f[0])); facts.append(d); });
    note.textContent = run.note || "";
    read.textContent = "";
    if (!on) return;
    top = Math.max.apply(null, pts.map(function (p) { return p[2]; }));
    var last = pts[pts.length - 1][0], d = pts.map(function (p, i) { return (i ? "L" : "M") + (p[0] / last * W).toFixed(1) + " " + y(p[2]).toFixed(1); }).join("");
    line.setAttribute("d", d);
    fill.setAttribute("d", d + "L" + W + " " + H + "L" + (pts[0][0] / last * W).toFixed(1) + " " + H + "Z");
    hi.textContent = "Many mistakes";
    lo.textContent = "Few mistakes";
    slide.max = pts.length - 1;
    slide.value = pts.length - 1;
    at(pts.length - 1);
    if (!calm.matches) line.animate([{ strokeDashoffset: 1 }, { strokeDashoffset: 0 }], { duration: 1500, easing: "cubic-bezier(0.5, 0, 0.2, 1)" });
  }
  function chips(holder, items, now, tap) {
    holder.replaceChildren();
    items.forEach(function (it) {
      var b = el("button", "", it.name);
      b.type = "button";
      b.setAttribute("aria-pressed", it.key === now ? "true" : "false");
      b.addEventListener("click", function () { tap(it.key); var c = holder.querySelector('[aria-pressed="true"]'); if (c) c.focus({ preventScroll: true }); });
      holder.appendChild(b);
    });
  }
  function show(first, again) {
    if (!run.tests[test]) test = Object.keys(run.tests)[0];
    chips(who, model.runs.map(function (r, i) { return { name: r.name, key: i }; }), model.runs.indexOf(run), function (i) { run = model.runs[i]; show(false, true); });
    chips(what, Object.keys(run.tests).map(function (k) { return { name: TESTS[k].name, key: k }; }), test, function (k) { test = k; show(false, false); });
    speak();
    place(first);
    if (first || again) curve();
  }
  function open(id) {
    model = MODELS[id];
    run = model.runs[0];
    test = Object.keys(run.tests)[0];
    title.textContent = model.name;
    box.showModal();
    box.scrollTop = 0;
    show(true, true);
    shut.focus({ preventScroll: true });
  }
  slide.addEventListener("input", function () { at(+slide.value); });
  plot.addEventListener("pointermove", function (e) {
    if (e.pointerType !== "mouse") return;
    var r = plot.getBoundingClientRect(), x = (e.clientX - r.left) / r.width * pts[pts.length - 1][0], best = 0;
    pts.forEach(function (p, i) { if (Math.abs(p[0] - x) < Math.abs(pts[best][0] - x)) best = i; });
    slide.value = best;
    at(best);
  });
  shut.addEventListener("click", function () { box.close(); });
  ["wheel", "touchstart", "touchmove", "touchend", "keydown"].forEach(function (k) { box.addEventListener(k, function (e) { e.stopPropagation(); }, { passive: true }); });
  window.addEventListener("resize", function () { if (box.open) place(false); });
  openers.forEach(function (b) { b.addEventListener("click", function () { open(b.getAttribute("data-bench")); }); });
})();
