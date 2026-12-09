#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
series=$(git show patch-stack:patch-stack/series | grep -v '^#' | grep -v '^$')
git switch -C integration/mob3 main
for p in $series; do
    git cherry-pick "$p"
done
