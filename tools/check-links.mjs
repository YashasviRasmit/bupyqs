// Checks the built site for broken internal links. Run it after tools/prerender.mjs:
//   node tools/prerender.mjs && node tools/check-links.mjs
// Every href and src that points inside the site, in every HTML page, and every URL in
// sitemap.xml, must resolve to a file, a page folder with index.html, or a redirect in
// vercel.json. Links to other sites are skipped.
import { readFileSync, readdirSync, existsSync, statSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const SITE = "https://bupyqs.vercel.app";
const redirects = new Set((JSON.parse(readFileSync(join(root, "vercel.json"), "utf8")).redirects ?? []).map((r) => r.source));

if (!existsSync(join(root, "sitemap.xml"))) {
  console.error("::error::sitemap.xml is missing. Run node tools/prerender.mjs first.");
  process.exit(1);
}

const SKIP_DIRS = new Set([".git", "node_modules", "papers", "vendor", "icons", ".github", "container"]);
function htmlFiles(dir) {
  const out = [];
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) {
      if (!SKIP_DIRS.has(name)) out.push(...htmlFiles(path));
    } else if (name.endsWith(".html")) out.push(path);
  }
  return out;
}

function resolves(url) {
  const path = decodeURI(url.split(/[?#]/)[0]).replace(/\/$/, "") || "/";
  if (path === "/") return existsSync(join(root, "index.html"));
  if (redirects.has(path)) return true;
  const target = join(root, path);
  if (existsSync(target) && statSync(target).isFile()) return true;
  return existsSync(join(target, "index.html"));
}

const broken = [];
let checked = 0;
const pages = htmlFiles(root);
for (const file of pages) {
  const html = readFileSync(file, "utf8");
  for (const [, url] of html.matchAll(/(?:href|src)="([^"]+)"/g)) {
    let link = url;
    if (link.startsWith(SITE)) link = link.slice(SITE.length) || "/";
    if (!link.startsWith("/") || link.startsWith("//")) continue; // other sites, mailto:, anchors
    if (link.startsWith("/_vercel/")) continue; // served by Vercel itself (Web Analytics)
    checked++;
    if (!resolves(link)) broken.push(`${relative(root, file)} links to ${url}`);
  }
}

const sitemap = readFileSync(join(root, "sitemap.xml"), "utf8");
const locs = [...sitemap.matchAll(/<loc>([^<]+)<\/loc>/g)].map((m) => m[1]);
if (locs.length === 0) broken.push("sitemap.xml lists no URLs");
for (const loc of locs) {
  checked++;
  if (!loc.startsWith(SITE) || !resolves(loc.slice(SITE.length) || "/")) broken.push(`sitemap.xml lists ${loc}`);
}

for (const b of [...new Set(broken)]) console.log(`::error::broken link: ${b}`);
console.log(`${pages.length} pages, ${locs.length} sitemap URLs, ${checked} links checked, ${new Set(broken).size} broken`);
process.exit(broken.length ? 1 : 0);
