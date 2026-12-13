#!/usr/bin/env bash
# Builds Caddy for the server with caddy-ratelimit and the plugin in
# deploy/caddy, puts it in CADDY_DIR and restarts Caddy if it's running, which
# drops open connections. Pass --rollback to restart with the previous binary
# instead. deploy/server.sh installs the config.
source "$(dirname "$0")/common.sh"

restart="$REMOTE_SUDO
  if systemctl is-active --quiet caddy; then
    \$S systemctl restart caddy
    sleep 2
    if ! systemctl is-active --quiet caddy; then
      systemctl status --no-pager caddy
      exit 1
    fi
    echo 'Caddy is running'
  fi"

if [ "${1:-}" = "--rollback" ]; then
  ssh -t "$DEPLOY_HOST" "set -e
  cd '$CADDY_DIR'
  mv caddy.prev caddy
  $restart"
  exit
fi

build="$(mktemp -d)"
trap 'rm -rf "$build"' EXIT

# xcaddy runs here and builds Caddy for the server. The repo's go.work would
# pull Caddy's dependencies into the other modules.
GOWORK=off GOBIN="$build" go install "github.com/caddyserver/xcaddy/cmd/xcaddy@$XCADDY_VERSION"
(
  cd "$build"
  GOWORK=off CGO_ENABLED=0 GOOS=linux GOARCH="$SERVICE_ARCH" ./xcaddy build "$CADDY_VERSION" \
    --with "github.com/mholt/caddy-ratelimit@$CADDY_RATELIMIT_VERSION" \
    --with "github.com/kitecloud/kite/deploy/caddy=$ROOT/deploy/caddy" \
    --output "$build/caddy"
)

scp "$build/caddy" "$DEPLOY_HOST:/tmp/kite-caddy"
ssh -t "$DEPLOY_HOST" "set -e
  $REMOTE_SUDO
  \$S install -d -m 755 '$CADDY_DIR'
  cd '$CADDY_DIR'
  \$S install -m 755 /tmp/kite-caddy caddy.new
  rm -f /tmp/kite-caddy
  # A new version could reject the installed config, which deploy/server.sh
  # checked with the old one. Checked like there, as the user Caddy runs as.
  if [ -f '$CADDY_CONF_PATH' ] && ! \$S runuser -u caddy -- env XDG_DATA_HOME=/var/lib XDG_CONFIG_HOME=/var/lib/caddy/config \\
    ./caddy.new validate --adapter caddyfile --config '$CADDY_CONF_PATH'; then
    echo 'The new Caddy rejects the installed config, keeping the previous one'
    \$S rm caddy.new
    exit 1
  fi
  if [ -f caddy ]; then \$S cp -p caddy caddy.prev; fi
  \$S mv caddy.new caddy
  ./caddy version
  $restart"
