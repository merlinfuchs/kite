# Deploying

Scripts to deploy kite.onl, docs.kite.onl and api.kite.onl from a local checkout to a single server. The web app runs as a Next.js server, the docs are static files, and Caddy routes API requests to the service cluster that runs the app. Deploying the web app or docs never restarts the bots.

```shell
cp deploy/.env.example deploy/.env   # once, then set DEPLOY_HOST

./deploy/web.sh                # kite.onl
./deploy/web.sh --rollback     # restart with the previous build
./deploy/docs.sh               # docs.kite.onl
./deploy/service.sh            # api.kite.onl and the bots
./deploy/service.sh --rollback # restart with the previous binary
./deploy/support.sh            # support bot, also takes --rollback
./deploy/caddy.sh              # Caddy itself, also takes --rollback
./deploy/server.sh             # Caddy config and systemd units
```

They need `pnpm`, `go`, `rsync` and SSH access to the server. The server needs Node.js 20.9 or newer at `NODE_BIN` for the web app.

## Configuration

`config.env` holds the production setup: number of clusters, ports, domains, paths and versions. `Caddyfile`, `caddy.service`, `kite-service@.service`, `kite-shared.service`, `kite-web.service` and `kite-support.service` are generated from it by `generate.sh`. Don't edit them by hand, CI checks they're up to date.

The clusters and the Kite bot run as the `kite` user, the support bot as `kite-support`, Caddy as `caddy` and the web server as a throwaway user. `server.sh` creates the users and makes `kite.toml` and `kite-support.toml` readable by them. Everything else stays root's, so the services can't change their own binaries or configs, or write anywhere but their temp dir. Caddy also writes its certificates to `/var/lib/caddy` and its access logs to `/var/log/caddy`.

To change the number of clusters, set `CLUSTER_COUNT`, run `./deploy/generate.sh`, commit, and run `./deploy/server.sh`. It restarts all clusters, since apps move between them, and switches Caddy over to the new routing.

`service.sh` runs pending migrations once with the new binary while the old one keeps running, then restarts all clusters and the Kite bot at once. Migrations have to work with the running version. Each cluster also migrates when it starts, which finds nothing left to do.

`web.sh` builds the Next.js server on your machine, so it refuses builds with native modules, which would be for the wrong platform. It stops the server, swaps in the new build and starts it, which takes about a second in which pages fail. If the new build doesn't answer within 30 seconds, it goes back to the previous one. Caddy serves `public/` from the build and `/_next/static` from `WEB_DIR`, which keeps the assets of old builds for tabs still open on them.

After deploying, `web.sh` sends the pages in `sitemap-pages.xml` whose text changed to [IndexNow](https://www.indexnow.org), so Bing and other search engines that use it crawl them again. The key is `INDEXNOW_KEY` in `config.env`, which `web.sh` puts into the build as `<key>.txt`. The marketplace pages are left out, their counts change all the time. Live numbers on other pages, like the homepage stats, need `data-indexnow-ignore` on an element with only the number as its text.

## Caddy

Caddy serves all domains, gets their certificates from Let's Encrypt and renews them itself. It offers post-quantum key exchange (X25519MLKEM768) to clients that support it. Let's Encrypt checks the domains over plain HTTP or TLS, so the firewall has to allow port 80 as well as 443. HTTP/3 also needs UDP on port 443.

`caddy.sh` builds Caddy on your machine with [xcaddy](https://github.com/caddyserver/xcaddy), at the versions in `config.env`. It adds two plugins: [caddy-ratelimit](https://github.com/mholt/caddy-ratelimit) for the rate limits, and the one in `caddy/`, which sends requests for an app to the cluster that runs it. That plugin has a copy of `util.CluserForKey` and its tests, so change both or neither. Replacing the binary restarts Caddy, which drops open connections. `server.sh` checks the config with the installed binary, as the `caddy` user, before reloading.

The access logs roll over once a day and are deleted after 14 days, which the privacy policy promises.

## Moving from nginx

kite.onl used to be served by nginx, with a certificate from certbot. To switch:

1. On the server, check that `/etc/nginx/sites-enabled` only has `kite`. Sites in other files would go down with nginx, add them to the Caddyfile first.
2. Run `./deploy/caddy.sh`, then `./deploy/server.sh`. They install Caddy and its config without starting it, nginx keeps serving.
3. On the server, `ufw allow 443/udp` for HTTP/3, then `systemctl disable --now nginx && systemctl enable --now caddy`. Requests fail for the few seconds until Caddy has its certificates.
4. Check that requests for apps go to the cluster that runs them. Each answer has the cluster's index in `X-Cluster-Index`, which should be 3, 2, 1 and 0 for these, with 4 clusters:

   ```shell
   for id in 1234567890123456789 1300000000000000002 1300000000000000004 1300000000000000003; do
     curl -s -o /dev/null -D - "https://api.kite.onl/v1/apps/$id/commands" | grep -i x-cluster-index
   done
   ```

To go back, `systemctl disable --now caddy && systemctl enable --now nginx`, which uses its old config and certificate. certbot can't renew that one while Caddy holds port 80, it expires on 2027-02-21. Once Caddy has run for a while, `apt remove nginx certbot` and delete `/etc/nginx/kite-tls`, `/var/www/acme` and `/etc/letsencrypt/renewal-hooks/deploy/kite-nginx`.
