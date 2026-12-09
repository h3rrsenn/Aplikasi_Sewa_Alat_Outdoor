#!/usr/bin/env bash
# Usage: scripts/coverage.sh <coverprofile> <path-regex> <min-percent> <label>
# Statement coverage over the files matching <path-regex> (generated sqlc code and tests excluded).
set -euo pipefail
profile=$1; re=$2; min=$3; label=$4
read -r total covered < <(awk -v re="$re" '
  NR==1 {next}
  { split($1, a, ":"); f=a[1]
    if (f !~ re || f ~ /_test\.go$/ || f ~ /\.sql\.go$/ || f ~ /\/(db|models)\.go$/) next
    n[$1]=$2; if ($3 > c[$1]) c[$1]=$3 }
  END { for (k in n) { t+=n[k]; if (c[k]>0) cv+=n[k] } print t+0, cv+0 }' "$profile")
if [ "$total" -eq 0 ]; then echo "$label: no statements matched $re"; exit 1; fi
pct=$(awk -v c="$covered" -v t="$total" 'BEGIN{printf "%.1f", c*100/t}')
echo "$label: ${pct}% (${covered}/${total} statements, minimum ${min}%)"
awk -v p="$pct" -v m="$min" 'BEGIN{exit !(p+0 >= m+0)}' || { echo "::error::$label coverage ${pct}% is below ${min}%"; exit 1; }
