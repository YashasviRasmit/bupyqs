// Page titles, shared by app.js (in the browser) and tools/prerender.mjs (at deploy),
// so a page keeps the same title after the app takes over. Kept near 60 characters,
// which is about what Google shows before cutting a title off.
const UNI = "Bennett University";
const MAX = 62;
const ordinal = (n) => n + ({ 1: "st", 2: "nd", 3: "rd" }[n] || "th");

export const fit = (max, ...options) => options.find((o) => o.length <= max) ?? options.at(-1);

export const homeTitle = () => `${UNI} PYQs: B.Tech CSE Past Papers | bupyqs`;

export const semTitle = (sem) => fit(MAX, `Semester ${sem} PYQs, B.Tech CSE | ${UNI}`, `Semester ${sem} PYQs | ${UNI}`);

export const subjectTitle = (c) =>
  fit(MAX, `${c.name} (${c.code}) PYQs | ${UNI}`, `${c.name} (${c.code}) PYQs | BU`, `${c.name} PYQs | ${UNI}`, `${c.name} PYQs`);

export const paperTitle = (c, p) =>
  fit(
    MAX,
    `${c.name} ${p.title} ${p.year} (${c.code}) | ${UNI}`,
    `${c.name} ${p.title} ${p.year} (${c.code}) | BU`,
    `${c.name} ${p.title} ${p.year} | BU`,
    `${c.name} ${p.title} ${p.year}`,
  );

export const yearLabel = (y) => `${ordinal(y)} Year`;
