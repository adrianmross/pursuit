import type { Metadata } from "next"
import { Footer, Layout, Navbar } from "nextra-theme-docs"
import { Banner } from "nextra/components"
import { getPageMap } from "nextra/page-map"
import "nextra-theme-docs/style.css"
import { PRODUCT_NAME } from "@/lib/brand"
import "./globals.css"

export const metadata: Metadata = {
  title: {
    default: `${PRODUCT_NAME} docs`,
    template: `%s — ${PRODUCT_NAME} docs`,
  },
  // Same brand icon as the dashboard; served by the daemon at the root.
  icons: {
    icon: [{ url: "/favicon.ico", sizes: "48x48" }, { url: "/favicon.svg", type: "image/svg+xml" }],
    apple: "/apple-touch-icon.png",
  },
  // Feed readers and bots find the release feed from any docs page.
  alternates: { types: { "application/atom+xml": "/docs/changelog.xml", "application/feed+json": "/docs/changelog.json" } },
  description: "API and CLI reference for pursuit, a job-application tracker you can use hosted or self-host.",
  // The dashboard's link preview card. Absolute instead of a metadataBase, which would also point a
  // self-hosted install's feed links above at hirepursuit.app.
  openGraph: {
    type: "website",
    siteName: PRODUCT_NAME,
    images: [{ url: "https://hirepursuit.app/brand/og.png", width: 1200, height: 630, alt: `${PRODUCT_NAME}. For your higher pursuits.` }],
  },
  twitter: { card: "summary_large_image" },
}

const navbar = (
  <Navbar logo={
      <>
        <img className="brand-logo brand-logo-light" src="/docs/brand/wordmark.svg" alt={PRODUCT_NAME} />
        <img className="brand-logo brand-logo-dark" src="/docs/brand/wordmark-reverse.svg" alt={PRODUCT_NAME} />
        <span className="brand-docs">docs</span>
      </>
    } projectLink="https://github.com/adrianmross/pursuit">
    <a href="/reference" className="nav-reference x:text-sm x:font-medium">
      API reference
    </a>
    <a href="/" className="x:text-sm x:font-medium">
      Dashboard
    </a>
  </Navbar>
)

// Same footer as the dashboard (web-app/components/SiteFooter.tsx); keep in step.
const footer = (
  <Footer className="hp-footer">
    <a href="/" className="hp-footer-brand" aria-label={PRODUCT_NAME}>
      <img className="brand-logo-light" src="/docs/brand/wordmark.svg" alt="" />
      <img className="brand-logo-dark" src="/docs/brand/wordmark-reverse.svg" alt="" />
    </a>
    <p className="hp-footer-credit">
      <span>
        Built with
        <svg aria-label="love" role="img" viewBox="0 0 24 24" className="hp-heart">
          <path d="M2 9.5a5.5 5.5 0 0 1 9.591-3.676.56.56 0 0 0 .818 0A5.49 5.49 0 0 1 22 9.5c0 2.29-1.5 4-3 5.5l-5.492 5.313a2 2 0 0 1-3 .019L5 15c-1.5-1.5-3-3.2-3-5.5" />
        </svg>
        by Adrian Ross
      </span>
      <span aria-hidden className="hp-footer-dot">·</span>
      <a href="https://github.com/adrianmross/pursuit/blob/main/LICENSE">MIT License © 2026</a>
    </p>
    <nav className="hp-footer-nav">
      <a href="/docs/">Docs</a>
      <a href="/reference">Reference</a>
      <a href="/privacy">Privacy</a>
      <a href="/terms">Terms</a>
      <a href="https://github.com/adrianmross/pursuit">GitHub</a>
    </nav>
  </Footer>
)

const banner = (
  <Banner storageKey="pursuit-docs-pre">
    Pre-release (0.x): the CLI, API and docs can change between any two versions. See what changed in the <a href="/docs/changelog">changelog</a>.
  </Banner>
)

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const pageMap = await getPageMap()
  return (
    <html lang="en" dir="ltr" suppressHydrationWarning>
      <body>
        <Layout
          banner={banner}
          navbar={navbar}
          footer={footer}
          pageMap={pageMap}
          docsRepositoryBase="https://github.com/adrianmross/pursuit/tree/main/docs-site"
        >
          {children}
        </Layout>
      </body>
    </html>
  )
}
