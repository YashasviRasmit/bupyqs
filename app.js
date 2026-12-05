import { mountOrb } from "./vendor/thinking-orbs/orb-core.js";
import { cube, octahedron, torus, tetrahedron } from "./vendor/thinking-orbs/shapes.js";

const DATA = window.PYQ_DATA;
const EXTRA = window.SYLLABUS_EXTRA || [];

// ✏️ Your profile links (shown at the end of the home page)
const SOCIALS = [
  { name: "GitHub", handle: "YashasviRasmit", url: "https://github.com/YashasviRasmit", color: "var(--y3)",
    icon: '<path d="M12 .5a11.5 11.5 0 0 0-3.64 22.41c.58.1.79-.25.79-.56v-2c-3.2.7-3.88-1.37-3.88-1.37-.53-1.33-1.28-1.69-1.28-1.69-1.05-.71.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.77 2.7 1.26 3.36.96.1-.75.4-1.26.73-1.55-2.55-.29-5.24-1.28-5.24-5.68 0-1.26.45-2.28 1.19-3.09-.12-.29-.52-1.46.11-3.05 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.77 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.59.23 2.76.11 3.05.74.81 1.19 1.83 1.19 3.09 0 4.41-2.69 5.39-5.26 5.67.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 12 .5Z"/>' },
  { name: "LinkedIn", handle: "yashasvi-rasmit", url: "https://www.linkedin.com/in/yashasvi-rasmit-5683b629a", color: "var(--y2)",
    icon: '<path d="M20.45 20.45h-3.56v-5.57c0-1.33-.02-3.04-1.85-3.04-1.85 0-2.14 1.45-2.14 2.94v5.67H9.35V9h3.41v1.56h.05c.48-.9 1.64-1.85 3.37-1.85 3.6 0 4.27 2.37 4.27 5.46v6.28ZM5.34 7.43a2.06 2.06 0 1 1 0-4.13 2.06 2.06 0 0 1 0 4.13ZM7.12 20.45H3.56V9h3.56v11.45ZM22.22 0H1.77C.79 0 0 .77 0 1.73v20.54C0 23.23.79 24 1.77 24h20.45c.98 0 1.78-.77 1.78-1.73V1.73C24 .77 23.2 0 22.22 0Z"/>' },
  { name: "Instagram", handle: "yashu.rasmit", url: "https://www.instagram.com/yashu.rasmit/", color: "var(--y1)",
    icon: '<path d="M12 2.16c3.2 0 3.58.01 4.85.07 1.17.05 1.8.25 2.23.41.56.22.96.48 1.38.9.42.42.68.82.9 1.38.16.42.36 1.06.41 2.23.06 1.27.07 1.65.07 4.85s-.01 3.58-.07 4.85c-.05 1.17-.25 1.8-.41 2.23-.22.56-.48.96-.9 1.38-.42.42-.82.68-1.38.9-.42.16-1.06.36-2.23.41-1.27.06-1.65.07-4.85.07s-3.58-.01-4.85-.07c-1.17-.05-1.8-.25-2.23-.41a3.7 3.7 0 0 1-1.38-.9 3.7 3.7 0 0 1-.9-1.38c-.16-.42-.36-1.06-.41-2.23C2.17 15.58 2.16 15.2 2.16 12s.01-3.58.07-4.85c.05-1.17.25-1.8.41-2.23.22-.56.48-.96.9-1.38.42-.42.82-.68 1.38-.9.42-.16 1.06-.36 2.23-.41C8.42 2.17 8.8 2.16 12 2.16M12 0C8.74 0 8.33.01 7.05.07 5.78.13 4.9.33 4.14.63a5.86 5.86 0 0 0-2.13 1.38A5.86 5.86 0 0 0 .63 4.14C.33 4.9.13 5.78.07 7.05.01 8.33 0 8.74 0 12s.01 3.67.07 4.95c.06 1.27.26 2.15.56 2.91.31.79.72 1.46 1.38 2.13a5.86 5.86 0 0 0 2.13 1.38c.76.3 1.64.5 2.91.56C8.33 23.99 8.74 24 12 24s3.67-.01 4.95-.07c1.27-.06 2.15-.26 2.91-.56a5.86 5.86 0 0 0 2.13-1.38 5.86 5.86 0 0 0 1.38-2.13c.3-.76.5-1.64.56-2.91.06-1.28.07-1.69.07-4.95s-.01-3.67-.07-4.95c-.06-1.27-.26-2.15-.56-2.91a5.86 5.86 0 0 0-1.38-2.13A5.86 5.86 0 0 0 19.86.63C19.1.33 18.22.13 16.95.07 15.67.01 15.26 0 12 0Zm0 5.84a6.16 6.16 0 1 0 0 12.32 6.16 6.16 0 0 0 0-12.32ZM12 16a4 4 0 1 1 0-8 4 4 0 0 1 0 8Zm6.4-11.85a1.44 1.44 0 1 0 0 2.88 1.44 1.44 0 0 0 0-2.88Z"/>' },
];
const $ = (s, el = document) => el.querySelector(s);

