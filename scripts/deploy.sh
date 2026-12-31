#!/usr/bin/env bash
# Puts the newest commit of main on the server (Oracle Cloud): make deploy
# The image is built here and sent over SSH: the server has 1 GB of memory, too little to compile Go.
# The server needs a clone of this repo from GitHub, with its own .env, and Docker Compose.
#
# Settings live outside the repo, in ~/.config/bosho/deploy.env:
#   DEPLOY_HOST=ubuntu@203.0.113.10    required
#   DEPLOY_DIR=/home/ubuntu/bosho      required; the clone on the server
#   DEPLOY_KEY=$HOME/.ssh/oracle.key   optional; the SSH private key file
#   DEPLOY_URL=https://bosho.food      optional; checked from outside at the end
#   DEPLOY_IMAGE=bosho-app             optional; what "docker compose config --images" prints there
#   DEPLOY_PLATFORM=linux/amd64        optional; linux/arm64 when "uname -m" there says aarch64
#   DEPLOY_SUDO=1                      optional; when docker needs sudo on the server
set -euo pipefail
cd "$(dirname "$0")/.."
die() { echo "deploy: $*" >&2; exit 1; }

conf="${DEPLOY_CONFIG:-$HOME/.config/bosho/deploy.env}"
[ -f "$conf" ] || die "no $conf yet. Create it with DEPLOY_HOST and DEPLOY_DIR (see the top of scripts/deploy.sh)."
. "$conf"
[ -n "${DEPLOY_HOST:-}" ] && [ -n "${DEPLOY_DIR:-}" ] || die "set DEPLOY_HOST and DEPLOY_DIR in $conf"
image="${DEPLOY_IMAGE:-bosho-app}"
ssh=(ssh -o ConnectTimeout=15)
[ -z "${DEPLOY_KEY:-}" ] || ssh+=(-i "$DEPLOY_KEY")
docker=docker; [ "${DEPLOY_SUDO:-0}" != 1 ] || docker="sudo docker"
label=org.opencontainers.image.revision

# Only what is committed and on GitHub is deployed.
[ "$(git branch --show-current)" = main ] || die "switch to main first"
[ -z "$(git status --porcelain)" ] || die "there are uncommitted changes; commit them first"
git fetch -q origin main
new=$(git rev-parse HEAD)
[ "$new" = "$(git rev-parse origin/main)" ] || die "main and GitHub differ; run git push (or git pull) first"

# The running version comes from the image's label, not from the clone, which may have been pulled
# without a restart.
old=$("${ssh[@]}" "$DEPLOY_HOST" "bash -s -- $(printf '%q %q %q' "$DEPLOY_DIR" "$docker" "$label")" <<'REMOTE'
set -euo pipefail
cd "$1"
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
  echo "Files were edited on the server:" >&2; git status --short --untracked-files=no >&2; exit 1
fi
id=$($2 compose ps -q app </dev/null)
[ -z "$id" ] || $2 inspect --format "{{index .Config.Labels \"$3\"}}" $id </dev/null
REMOTE
) || die "could not check $DEPLOY_DIR on $DEPLOY_HOST; nothing changed"

echo "Server: $DEPLOY_HOST"
if [ -z "$old" ] || ! git cat-file -e "$old^{commit}" 2>/dev/null; then
  echo "The running version is not known. Run make backup first: this may change the live database."
else
  if [ "$old" = "$new" ]; then echo "The server already runs ${new:0:7}; it will be sent and started again."
  else echo "Changes:"; git --no-pager log --oneline "$old..$new"; fi
  migrations=$(git diff --name-only --diff-filter=A "$old" "$new" -- internal/database/migrations)
  if [ -n "$migrations" ]; then
    echo; echo "This changes the live database. Run make backup first if you have not today:"; echo "$migrations"
  fi
fi
echo
read -r -p "Deploy ${new:0:7} to the live site? Type yes: " answer || true
[ "${answer:-}" = yes ] || die "stopped, nothing changed"

docker build --platform "${DEPLOY_PLATFORM:-linux/amd64}" --label "$label=$new" -t "$image:$new" .
echo "Sending the image..."
docker save "$image:$new" | gzip | "${ssh[@]}" "$DEPLOY_HOST" "gunzip | $docker load" || die "sending failed; the live site was not touched"
docker rmi "$image:$new" >/dev/null || true

# The replaced image stays on the server as :old, and comes back if the new one is not healthy.
"${ssh[@]}" "$DEPLOY_HOST" "bash -s -- $(printf '%q %q %q %q' "$DEPLOY_DIR" "$new" "$docker" "$image")" <<'REMOTE' || die "failed; see the messages above"
set -euo pipefail
{   # read whole before it runs, so no command below can swallow the rest of it
cd "$1"
git fetch -q origin main
git checkout -q main
git merge -q --ff-only "$2"
before=$($3 image inspect --format '{{.Id}}' "$4:old" 2>/dev/null || true)
had=; if $3 image inspect "$4:latest" >/dev/null 2>&1; then $3 tag "$4:latest" "$4:old"; had=1; fi
$3 tag "$4:$2" "$4:latest"
if ! $3 compose up -d --no-build --wait --wait-timeout 120; then
  $3 compose logs --tail=40 app || true
  if [ -n "$had" ]; then
    echo "The new version is not healthy. Bringing the old one back..." >&2
    $3 tag "$4:old" "$4:latest"
    $3 compose up -d --no-build --wait --wait-timeout 120 && echo "The old version is running again." >&2
  fi
  exit 1
fi
$3 compose logs --tail=10 app
$3 rmi "$4:$2" >/dev/null || true
[ -z "$before" ] || $3 rmi "$before" >/dev/null 2>&1 || true   # the one before the old one
exit 0
} </dev/null
REMOTE

if [ -n "${DEPLOY_URL:-}" ]; then
  curl -fsS --retry 5 --retry-delay 2 --retry-all-errors --max-time 15 "$DEPLOY_URL/healthz" >/dev/null || die "the app is healthy on the server, but $DEPLOY_URL does not answer"
  echo "$DEPLOY_URL answers."
fi
echo "Deployed ${new:0:7}."
