#!/usr/bin/env bash
# Renders the link-preview images in public/images/og/ from the HTML in this
# folder, at 1200 x 630. Needs Google Chrome or Chromium, and network access to
# Google Fonts for JetBrains Mono.
#
#   tools/ogimage/render.sh
#   CHROME=/path/to/chromium CHROME_FLAGS=--no-sandbox tools/ogimage/render.sh
#
# Read the PNGs before committing them.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
out=$(cd "$here/../../public/images/og" && pwd)
chrome=${CHROME:-"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}

for name in the-gpl time-layout; do
	# CHROME_FLAGS is split into words on purpose.
	# shellcheck disable=SC2086
	"$chrome" --headless --disable-gpu --hide-scrollbars \
		--force-device-scale-factor=1 --window-size=1200,630 \
		--virtual-time-budget=10000 ${CHROME_FLAGS:-} \
		--screenshot="$out/$name.png" "file://$here/$name.html"
	echo "wrote $out/$name.png"
done