const YEARS = [
  { n: 1, label: "1st Year", color: "var(--y1)", state: "working",   shape: null },
  { n: 2, label: "2nd Year", color: "var(--y2)", state: "searching", shape: cube },
  { n: 3, label: "3rd Year", color: "var(--y3)", state: "reasoning", shape: octahedron },
  { n: 4, label: "4th Year", color: "var(--y4)", state: "background", shape: torus },
];
// where each floating window sits around the centre (desktop)
const LAYOUT = [
  { x: "19%", y: "30%", rot: "-9deg",  depth: 0.05,  dur: "7s",  fx: "14px", fy: "18px" },
  { x: "81%", y: "27%", rot: "7deg",   depth: -0.04, dur: "8.5s", fx: "-16px", fy: "14px" },
  { x: "21%", y: "79%", rot: "6deg",   depth: -0.06, dur: "9s",  fx: "12px", fy: "-16px" },
  { x: "79%", y: "77%", rot: "-6deg",  depth: 0.07,  dur: "7.8s", fx: "-12px", fy: "-14px" },
];

const semsOf = (y) => [y * 2 - 1, y * 2];
const subjectsIn = (sem) => DATA.filter((c) => c.sem === sem);
const countPapers = (list) => list.reduce((a, c) => a + c.papers.length, 0);
const ordinal = (n) => n + (["th", "st", "nd", "rd"][(n % 100 - 20) % 10] || ["th", "st", "nd", "rd"][n % 100] || "th");
const esc = (s) => s.replace(/[&<>"]/g, (m) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[m]);

/* ---------- kawaii letters ---------- */
function kawaii(el, color) {
  const text = el.dataset.text ?? el.textContent;
  el.setAttribute("aria-label", text);
  el.innerHTML = [...text]
    .map((ch, i) =>
      `<span class="ch${ch === " " ? " sp" : ""}" aria-hidden="true" style="--i:${i};--r:${(i % 2 ? 1 : -1) * (2 + (i % 3))}">${ch === " " ? "&nbsp;" : esc(ch)}</span>`)
    .join("");
  if (color) el.style.setProperty("--c", color);
  // cycle pastel tints across letters on the hero
  if (!color) {
    const tints = ["var(--y1)", "var(--y3)", "var(--y2)", "var(--y4)"];
    el.querySelectorAll(".ch").forEach((s, i) => s.style.setProperty("--c", tints[Math.floor(i / 4) % 4]));
  }
}

/* ---------- orbs ---------- */
function orb(svg, opts) {
  svg._orb?.destroy();
  const size = opts.size ?? +svg.dataset.size ?? 40;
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
  $("#stats").textContent = `${DATA.length} subjects · ${countPapers(DATA)} papers · 8 semesters`;
  kawaii($(".center .kawaii"));
  orb($(".hero-orb"), { size: 220, speed: 0.6 });
  orb($(".brand-orb"), { size: 22 });

  const wrap = $("#yearCards");
  YEARS.forEach((y, i) => {
    const L = LAYOUT[i];
    const [a, b] = semsOf(y.n);
    const subs = [...subjectsIn(a), ...subjectsIn(b)];
    const el = document.createElement("div");
    el.className = "ycard";
    el.style.cssText = `--c:${y.color};--x:${L.x};--y:${L.y};--rot:${L.rot};--depth:${L.depth * 100};--dur:${L.dur};--fx:${L.fx};--fy:${L.fy};--delay:${-i * 1.7}s`;
    el.innerHTML = `
      <div class="float">
        <button type="button" aria-label="${y.label}: semesters ${a} and ${b}">
          <svg class="orb" aria-hidden="true"></svg>
          <div class="label">${y.label}</div>
          <div class="meta">${subs.length ? `${subs.length} subjects · ${countPapers(subs)} papers` : "papers coming soon"}</div>
          <div class="sems"><span class="chip">Sem ${a}</span><span class="chip">Sem ${b}</span></div>
          <span class="num" aria-hidden="true">0${y.n}</span>
        </button>
      </div>`;
    el.querySelector("button").addEventListener("click", () => (location.hash = `#/year/${y.n}`));
    wrap.appendChild(el);
    const o = orb(el.querySelector(".orb"), { size: 46, state: y.state, shape: y.shape, speed: 0.7 });
    o.pause();
    el.addEventListener("mouseenter", () => o.play());
    el.addEventListener("mouseleave", () => o.pause());
  });

  // about + maker sections
  document.querySelectorAll(".about .kawaii, .maker .kawaii").forEach((h) => kawaii(h));
  orb($(".maker-orb"), { size: 64, speed: 0.8 });
  $("#socials").innerHTML = SOCIALS.map((s, i) => `
    <a class="social" href="${s.url}" target="_blank" rel="noopener" style="--c:${s.color};--i:${i}">
      <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">${s.icon}</svg>
      <span><b>${s.name}</b><small>@${esc(s.handle)}</small></span>
    </a>`).join("");
  const io = new IntersectionObserver((ents) => ents.forEach((e) => {
    if (e.isIntersecting) { e.target.classList.add("in"); io.unobserve(e.target); }
  }), { threshold: 0.2 });
  document.querySelectorAll(".reveal, .social").forEach((el) => io.observe(el));

  // subject marquee (doubled so the loop is seamless)
  const chips = DATA.map((c) => `<a href="#/year/${Math.ceil(c.sem / 2)}/sem/${c.sem}/${c.code}" style="--c:${YEARS[Math.ceil(c.sem / 2) - 1].color}"><b>${c.code}</b>${esc(c.name)}</a>`).join("");
  $("#marquee").innerHTML = chips + chips;

  // mouse parallax for the floating windows
  const stage = $("#stage");
  let raf;
  stage.addEventListener("pointermove", (e) => {
    cancelAnimationFrame(raf);
    raf = requestAnimationFrame(() => {
      const r = stage.getBoundingClientRect();
      stage.style.setProperty("--mx", ((e.clientX - r.left) / r.width - 0.5) * 2 * 1);
      stage.style.setProperty("--my", ((e.clientY - r.top) / r.height - 0.5) * 2 * 1);
      wrap.querySelectorAll(".ycard").forEach((c) => {
        c.style.setProperty("--mx", ((e.clientX - r.left) / r.width - 0.5) * 2);
        c.style.setProperty("--my", ((e.clientY - r.top) / r.height - 0.5) * 2);
      });
    });
  });
}

/* ---------- year / semester view ---------- */
function showYear(yn, sem) {
  const y = YEARS[yn - 1];
  if (!y) return (location.hash = "#/");
  const sems = semsOf(yn);
  if (!sems.includes(sem)) sem = sems[0];
  const view = $("#view");
  view.style.setProperty("--c", y.color);

  $("#crumbs").innerHTML = `<a href="#/">Home</a><span>/</span><span>${y.label}</span><span>/</span><span>Semester ${sem}</span>`;
  const title = $("#viewTitle");
  title.dataset.text = y.label.toLowerCase();
  kawaii(title, y.color);
  const subs = subjectsIn(sem);
  $("#viewSub").textContent = subs.length
    ? `${ordinal(sem)} semester · ${subs.length} subjects · ${countPapers(subs)} papers`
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
    ? `<div class="extra" style="--i:${subs.length}"><div class="extra-h">Also in the semester ${sem} syllabus · no papers yet</div>
        <div class="extra-list">${extra.map((c) => `<span class="xchip"><b>${c.code}</b>${esc(c.name)}</span>`).join("")}</div></div>`
    : "";
  if (!subs.length) {
    grid.innerHTML = `<div class="empty"><svg id="emptyOrb" aria-hidden="true"></svg><b>No papers yet</b>Semester ${sem} is mostly project work, so there are no exam papers here.</div>` + extraHtml;
    orb($("#emptyOrb"), { size: 56, state: "waiting" });
    return;
  }
  grid.innerHTML = subs
    .map((c, i) => `
      <article class="subj" style="--i:${i}" id="${c.code}">
        <div>
          <div class="code">${c.code}${c.newCode ? `<span class="now">now ${c.newCode}</span>` : ""}</div>
          <h3>${esc(c.name)}</h3>
          ${c.tag ? `<span class="tag">${esc(c.tag)}</span>` : ""}
        </div>
        <ul class="papers">
          ${c.papers.map((p) => `
            <li class="paper">
              <span class="t">${esc(p.title)}</span><span class="yr">${esc(p.year)}</span>
              <a class="pill" href="${p.file}" data-view="${p.file}" data-title="${esc(`${c.name} · ${p.title} ${p.year}`)}">View</a>
              <a class="pill ghost" href="${p.file}" download="${c.code}-${p.title.replace(/\s+/g, "-")}-${p.year}.pdf" aria-label="Download">↓</a>
            </li>`).join("")}
        </ul>
      </article>`)
    .join("") + extraHtml;
}

/* ---------- cursor spotlight on cards ---------- */
document.addEventListener("pointermove", (e) => {
  const t = e.target.closest(".ycard button, .subj");
  if (!t) return;
  const r = t.getBoundingClientRect();
  t.style.setProperty("--px", `${e.clientX - r.left}px`);
  t.style.setProperty("--py", `${e.clientY - r.top}px`);
});

/* ---------- pdf viewer ---------- */
function openViewer(file, title) {
  $("#viewerTitle").textContent = title;
  $("#viewerFrame").src = file;
  $("#viewerDownload").href = file;
  $("#viewerOpen").href = file;
  $("#viewer").hidden = false;
  document.body.style.overflow = "hidden";
}
function closeViewer() {
  $("#viewer").hidden = true;
  $("#viewerFrame").src = "about:blank";
  document.body.style.overflow = "";
}
document.addEventListener("click", (e) => {
  const a = e.target.closest("[data-view]");
  if (!a) return;
  e.preventDefault();
  openViewer(a.dataset.view, a.dataset.title);
});
$("#viewerClose").addEventListener("click", closeViewer);

/* ---------- search ---------- */
const search = $("#search"), input = $("#searchInput"), results = $("#searchResults");
function openSearch() { search.hidden = false; input.value = ""; renderSearch(""); input.focus(); }
function closeSearch() { search.hidden = true; }
function renderSearch(q) {
  q = q.trim().toLowerCase();
  const hits = DATA.filter((c) => !q || c.code.toLowerCase().includes(q) || (c.newCode || "").toLowerCase().includes(q) || c.name.toLowerCase().includes(q)).slice(0, 30);
  results.innerHTML = hits.length
    ? hits.map((c, i) => `<li><a class="${i === 0 ? "on" : ""}" href="#/year/${Math.ceil(c.sem / 2)}/sem/${c.sem}/${c.code}"><span>${esc(c.name)} <small>${c.code}</small></span><small>Sem ${c.sem} · ${c.papers.length} papers</small></a></li>`).join("")
    : `<li style="padding:16px;color:var(--muted)">No subject matches “${esc(q)}”</li>`;
}
$("#openSearch").addEventListener("click", openSearch);
input.addEventListener("input", () => renderSearch(input.value));
input.addEventListener("keydown", (e) => {
  if (e.key === "Enter") { const a = $("a.on", results) || $("a", results); if (a) { location.hash = a.getAttribute("href"); closeSearch(); } }
});
search.addEventListener("click", (e) => { if (e.target === search || e.target.closest("a")) closeSearch(); });
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") { closeViewer(); closeSearch(); }
  if (e.key === "/" && search.hidden && document.activeElement.tagName !== "INPUT") { e.preventDefault(); openSearch(); }
});

/* ---------- router ---------- */
function route() {
  const m = location.hash.match(/^#\/year\/(\d)(?:\/sem\/(\d))?(?:\/([\w]+))?/);
  closeViewer();
  if (m) {
    $("#home").hidden = true;
    $("#view").hidden = false;
    showYear(+m[1], m[2] ? +m[2] : undefined);
    if (m[3]) {
      const el = document.getElementById(m[3]);
      if (el) { el.scrollIntoView({ behavior: "smooth", block: "center" }); el.animate([{ outlineColor: "transparent" }, { outline: "2px solid var(--c)" }, { outlineColor: "transparent" }], { duration: 1600 }); }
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
