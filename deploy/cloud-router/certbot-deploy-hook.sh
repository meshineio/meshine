#!/bin/sh
# Certbot runs this after each certificate it renews. XConn loads a renewed certificate only
# when it restarts. deploy.sh installs this file in /etc/letsencrypt/renewal-hooks/deploy.
# TODO: send SIGHUP instead, which keeps clients connected, once xconnio/xconn#362 is done.
set -eu

[ "${RENEWED_LINEAGE:-}" = /etc/letsencrypt/live/api.deskconn.com ] || exit 0

# deploy.sh's lock: wait for a running deployment rather than restart the router during it.
exec flock /run/lock/deskconn-xconn-deploy.lock docker restart -t 3 deskconn-xconn
