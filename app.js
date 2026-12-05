import { mountOrb } from "./vendor/thinking-orbs/orb-core.js";
import { cube, octahedron, torus } from "./vendor/thinking-orbs/shapes.js";

const DATA = window.PYQ_DATA;
const EXTRA = window.SYLLABUS_EXTRA || [];

// Profile links shown at the end of the home page
const SOCIALS = [
  { name: "GitHub", handle: "YashasviRasmit", url: "https://github.com/YashasviRasmit", icon: "ph-github-logo" },
  { name: "LinkedIn", handle: "yashasvi-rasmit", url: "https://www.linkedin.com/in/yashasvi-rasmit-5683b629a", icon: "ph-linkedin-logo" },
  { name: "Instagram", handle: "yashu.rasmit", url: "https://www.instagram.com/yashu.rasmit/", icon: "ph-instagram-logo" },
];

const $ = (s, el = document) => el.querySelector(s);
const $$ = (s, el = document) => [...el.querySelectorAll(s)];

// Each year keeps one pastel so students can tell years apart at a glance.
const YEARS = [
  { n: 1, label: "1st Year", color: "var(--y1)", state: "working", shape: null },
  { n: 2, label: "2nd Year", color: "var(--y2)", state: "searching", shape: cube },
  { n: 3, label: "3rd Year", color: "var(--y3)", state: "reasoning", shape: octahedron },
  { n: 4, label: "4th Year", color: "var(--y4)", state: "background", shape: torus },
];
// Where each floating window sits around the centre on desktop
const LAYOUT = [
  { x: "18%", y: "30%", rot: "-8deg", depth: 5, dur: "7s", fx: "14px", fy: "18px" },
  { x: "82%", y: "28%", rot: "7deg", depth: -4, dur: "8.5s", fx: "-16px", fy: "14px" },
  { x: "21%", y: "76%", rot: "6deg", depth: -6, dur: "9s", fx: "12px", fy: "-16px" },
  { x: "79%", y: "74%", rot: "-6deg", depth: 7, dur: "7.8s", fx: "-12px", fy: "-14px" },
];

