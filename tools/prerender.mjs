// Writes a real HTML file for every year, semester, subject and paper page, plus sitemap.xml.
// Each file is index.html with its own <title>, description, canonical URL, share preview,
// breadcrumb data and the semester's paper list already in the HTML, so search engines and
// link previews (WhatsApp, Instagram) see the right content without running JavaScript.
// The app takes over as usual once it loads.
//
// Run: node tools/prerender.mjs   (Vercel runs it on every deploy, see vercel.json)
import { readFileSync, writeFileSync, mkdirSync, rmSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import vm from "node:vm";

const ROOT = join(dirname(fileURLToPath(import.meta.url)), "..");
const SITE = "https://bupyqs.vercel.app";
const UNI = "Bennett University";

const ctx = { window: {} };
vm.runInNewContext(readFileSync(join(ROOT, "data.js"), "utf8"), ctx);
const DATA = ctx.window.PYQ_DATA;
const EXTRA = ctx.window.SYLLABUS_EXTRA || [];
const template = readFileSync(join(ROOT, "index.html"), "utf8");

// same helpers as app.js
const ordinal = (n) => n + ({ 1: "st", 2: "nd", 3: "rd" }[n] || "th");
const yearLabel = (y) => `${ordinal(y)} Year`;
const semsOf = (y) => [y * 2 - 1, y * 2];
const yearOfSem = (s) => Math.ceil(s / 2);
const semPath = (s) => `/year/${yearOfSem(s)}/sem/${s}`;
const subjectHref = (c) => `${semPath(c.sem)}/${c.code}`;
const slug = (p) => `${p.title}-${p.year}`.toLowerCase().replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "");
const paperHref = (c, p) => `${subjectHref(c)}/${slug(p)}`;
const fileUrl = (p) => "/" + p.file.replace(/^\//, "");
const subjectsIn = (s) => DATA.filter((c) => c.sem === s);
const countPapers = (list) => list.reduce((n, c) => n + c.papers.length, 0);
const plural = (n, w) => `${n} ${w}${n === 1 ? "" : "s"}`;
const esc = (s) => String(s).replace(/[&<>"']/g, (ch) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[ch]);
const list = (items) => (items.length < 3 ? items.join(" and ") : `${items.slice(0, -1).join(", ")} and ${items.at(-1)}`);
const clip = (s, n = 158) => (s.length <= n ? s : s.slice(0, s.lastIndexOf(" ", n - 1)) + "…");

function head({ title, description, path, crumbs }) {
  const url = SITE + path;
  const ld = crumbs
    ? {
        "@context": "https://schema.org",
        "@type": "BreadcrumbList",
        itemListElement: crumbs.map(([name, p], i) => ({ "@type": "ListItem", position: i + 1, name, item: SITE + p })),
      }
    : {
        "@context": "https://schema.org",
        "@type": "WebSite",
        name: "bupyqs",
        alternateName: ["BU PYQs", `${UNI} previous year question papers`],
        url: SITE + "/",
        description,
        inLanguage: "en",
      };
  return `<!-- seo: tools/prerender.mjs rewrites this block for every page -->
  <title>${esc(title)}</title>
  <meta name="description" content="${esc(description)}" />
  <link rel="canonical" href="${url}" />
  <meta property="og:type" content="website" />
  <meta property="og:site_name" content="bupyqs" />
  <meta property="og:title" content="${esc(title)}" />
  <meta property="og:description" content="${esc(description)}" />
  <meta property="og:url" content="${url}" />
  <meta property="og:image" content="${SITE}/icons/og.jpg" />
  <meta property="og:image:width" content="1200" />
  <meta property="og:image:height" content="630" />
  <meta name="twitter:card" content="summary_large_image" />
  <script type="application/ld+json">${JSON.stringify(ld)}</script>
  <!-- /seo -->`;
}

// The semester view as plain HTML (same markup app.js renders, minus animation state).
function semesterBody(sem) {
  const yn = yearOfSem(sem);
  const subs = subjectsIn(sem);
  const crumbs = `<a href="/" data-nav><i class="ph ph-arrow-left" aria-hidden="true"></i>All years</a><span aria-hidden="true">/</span><span>${yearLabel(yn)}</span>`;
  const sub = subs.length
    ? `${ordinal(sem)} semester, ${plural(subs.length, "subject")} and ${plural(countPapers(subs), "paper")}`
    : `${ordinal(sem)} semester`;
  const tabs = semsOf(yn)
    .map((s) => `<button class="tab" role="tab" aria-selected="${s === sem}" data-sem="${s}">Semester ${s}<span class="n">${countPapers(subjectsIn(s))}</span></button>`)
    .join("");
  const extra = EXTRA.filter((c) => c.sem === sem);
  const extraHtml = extra.length
    ? `<div class="extra"><p class="extra-h">Also in this semester, no papers yet</p><div class="extra-list">${extra.map((c) => `<span class="xchip"><b>${c.code}</b>${esc(c.name)}</span>`).join("")}</div></div>`
    : "";
  const grid = subs.length
    ? subs
        .map(
          (c) => `<article class="subj${c.papers.length > 4 ? " tall" : ""}" id="${c.code}"><header><p class="code">${c.code}${c.newCode ? `<span class="now">now ${c.newCode}</span>` : ""}</p><h3>${esc(c.name)}</h3>${c.tag ? `<span class="tag">${esc(c.tag)}</span>` : ""}</header><ul class="papers">${c.papers
            .map(
              (p) => `<li class="paper"><a class="open" href="${paperHref(c, p)}" data-nav><i class="ph ph-file-text" aria-hidden="true"></i><span class="t">${esc(p.title)}</span><span class="yr">${esc(p.year)}</span></a><a class="dl" href="${fileUrl(p)}" aria-label="Download ${esc(c.name)} ${esc(p.title)} ${esc(p.year)}"><i class="ph ph-download-simple" aria-hidden="true"></i></a></li>`,
            )
            .join("")}</ul></article>`,
        )
        .join("") + extraHtml
    : `<div class="empty"><b>No exam papers here</b><span>Semester ${sem} is mostly project work.</span></div>` + extraHtml;
  return { crumbs, title: yearLabel(yn).toLowerCase(), sub, tabs, grid };
}

function page(path, meta, sem) {
  let html = template.replace(/<!-- seo:[\s\S]*?<!-- \/seo -->/, head({ ...meta, path }));
  if (sem) {
    const b = semesterBody(sem);
    html = html
      .replace('<main id="home" class="home">', '<main id="home" class="home" hidden>')
      .replace('<section id="view" class="view" hidden>', '<section id="view" class="view">')
      .replace('<nav class="crumbs" id="crumbs" aria-label="Breadcrumb"></nav>', `<nav class="crumbs" id="crumbs" aria-label="Breadcrumb">${b.crumbs}</nav>`)
      .replace('<h1 class="kawaii small" id="viewTitle"></h1>', `<h1 class="kawaii small" id="viewTitle">${b.title}</h1>`)
      .replace('<p class="view-sub" id="viewSub"></p>', `<p class="view-sub" id="viewSub">${b.sub}</p>`)
      .replace('<div class="tabs" id="semTabs" role="tablist"></div>', `<div class="tabs" id="semTabs" role="tablist">${b.tabs}</div>`)
      .replace('<div class="subjects" id="subjects"></div>', `<div class="subjects" id="subjects">${b.grid}</div>`);
  }
  const file = join(ROOT, path, "index.html");
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, html);
  urls.push(path);
}

const urls = [];
rmSync(join(ROOT, "year"), { recursive: true, force: true });

// home: only the <head> changes (index.html already holds the home block)
const total = countPapers(DATA);
const homeMeta = {
  title: `${UNI} Previous Year Question Papers, B.Tech CSE | bupyqs`,
  description: `Free previous year question papers (PYQs) for ${UNI} B.Tech CSE: ${total} mid and end semester papers across ${DATA.length} subjects, sorted by year, semester and subject.`,
};
writeFileSync(join(ROOT, "index.html"), template.replace(/<!-- seo:[\s\S]*?<!-- \/seo -->/, head({ ...homeMeta, path: "/" })));
urls.push("/");

for (let yn = 1; yn <= 4; yn++) {
  for (const sem of semsOf(yn)) {
    const subs = subjectsIn(sem);
    const semCrumbs = [["Home", "/"], [`${yearLabel(yn)}, semester ${sem}`, semPath(sem)]];
    page(
      semPath(sem),
      {
        title: `Semester ${sem} Previous Year Papers (${yearLabel(yn)}), ${UNI} B.Tech CSE | bupyqs`,
        description: clip(
          subs.length
            ? `${plural(countPapers(subs), "previous year paper")} for ${UNI} B.Tech CSE semester ${sem}: ${list(subs.map((c) => c.name))}.`
            : `${UNI} B.Tech CSE semester ${sem} (${yearLabel(yn)}). This semester is mostly project work, so there are no exam papers yet.`,
        ),
        crumbs: semCrumbs,
      },
      sem,
    );
    for (const c of subs) {
      const codes = c.newCode ? `${c.code} / ${c.newCode}` : c.code;
      const subCrumbs = [...semCrumbs, [c.name, subjectHref(c)]];
      page(
        subjectHref(c),
        {
          title: `${c.name} (${codes}) Previous Year Question Papers | ${UNI} | bupyqs`,
          description: clip(`${c.name} (${codes}) previous year question papers for ${UNI} B.Tech CSE semester ${sem}: ${list(c.papers.map((p) => `${p.title} ${p.year}`))}. Free to view and download.`),
          crumbs: subCrumbs,
        },
        sem,
      );
      for (const p of c.papers) {
        page(
          paperHref(c, p),
          {
            title: `${c.name} ${p.title} ${p.year} Question Paper (${c.code}) | ${UNI} | bupyqs`,
            description: clip(`${c.name} (${codes}) ${p.title} ${p.year} question paper from ${UNI} B.Tech CSE semester ${sem}. View it in your browser or download the PDF for free.`),
            crumbs: [...subCrumbs, [`${p.title} ${p.year}`, paperHref(c, p)]],
          },
          sem,
        );
      }
    }
  }
}

const today = new Date().toISOString().slice(0, 10);
writeFileSync(
  join(ROOT, "sitemap.xml"),
  `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls
    .map((u) => `  <url><loc>${SITE}${u}</loc><lastmod>${today}</lastmod></url>`)
    .join("\n")}\n</urlset>\n`,
);
console.log(`prerendered ${urls.length} pages and sitemap.xml`);
