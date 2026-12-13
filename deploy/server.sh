#!/usr/bin/env bash
# Regenerates the Caddy config and the systemd units, installs them and the
# kernel settings in deploy/sysctl.conf on the server and reloads Caddy. When the number of clusters changed, all clusters
# are restarted at once, since apps move between them. Otherwise unit changes
# take effect with the next deploy/service.sh, deploy/support.sh or
# deploy/caddy.sh. The web server is restarted every time.
source "$(dirname "$0")/common.sh"

"$ROOT/deploy/generate.sh"

scp "$ROOT/deploy/Caddyfile" "$DEPLOY_HOST:/tmp/kite-Caddyfile"
scp "$ROOT/deploy/caddy.service" "$DEPLOY_HOST:/tmp/kite-caddy.service"
scp "$ROOT/deploy/kite-service@.service" "$DEPLOY_HOST:/tmp/kite-service@.service"
scp "$ROOT/deploy/kite-shared.service" "$DEPLOY_HOST:/tmp/kite-shared.service"
scp "$ROOT/deploy/kite-web.service" "$DEPLOY_HOST:/tmp/kite-web.service"
scp "$ROOT/deploy/kite-support.service" "$DEPLOY_HOST:/tmp/kite-support.service"
scp "$ROOT/deploy/sysctl.conf" "$DEPLOY_HOST:/tmp/kite-sysctl.conf"
ssh -t "$DEPLOY_HOST" "set -e
  $REMOTE_SUDO

  if [ ! -x '$CADDY_DIR/caddy' ]; then
    echo 'Caddy is missing, run deploy/caddy.sh first'
    exit 1
  fi

  # The services run as their own users, which can read their config but not
  # change it or their binaries. Set up before the units, which a crash
  # restart picks up right away.
  for user in kite kite-support caddy; do
    id -u \$user >/dev/null 2>&1 || \$S useradd --system --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin \$user
  done
  \$S chown root:kite '$SERVICE_DIR' '$SERVICE_DIR/kite.toml'
  \$S chown root:kite-support '$SUPPORT_DIR' '$SUPPORT_DIR/kite-support.toml'
  \$S chmod 750 '$SERVICE_DIR' '$SUPPORT_DIR'
  \$S chmod 640 '$SERVICE_DIR/kite.toml' '$SUPPORT_DIR/kite-support.toml'

  \$S install -m 644 /tmp/kite-service@.service /etc/systemd/system/kite-service@.service
  \$S install -m 644 /tmp/kite-shared.service /etc/systemd/system/kite-shared.service
  \$S install -m 644 /tmp/kite-web.service /etc/systemd/system/kite-web.service
  \$S install -m 644 /tmp/kite-support.service /etc/systemd/system/kite-support.service
  \$S install -m 644 /tmp/kite-caddy.service /etc/systemd/system/caddy.service
  \$S systemctl daemon-reload
  \$S install -m 644 /tmp/kite-sysctl.conf /etc/sysctl.d/60-kite.conf
  \$S sysctl -q -p /etc/sysctl.d/60-kite.conf

  # Running before Caddy sends pages to it, and checked before anything else
  # changes, so a broken web server doesn't stop this halfway.
  \$S systemctl enable kite-web
  \$S systemctl restart kite-web
  $REMOTE_WAIT_FOR_WEB

  enabled=\$(ls /etc/systemd/system/multi-user.target.wants/ | grep '^kite-service@' | sort | xargs)
  wanted=\$(for i in \$(seq 0 $((CLUSTER_COUNT - 1))); do echo kite-service@\$i.service; done | sort | xargs)
  if [ \"\$enabled\" != \"\$wanted\" ]; then
    echo \"Clusters changed from '\$enabled' to '\$wanted', restarting all of them\"
    if [ -n \"\$enabled\" ]; then \$S systemctl disable --now \$enabled; fi
    \$S systemctl enable --now \$wanted
  fi
  # Started the first time, later unit changes take effect with the next
  # deploy/service.sh like for the clusters.
  \$S systemctl enable --now kite-shared

  # Checked as the user Caddy runs as, in the directories it uses, so the
  # check can't leave files there that Caddy can't change.
  \$S install -d -o caddy -g caddy -m 755 /var/lib/caddy /var/log/caddy
  if ! \$S runuser -u caddy -- env XDG_DATA_HOME=/var/lib XDG_CONFIG_HOME=/var/lib/caddy/config \\
    '$CADDY_DIR/caddy' validate --adapter caddyfile --config /tmp/kite-Caddyfile; then
    echo 'Invalid Caddy config, keeping the previous one'
    exit 1
  fi

  rm -f /tmp/kite-Caddyfile.prev
  if [ -f '$CADDY_CONF_PATH' ]; then \$S cp '$CADDY_CONF_PATH' /tmp/kite-Caddyfile.prev; fi
  \$S install -D -m 644 /tmp/kite-Caddyfile '$CADDY_CONF_PATH'
  if systemctl is-active --quiet caddy; then
    # Caddy keeps the running config when it rejects the new one.
    if ! \$S systemctl reload caddy; then
      echo 'Caddy rejected the config, restoring the previous one'
      \$S cp /tmp/kite-Caddyfile.prev '$CADDY_CONF_PATH'
      exit 1
    fi
  else
    \$S systemctl enable --now caddy
  fi

  rm -f /tmp/kite-Caddyfile /tmp/kite-Caddyfile.prev /tmp/kite-caddy.service /tmp/kite-service@.service /tmp/kite-shared.service /tmp/kite-web.service /tmp/kite-support.service /tmp/kite-sysctl.conf"
