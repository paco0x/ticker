#!/usr/bin/env bash
set -euo pipefail
repo=paco0x/ticker
out=dist/site
mkdir -p "$out"
cp site/{app.js,index.html,style.css,icon.png,sonoma.jpg} Assets/watchlist-{en,zh-Hans}.png "$out/"
latest=$(gh api "repos/$repo/releases/latest" --jq .id)
gh api "repos/$repo/releases?per_page=100" | jq -e --argjson latest "$latest" '
  map(select(.draft == false and .prerelease == false))
  | sort_by(.published_at) | reverse
  | (map(select(.id == $latest)) + map(select(.id != $latest)))[:5]
  | if .[0].id != $latest then error("Latest stable release missing") else . end
  | map({tag_name, published_at, body, assets: [.assets[] |
      select(.state == "uploaded") | .browser_download_url | select(test("\\.(dmg|exe)$"; "i"))]})
' > "$out/releases.json"
