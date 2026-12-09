#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
git switch -C integration/mob3 main
while read -r p; do
    case "$p" in ''|\#*) continue;; esac
    git cherry-pick "$p"
done < patch-stack/series
