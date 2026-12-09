#!/usr/bin/env bash
# Usage: scripts/lighthouse.sh https://your-app.vercel.app
# Warm up the services first (free tiers sleep!), then run Lighthouse on the key pages.
set -euo pipefail
base=${1:?base url}; out=docs/lighthouse; mkdir -p "$out"
for i in 1 2 3; do curl -fsS "$base/" >/dev/null && curl -fsS "$base/api/v1/gears?limit=1" >/dev/null; sleep 2; done
declare -A pages=([home]="/" [gear]="/gears/1" [login]="/login" [cart]="/cart")
for name in "${!pages[@]}"; do
  npx --yes lighthouse "$base${pages[$name]}" --only-categories=accessibility,performance \
    --chrome-flags="--headless=new" --output=html --output=json --output-path="$out/$name" --quiet
  node -e "const r=require('./$out/$name.report.json').categories;console.log('$name','a11y',Math.round(r.accessibility.score*100),'perf',Math.round(r.performance.score*100))"
done
