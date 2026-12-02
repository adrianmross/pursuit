#!/bin/sh
# Builds a one-off server in bin/as-VERSION whose feed card is the announcement
# of an older release, so its What's new clip can be filmed the way it looked
# then. Only the card differs: the dashboard is today's. Nothing is committed.
#
#   sh docs-site/reel/build-as.sh 0.8.0
#
# It trims web-app/content/announcements.json to that release, empties the
# ones generated from CHANGELOG.md, builds, and puts both files back.
set -eu
V=${1:?release, such as 0.8.0}
cd "$(dirname "$0")/../.."
A=web-app/content/announcements.json
G=web-app/lib/releases.generated.json
cp "$A" "$A.keep"
trap 'mv "$A.keep" "$A"; rm -f "$G"; node scripts/changelog-docs.mjs >/dev/null' EXIT
python3 - "$A" "$V" <<'PY'
import json, sys
path, v = sys.argv[1:]
items = [a for a in json.load(open(path)) if a.get("release") == v]
if not items:
    sys.exit("no authored announcement for " + v)
json.dump(items, open(path, "w"), indent=2)
PY
node scripts/changelog-docs.mjs
echo '[]' > "$G"
(cd web-app && npm ci --silent && npm run build:self-hosted)
rm -rf internal/dashboard/dist
cp -r web-app/out internal/dashboard/dist
(cd docs-site && npm ci --silent && npm run build)
cp -r docs-site/out internal/dashboard/dist/docs
mkdir -p bin
CGO_ENABLED=0 go build -o "bin/as-$V" ./cmd/pursuit
echo "built bin/as-$V"
