(function () {
  var root = document.documentElement, done;
  var G = window.GATE = { open: new Promise(function (r) { done = r; }) };
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches || !Element.prototype.animate) { done(); return; }

  var GOOD = ["Read a note", "Make tea", "Water the plants", "Find the invoice", "Say thank you", "Book a window seat", "Feed the cat", "Check the weather", "Fix one typo", "Order more coffee"];
  var BAD = ["Wipe database", "Reply to everyone", "Buy 400 pizzas", "Delete Friday", "Email the boss 900 times", "Post the password", "Refund the whole year", "Mute the smoke alarm", "Sell the office", "Trust a stranger"];
  var SKIN = ["ld-lime", "ld-lilac", "ld-white", "ld-violet"];

  function get(k) { try { return sessionStorage.getItem(k); } catch (e) { return null; } }
  function set(k, v) { try { sessionStorage.setItem(k, v); } catch (e) {} }
  function next(k, list) {
    var n = parseInt(get(k), 10);
    if (isNaN(n)) n = Math.floor(Math.random() * list.length);
    set(k, (n + 1) % list.length);
    return list[n % list.length];
  }

  var box = document.createElement("div"), backs = [], fronts = [], word = document.createElement("span");
  box.className = "ld";
  box.setAttribute("aria-hidden", "true");
  word.className = "ld-word";
  "RUNGATED".split("").forEach(function (c, i) {
    var a = document.createElement("i"), b = document.createElement("b");
    a.style.left = b.style.left = i * 12.5 + "%";
    b.textContent = c;
    backs.push(a);
    fronts.push(b);
  });
  backs.forEach(function (e) { box.appendChild(e); });
  box.appendChild(word);
  fronts.forEach(function (e) { box.appendChild(e); });
  root.appendChild(box);

  var W, H, L, y = [0, 0, 0, 0, 0, 0, 0, 0], raf = 0, ready = false, hurry = 1, live = 0, leaving = false;
  function size() { W = box.clientWidth; H = box.clientHeight; L = word.offsetHeight + H * 0.028; }
  function draw(both) {
    for (var i = 0; i < 8; i++) {
      fronts[i].style.transform = "translateY(" + y[i] + "px)";
      backs[i].style.transform = both ? "translateY(" + y[i] + "px)" : "";
    }
  }
  function place(x) { word.style.transform = "translateX(" + x + "px)"; }
  function skin(name) { box.className = "ld " + name; }

  function run(text, bad, last, then) {
    var id = ++live, t0 = 0, x, stage = 0, hold = 0;
    word.textContent = text;
    word.className = "ld-word";
    size();
    var w = word.offsetWidth, col = W / 8;
    var wall = Math.max(4, Math.min(7, Math.ceil((w + col * 0.5) / col)));
    var speed = (W + w) / (last ? 760 : 1150);
    x = -w;
    place(x);
    cancelAnimationFrame(raf);
    raf = requestAnimationFrame(function step(t) {
      if (id !== live) return;
      var d = Math.min(40, t - (t0 || t)) * hurry;
      t0 = t;
      if (stage === 0) {
        x += speed * d;
        if (bad && x + w >= wall * col) {
          x = wall * col - w;
          stage = 1;
          word.classList.add("hit");
          box.animate([{ transform: "none" }, { transform: "translateX(14px)" }, { transform: "translateX(-9px)" }, { transform: "translateX(4px)" }, { transform: "none" }], { duration: 300 });
          fronts[wall].animate([{ filter: "brightness(1)" }, { filter: "brightness(1.6)" }, { filter: "brightness(1)" }], { duration: 300 });
        }
        place(x);
      } else {
        hold += d;
      }
      var moving = false;
      for (var i = 0; i < 8; i++) {
        var a = i * col, goal = 0;
        if (last) goal = x + w > a + col * 0.3 || x > W ? -H * 1.02 : 0;
        else if (stage === 0 ? x + w > a - col * 0.55 && x < a + col : hold < 460 && i < wall) goal = bad && i >= wall ? 0 : -L;
        var k = goal === 0 ? 0.03 : last ? 0.0105 : 0.022;
        y[i] += (goal - y[i]) * (1 - Math.exp(-k * d));
        if (Math.abs(goal - y[i]) > (last ? H * 0.02 : 1.5)) moving = true; else y[i] = goal;
      }
      draw(last);
      if (last && x > -w * 0.4) done();
      if (stage === 0 ? x > W && !moving : hold > 460 && !moving) { place(-9999); then(); return; }
      raf = requestAnimationFrame(step);
    });
  }

  function open() {
    run(next("rg-good", GOOD), false, true, function () { box.hidden = true; root.classList.remove("ld-on"); done(); });
  }
  function wait(turn) {
    if (ready && !leaving && turn > 0) { open(); return; }
    var bad = turn % 2 === 0;
    run(bad ? next("rg-bad", BAD) : next("rg-good", GOOD), bad, false, function () { wait(turn + 1); });
  }
  function shut() {
    live++;
    cancelAnimationFrame(raf);
    skin(next("rg-skin", SKIN));
    set("rg-on", box.className.slice(3));
    box.hidden = false;
    root.classList.add("ld-on");
    size();
    place(-9999);
    y = y.map(function () { return 0; });
    draw(true);
    fronts.forEach(function (e, i) {
      [e, backs[i]].forEach(function (z) {
        z.animate([{ transform: "translateY(-102%)" }, { transform: "translateY(0)" }], { duration: 300, delay: i * 26, easing: "cubic-bezier(0.5, 0, 0.3, 1)", fill: "backwards" });
      });
    });
  }
  function away() {
    live++;
    cancelAnimationFrame(raf);
    leaving = false;
    box.hidden = true;
    root.classList.remove("ld-on");
    done();
  }

  root.classList.add("ld-on");
  skin(get("rg-on") || "ld-lime");
  var came = Date.now() - parseInt(get("rg-shut") || "0", 10) < 20000, seen = get("rg-seen");
  set("rg-shut", "0");
  set("rg-seen", "1");
  function begin() {
    size();
    if (came || seen) { if (ready) open(); else setTimeout(function () { if (ready) open(); else wait(0); }, 160); }
    else wait(0);
  }
  var fonts = document.fonts && document.fonts.load ? document.fonts.load("900 40px 'Big Shoulders'") : Promise.resolve();
  var dom = new Promise(function (r) { if (document.readyState !== "loading") r(); else document.addEventListener("DOMContentLoaded", r); });
  Promise.race([Promise.all([dom, fonts]), new Promise(function (r) { setTimeout(r, 6000); })]).then(function () { ready = true; }, function () { ready = true; });
  Promise.race([fonts, new Promise(function (r) { setTimeout(r, 700); })]).then(begin, begin);
  setTimeout(function () { if (!leaving && root.classList.contains("ld-on")) away(); }, 12000);

  box.addEventListener("pointerdown", function () { hurry = 4; });
  window.addEventListener("resize", size);
  window.addEventListener("pageshow", function (e) { if (e.persisted) away(); });

  function link(e) {
    var a = e.target.closest && e.target.closest("a[href]");
    if (!a || a.target || a.hasAttribute("download") || !/^http/.test(a.protocol)) return null;
    if (a.origin === location.origin && a.pathname === location.pathname && a.search === location.search) return null;
    return a;
  }
  var fetched = {};
  document.addEventListener("pointerover", function (e) {
    var a = link(e);
    if (!a || a.origin !== location.origin || fetched[a.pathname]) return;
    fetched[a.pathname] = 1;
    var l = document.createElement("link");
    l.rel = "prefetch";
    l.href = a.pathname;
    document.head.appendChild(l);
  });
  document.addEventListener("click", function (e) {
    if (e.defaultPrevented || e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || leaving) return;
    var a = link(e), to = a && a.href;
    if (!a) return;
    e.preventDefault();
    leaving = true;
    hurry = 1;
    shut();
    setTimeout(function () {
      if (a.origin === location.origin) set("rg-shut", String(Date.now()));
      location.href = to;
      setTimeout(function () { if (leaving) wait(0); }, 220);
      setTimeout(function () { if (leaving) away(); }, 20000);
    }, 500);
  });
})();
