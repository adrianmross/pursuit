// Writes public/robots.txt and public/sitemap.xml for hirepursuit.app: the
// public dashboard pages plus every page of the docs export. Runs at the end
// of scripts/vercel-build.sh.
import { readdirSync, writeFileSync } from "node:fs"
import { fileURLToPath } from "node:url"

const SITE = "https://hirepursuit.app"
const root = fileURLToPath(new URL("../", import.meta.url))
const docs = readdirSync(`${root}docs-site/out`, { recursive: true })
  .filter((f) => f.endsWith(".html"))
  .map((f) => f.replace(/\.html$/, "").replace(/(^|\/)index$/, ""))
  .filter((p) => !/(^|\/)_|^404$/.test(p))
  .sort()
if (!docs.includes("getting-started")) throw new Error("no docs pages in docs-site/out; build it first")
const paths = ["/", "/privacy", "/terms", "/reference", ...docs.map((p) => `/docs/${p}`)]

writeFileSync(`${root}public/sitemap.xml`, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${paths.map((p) => `  <url><loc>${SITE}${p}</loc></url>`).join("\n")}
</urlset>
`)
// The API answers crawlers with 401s; keep them out of it.
writeFileSync(`${root}public/robots.txt`, `User-agent: *
Disallow: /v1/

Sitemap: ${SITE}/sitemap.xml
`)