const semsOf = (y) => [y * 2 - 1, y * 2];
const yearOfSem = (s) => Math.ceil(s / 2);
const subjectsIn = (sem) => DATA.filter((c) => c.sem === sem);
const countPapers = (list) => list.reduce((a, c) => a + c.papers.length, 0);
const plural = (n, w) => `${n} ${w}${n === 1 ? "" : "s"}`;
const ordinal = (n) => n + ({ 1: "st", 2: "nd", 3: "rd" }[n] || "th");
const esc = (s) => String(s).replace(/[&<>"]/g, (m) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[m]);
const subjectHref = (c) => `#/year/${yearOfSem(c.sem)}/sem/${c.sem}/${c.code}`;

/* ---------- kawaii letters ---------- */
function kawaii(el, color) {
  const text = el.dataset.text ?? el.textContent;
  el.setAttribute("aria-label", text);
  el.innerHTML = [...text]
    .map((ch, i) =>
      `<span class="ch${ch === " " ? " sp" : ""}" aria-hidden="true" style="--i:${i};--r:${(i % 2 ? 1 : -1) * (2 + (i % 3))}">${ch === " " ? "&nbsp;" : esc(ch)}</span>`)
    .join("");
  if (color) return el.style.setProperty("--c", color);
  const tints = ["var(--y1)", "var(--y3)", "var(--y2)", "var(--y4)"];
  $$(".ch", el).forEach((s, i) => s.style.setProperty("--c", tints[Math.floor(i / 4) % 4]));
}

/* ---------- orbs ---------- */
function orb(svg, opts = {}) {
  svg._orb?.destroy();
  const size = opts.size ?? (+svg.dataset.size || 40);
  svg.setAttribute("width", size);
  svg.setAttribute("height", size);
  svg.setAttribute("viewBox", `0 0 ${size} ${size}`);
  const o = { state: opts.state ?? svg.dataset.orb, size, speed: opts.speed ?? 1 };
  if (opts.shape) o.shape = opts.shape;
  svg._orb = mountOrb(svg, o);
  return svg._orb;
}

/* ---------- home ---------- */
function buildHome() {
  $("#stats").textContent = `${countPapers(DATA)} papers across ${DATA.length} subjects`;
  kawaii($(".center .kawaii"));
  orb($(".hero-orb"), { size: 200, speed: 0.6 });
  orb($(".brand-orb"), { size: 22 });

  const wrap = $("#yearCards");
  YEARS.forEach((y, i) => {
    const L = LAYOUT[i];
    const [a, b] = semsOf(y.n);
    const subs = [...subjectsIn(a), ...subjectsIn(b)];
    const el = document.createElement("div");
    el.className = "ycard";
    el.style.cssText = `--c:${y.color};--x:${L.x};--y:${L.y};--rot:${L.rot};--depth:${L.depth};--dur:${L.dur};--fx:${L.fx};--fy:${L.fy};--delay:${-i * 1.7}s;--in:${i}`;
    el.innerHTML = `
      <div class="float">
        <button type="button" aria-label="${y.label}, semesters ${a} and ${b}">
          <svg class="orb" aria-hidden="true"></svg>
          <span class="label">${y.label}</span>
          <span class="meta">${subs.length ? `${plural(subs.length, "subject")}, ${plural(countPapers(subs), "paper")}` : "Project year"}</span>
          <span class="sems"><span class="chip">Sem ${a}</span><span class="chip">Sem ${b}</span></span>
          <span class="num" aria-hidden="true">0${y.n}</span>
        </button>
      </div>`;
    el.querySelector("button").addEventListener("click", () => (location.hash = `#/year/${y.n}`));
    wrap.appendChild(el);
    const o = orb(el.querySelector(".orb"), { size: 46, state: y.state, shape: y.shape, speed: 0.7 });
    o.pause();
    el.addEventListener("pointerenter", () => o.play());
    el.addEventListener("pointerleave", () => o.pause());
  });

  // Made-for section
  kawaii($(".maker .kawaii"));
  orb($(".maker-orb"), { size: 64, speed: 0.8 });
  $("#socials").innerHTML = SOCIALS.map((s, i) => `
    <a class="social" href="${s.url}" target="_blank" rel="noopener" style="--i:${i}">
      <i class="ph-fill ${s.icon}" aria-hidden="true"></i>
      <span><b>${s.name}</b><small>@${esc(s.handle)}</small></span>
    </a>`).join("");
  const io = new IntersectionObserver((ents) => ents.forEach((e) => {
    if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
  }), { threshold: 0.25 });
  $$(".social, .maker .made-for").forEach((el) => io.observe(el));

  // One marquee of every subject (doubled so the loop is seamless)
  const chips = DATA.map((c) => `<a href="${subjectHref(c)}" style="--c:${YEARS[yearOfSem(c.sem) - 1].color}"><b>${c.code}</b>${esc(c.name)}</a>`).join("");
  $("#marquee").innerHTML = chips + `<span aria-hidden="true" class="dup">${chips}</span>`;
  $$("#marquee .dup a").forEach((a) => a.setAttribute("tabindex", "-1"));

  // Pointer parallax for the floating windows (one rAF per move, CSS vars only)
  const stage = $("#stage");
  let raf;
  stage.addEventListener("pointermove", (e) => {
    cancelAnimationFrame(raf);
    raf = requestAnimationFrame(() => {
      const r = stage.getBoundingClientRect();
      stage.style.setProperty("--mx", (((e.clientX - r.left) / r.width - 0.5) * 2).toFixed(3));
      stage.style.setProperty("--my", (((e.clientY - r.top) / r.height - 0.5) * 2).toFixed(3));
    });
  });
  stage.addEventListener("pointerleave", () => { stage.style.setProperty("--mx", 0); stage.style.setProperty("--my", 0); });
}

/* ---------- year / semester view ---------- */
function showYear(yn, sem) {
  const y = YEARS[yn - 1];
  if (!y) return (location.hash = "#/");
  const sems = semsOf(yn);
  if (!sems.includes(sem)) sem = sems[0];
  $("#view").style.setProperty("--c", y.color);

  $("#crumbs").innerHTML = `<a href="#/"><i class="ph ph-arrow-left" aria-hidden="true"></i>All years</a><span aria-hidden="true">/</span><span>${y.label}</span>`;
  const title = $("#viewTitle");
  title.dataset.text = y.label.toLowerCase();
  kawaii(title, y.color);
  const subs = subjectsIn(sem);
  $("#viewSub").textContent = subs.length
    ? `${ordinal(sem)} semester, ${plural(subs.length, "subject")} and ${plural(countPapers(subs), "paper")}`
    : `${ordinal(sem)} semester`;
  orb($("#viewOrb"), { size: 72, state: y.state, shape: y.shape });

  $("#semTabs").innerHTML = sems
    .map((s) => `<button class="tab" role="tab" aria-selected="${s === sem}" data-sem="${s}">Semester ${s}<span class="n">${countPapers(subjectsIn(s))}</span></button>`)
    .join("");
  $("#semTabs").onclick = (e) => {
    const b = e.target.closest(".tab");
    if (b) location.hash = `#/year/${yn}/sem/${b.dataset.sem}`;
  };

  const grid = $("#subjects");
  const extra = EXTRA.filter((c) => c.sem === sem);
  const extraHtml = extra.length
    ? `<div class="extra" style="--i:${subs.length}"><p class="extra-h">Also in this semester, no papers yet</p>
        <div class="extra-list">${extra.map((c) => `<span class="xchip"><b>${c.code}</b>${esc(c.name)}</span>`).join("")}</div></div>`
    : "";
  if (!subs.length) {
    grid.innerHTML = `<div class="empty"><svg id="emptyOrb" aria-hidden="true"></svg><b>No exam papers here</b><span>Semester ${sem} is mostly project work. Have a paper from this semester? Send it on GitHub.</span></div>` + extraHtml;
    orb($("#emptyOrb"), { size: 56, state: "waiting" });
    return;
  }
  grid.innerHTML = subs
    .map((c, i) => `
      <article class="subj${c.papers.length > 4 ? " tall" : ""}" style="--i:${i}" id="${c.code}">
        <header>
          <p class="code">${c.code}${c.newCode ? `<span class="now">now ${c.newCode}</span>` : ""}</p>
          <h3>${esc(c.name)}</h3>
          ${c.tag ? `<span class="tag">${esc(c.tag)}</span>` : ""}
        </header>
        <ul class="papers">
          ${c.papers.map((p) => `
            <li class="paper">
              <a class="open" href="${p.file}" data-view="${p.file}" data-title="${esc(`${c.name}, ${p.title} ${p.year}`)}">
                <i class="ph ph-file-text" aria-hidden="true"></i>
                <span class="t">${esc(p.title)}</span><span class="yr">${esc(p.year)}</span>
              </a>
              <a class="dl" href="${p.file}" download="${c.code}-${p.title.replace(/\s+/g, "-")}-${String(p.year).replace(/\s+/g, "-")}.pdf" aria-label="Download ${esc(p.title)} ${esc(p.year)}"><i class="ph ph-download-simple" aria-hidden="true"></i></a>
            </li>`).join("")}
        </ul>
      </article>`)
    .join("") + extraHtml;
}

/* ---------- cursor spotlight on cards ---------- */
document.addEventListener("pointermove", (e) => {
  const t = e.target.closest?.(".ycard button, .subj");
  if (!t) return;
  const r = t.getBoundingClientRect();
  t.style.setProperty("--px", `${e.clientX - r.left}px`);
  t.style.setProperty("--py", `${e.clientY - r.top}px`);
});

/* ---------- pdf viewer ---------- */
const viewer = $("#viewer"), frame = $("#viewerFrame"), loading = $("#viewerLoading");
let loadingOrb;
function openViewer(file, title) {
  $("#viewerTitle").textContent = title;
  $("#viewerDownload").href = file;
  $("#viewerOpen").href = file;
  loading.hidden = false;
  frame.classList.remove("ready");
  loadingOrb ??= orb($("#loadingOrb"), { size: 48, state: "working" });
  frame.src = file;
  viewer.hidden = false;
  document.body.style.overflow = "hidden";
  $("#viewerClose").focus();
}
frame.addEventListener("load", () => {
  if (frame.src.endsWith("about:blank")) return;
  loading.hidden = true;
  frame.classList.add("ready");
});
function closeViewer() {
  if (viewer.hidden) return;
  viewer.hidden = true;
  frame.src = "about:blank";
  document.body.style.overflow = "";
}
document.addEventListener("click", (e) => {
  const a = e.target.closest("[data-view]");
  if (!a || e.ctrlKey || e.metaKey) return;
  e.preventDefault();
  openViewer(a.dataset.view, a.dataset.title);
});
$("#viewerClose").addEventListener("click", closeViewer);

/* ---------- search ---------- */
const search = $("#search"), input = $("#searchInput"), results = $("#searchResults");
let active = 0;
function openSearch() { search.hidden = false; input.value = ""; renderSearch(""); input.focus(); }
function closeSearch() { search.hidden = true; }
function renderSearch(q) {
  q = q.trim().toLowerCase();
  active = 0;
  const hits = DATA.filter((c) => !q || c.code.toLowerCase().includes(q) || (c.newCode || "").toLowerCase().includes(q) || c.name.toLowerCase().includes(q)).slice(0, 30);
  results.innerHTML = hits.length
    ? hits.map((c, i) => `<li><a class="${i === 0 ? "on" : ""}" href="${subjectHref(c)}" style="--c:${YEARS[yearOfSem(c.sem) - 1].color}"><span class="sn"><b>${c.code}</b>${esc(c.name)}</span><small>Sem ${c.sem}, ${plural(c.papers.length, "paper")}</small></a></li>`).join("")
    : `<li class="none">Nothing matches "${esc(q)}". Try a course code like CSET207.</li>`;
}
function move(d) {
  const items = $$("a", results);
  if (!items.length) return;
  items[active]?.classList.remove("on");
  active = (active + d + items.length) % items.length;
  items[active].classList.add("on");
  items[active].scrollIntoView({ block: "nearest" });
}
$("#openSearch").addEventListener("click", openSearch);
input.addEventListener("input", () => renderSearch(input.value));
input.addEventListener("keydown", (e) => {
  if (e.key === "ArrowDown") { e.preventDefault(); move(1); }
  if (e.key === "ArrowUp") { e.preventDefault(); move(-1); }
  if (e.key === "Enter") { const a = $("a.on", results); if (a) { location.hash = a.getAttribute("href"); closeSearch(); } }
});
search.addEventListener("click", (e) => { if (e.target === search || e.target.closest("a")) closeSearch(); });
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") { closeViewer(); closeSearch(); }
  if (e.key === "/" && search.hidden && !["INPUT", "TEXTAREA"].includes(document.activeElement.tagName)) { e.preventDefault(); openSearch(); }
});

/* ---------- router ---------- */
function route() {
  const m = location.hash.match(/^#\/year\/(\d)(?:\/sem\/(\d))?(?:\/(\w+))?/);
  closeViewer();
  if (m) {
    $("#home").hidden = true;
    $("#view").hidden = false;
    showYear(+m[1], m[2] ? +m[2] : undefined);
    const el = m[3] && document.getElementById(m[3]);
    if (el) {
      el.scrollIntoView({ behavior: "smooth", block: "center" });
      el.classList.add("flash");
      setTimeout(() => el.classList.remove("flash"), 1600);
    } else window.scrollTo(0, 0);
  } else {
    $("#view").hidden = true;
    $("#home").hidden = false;
    window.scrollTo(0, 0);
  }
}

buildHome();
window.addEventListener("hashchange", route);
route();
