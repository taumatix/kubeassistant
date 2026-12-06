#!/bin/sh
# Starts a Home Assistant for the mirroring end-to-end test with Apple's
# `container` CLI, or with docker when `container` is absent, and prints the
# variable the test reads. Usage:
#
#   eval "$(test/mirror/ha.sh up)"   # start, export KUBEASSISTANT_TEST_HA_URL
#   make test-mirror
#   test/mirror/ha.sh down
#
# The test onboards the instance itself, so a fresh state directory is all it
# needs. The image is the one UPSTREAM.md pins as home-assistant-mirror-image.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
port=${KUBEASSISTANT_TEST_HA_PORT:-18124}
tag=${KUBEASSISTANT_TEST_HA_TAG:-2026.11.3}
name=kubeassistant-mirror-ha
state=${TMPDIR:-/tmp}/kubeassistant-mirror-ha

runtime() {
	if command -v container >/dev/null 2>&1; then
		echo container
	else
		echo docker
	fi
}

down() {
	"$(runtime)" rm -f "$name" >/dev/null 2>&1 || true
	rm -rf "$state"
}

up() {
	down
	mkdir -p "$state/config"
	cp -R "$here/config/." "$state/config/"
	rt=$(runtime)
	if [ "$rt" = container ]; then
		container run -d --name "$name" -p "$port:8123" -e TZ=UTC -c 4 -m 2048M \
			-v "$state/config:/config" "ghcr.io/home-assistant/home-assistant:$tag" >/dev/null
	else
		docker run -d --name "$name" -p "$port:8123" -e TZ=UTC \
			-v "$state/config:/config" "ghcr.io/home-assistant/home-assistant:$tag" >/dev/null
	fi

	i=0
	until curl -fs "http://127.0.0.1:$port/api/onboarding" >/dev/null 2>&1; do
		i=$((i + 1))
		[ "$i" -lt 120 ] || { echo "Home Assistant did not come up" >&2; exit 1; }
		sleep 3
	done
	echo "export KUBEASSISTANT_TEST_HA_URL=http://127.0.0.1:$port/"
}

case "${1:-}" in
up) up ;;
down) down ;;
*) echo "usage: $0 up|down" >&2; exit 2 ;;
esac
