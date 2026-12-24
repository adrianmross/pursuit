import type { Metadata } from "next"
import "./globals.css"
import "@/lib/appkit"
import { PRODUCT_NAME } from "@/lib/brand"
import { getMe } from "@/lib/server"
import { Providers } from "./providers"

export const metadata: Metadata = {
  // Only the link preview image resolves against this. Self-hosted builds share the hosted site's
  // card; there is no canonical or og:url, so they never claim to be hirepursuit.app.
  metadataBase: new URL("https://hirepursuit.app"),
  title: {
    default: PRODUCT_NAME,
    template: `%s — ${PRODUCT_NAME}`,
  },
  description: "A job-application tracker. Agents prepare, you approve. Use it hosted or self-host it.",
  // Each page's own title and description fill in og:title and og:description.
  openGraph: {
    type: "website",
    siteName: PRODUCT_NAME,
    images: [{ url: "/brand/og.png", width: 1200, height: 630, alt: `${PRODUCT_NAME}. For your higher pursuits.` }],
  },
  twitter: { card: "summary_large_image" },
  icons: {
    icon: [{ url: "/favicon.ico", sizes: "48x48" }, { url: "/favicon.svg", type: "image/svg+xml" }],
    apple: "/apple-touch-icon.png",
  },
}

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const me = await getMe()
  return (
    <html lang="en" suppressHydrationWarning>
      <body className="min-h-svh">
        <Providers initialMe={me}>{children}</Providers>
        {/* Cloudflare Web Analytics (page views + Core Web Vitals). Read at build time; unset in self-hosted builds. */}
        {process.env.PURSUIT_CF_BEACON_TOKEN && (
          <script
            defer
            src="https://static.cloudflareinsights.com/beacon.min.js"
            data-cf-beacon={JSON.stringify({ token: process.env.PURSUIT_CF_BEACON_TOKEN })}
          />
        )}
      </body>
    </html>
  )
}
