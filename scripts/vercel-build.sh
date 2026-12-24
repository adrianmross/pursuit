#!/bin/sh
# Builds the dashboard and docs into internal/dashboard/dist for the Go
# function to embed. Lives in a script because vercel.json caps buildCommand
# at 256 characters.
#
# web-app builds in its static-export mode (self-hosted) here, same as a
# self-hosted `pursuit serve` embeds it — this keeps today's deploy shape
# (one Go function serving everything) working as-is with the new Next.js
# dashboard. Running web-app as a real Next.js server on Vercel, for true
# SSR/streaming, is a separate, bigger reconfiguration (routing split,
# Vercel project settings) — not done by this script.
set -e
# The account sign-in (Better Auth via Neon Auth) only renders when this is
# set at build time. The Neon integration provides the URL under other names.
NEXT_PUBLIC_NEON_AUTH_URL=${NEXT_PUBLIC_NEON_AUTH_URL:-${VITE_NEON_AUTH_URL:-$NEON_AUTH_BASE_URL}}
export NEXT_PUBLIC_NEON_AUTH_URL
# Browser error reports and product events (appkit-ui's telemetry, set up in web-app/lib/appkit.tsx). Unset
# keeps both off.
NEXT_PUBLIC_SENTRY_DSN=${PURSUIT_WEB_SENTRY_DSN:-}
NEXT_PUBLIC_POSTHOG_KEY=${PURSUIT_POSTHOG_KEY:-}
NEXT_PUBLIC_POSTHOG_HOST=${PURSUIT_POSTHOG_HOST:-}
export NEXT_PUBLIC_SENTRY_DSN NEXT_PUBLIC_POSTHOG_KEY NEXT_PUBLIC_POSTHOG_HOST
node scripts/changelog-docs.mjs
(cd web-app && npm ci && npm run build:self-hosted)
rm -rf internal/dashboard/dist
cp -r web-app/out internal/dashboard/dist
(cd docs-site && npm ci && npm run build)
cp -r docs-site/out internal/dashboard/dist/docs
# Hashed assets also go to public/, which Vercel serves from the CDN before
# the catch-all rewrite. Otherwise a page load fans out a few dozen function
# invocations that all queue behind one cold boot. Pages stay on the function.
mkdir -p public/docs
echo 'pages are served by api/index.go' > public/.keep
cp -r web-app/out/_next web-app/out/brand public/
cp -r docs-site/out/_next public/docs/
# robots.txt and sitemap.xml describe hirepursuit.app, so they only go to the
# CDN and never into the binary that self-hosted installs run.
node scripts/sitemap.mjs
