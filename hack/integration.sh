#!/usr/bin/env bash
# Starts, stops and runs the integration environment: a real Home Assistant and
# a real MQTT broker, under Docker (CI) or Apple's `container` (a Mac without a
# Docker daemon).
#
#   hack/integration.sh up     start both, wait for Home Assistant's HTTP API
#   hack/integration.sh down   remove both and the temporary /config
#   hack/integration.sh test   up, run the suite, down (down runs on failure too)
#   hack/integration.sh logs   print Home Assistant's log
#
# KUBEASSISTANT_TEST_RUNTIME picks docker or container; unset, the first that
# answers wins, docker first. Onboarding (user, token, MQTT config entry) is
# done by the suite itself, over Home Assistant's HTTP API, so it is the same
# code under both runtimes.
set -euo pipefail

# Pinned: the suite checks our reading of Home Assistant's behaviour, and
# against a moving target it would prove nothing. Bump deliberately, and
# record the version in UPSTREAM.md.
HA_IMAGE=ghcr.io/home-assistant/home-assistant:2026.11.3
MQTT_IMAGE=eclipse-mosquitto:2

HA_NAME=kubeassistant-it-ha
MQTT_NAME=kubeassistant-it-mqtt
HA_PORT=${KUBEASSISTANT_TEST_HA_PORT:-18123}
MQTT_PORT=${KUBEASSISTANT_TEST_MQTT_PORT:-11883}

ROOT=$(cd "$(dirname "$0")/.." && pwd)
STATE=${KUBEASSISTANT_TEST_STATE:-${TMPDIR:-/tmp}/kubeassistant-integration}
STATE=${STATE%/}
ENV_FILE=$STATE/env

runtime() {
	if [[ -n ${KUBEASSISTANT_TEST_RUNTIME:-} ]]; then
		echo "$KUBEASSISTANT_TEST_RUNTIME"
	elif command -v docker >/dev/null && docker info >/dev/null 2>&1; then
		echo docker
	elif command -v container >/dev/null && container system status >/dev/null 2>&1; then
		echo container
	else
		echo "neither a Docker daemon nor Apple container is running" >&2
		exit 1
	fi
}

# address prints a container's IP on its runtime's default network: Home
# Assistant reaches the broker there, not through the host's published port.
address() {
	case $RUNTIME in
	docker) docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$1" ;;
	container) container inspect "$1" | jq -r '.[0].status.networks[0].ipv4Address' | cut -d/ -f1 ;;
	esac
}

up() {
	down
	mkdir -p "$STATE/config"
	cp "$ROOT/test/integration/config/configuration.yaml" "$STATE/config/"

	# The loop restarts mosquitto in place when the suite kills it, keeping the
	# container's address, which Home Assistant's MQTT entry holds. Without
	# persistence the restarted broker has forgotten every retained message.
	"$RUNTIME" run -d --name "$MQTT_NAME" -p "$MQTT_PORT:1883" "$MQTT_IMAGE" \
		sh -c "printf 'listener 1883\nallow_anonymous true\n' > /tmp/mosquitto.conf && while true; do mosquitto -c /tmp/mosquitto.conf; sleep 1; done" \
		>/dev/null
	"$RUNTIME" run -d --name "$HA_NAME" -p "$HA_PORT:8123" -e TZ=UTC \
		-v "$STATE/config:/config" "$HA_IMAGE" >/dev/null

	local broker_host
	broker_host=$(address "$MQTT_NAME")
	if [[ -z $broker_host ]]; then
		echo "could not read the broker's container address" >&2
		exit 1
	fi

	cat >"$ENV_FILE" <<-EOF
		KUBEASSISTANT_TEST_HA_URL=http://127.0.0.1:$HA_PORT
		KUBEASSISTANT_TEST_BROKER_URL=tcp://127.0.0.1:$MQTT_PORT
		KUBEASSISTANT_TEST_HA_BROKER_HOST=$broker_host
		KUBEASSISTANT_TEST_RUNTIME=$RUNTIME
		KUBEASSISTANT_TEST_MQTT_CONTAINER=$MQTT_NAME
	EOF

	# /api/onboarding needs no token and answers once the HTTP server is up.
	local deadline=$((SECONDS + 300))
	until curl -fsS -o /dev/null "http://127.0.0.1:$HA_PORT/api/onboarding" 2>/dev/null; do
		if ((SECONDS > deadline)); then
			echo "Home Assistant did not answer within 300s" >&2
			logs >&2
			exit 1
		fi
		sleep 2
	done
	echo "Home Assistant is up ($RUNTIME, $HA_IMAGE); environment in $ENV_FILE"
}

down() {
	# One at a time: given a name that does not exist, rm stops early.
	"$RUNTIME" rm -f "$HA_NAME" >/dev/null 2>&1 || true
	"$RUNTIME" rm -f "$MQTT_NAME" >/dev/null 2>&1 || true
	# Under Docker on Linux, Home Assistant writes /config as root, so the
	# runner's user cannot delete what it left. A throwaway container, root by
	# default, can.
	if ! rm -rf "$STATE" 2>/dev/null; then
		"$RUNTIME" run --rm --entrypoint rm -v "$STATE:/state" "$MQTT_IMAGE" -rf /state/config
		rm -rf "$STATE"
	fi
}

logs() {
	"$RUNTIME" logs "$HA_NAME" 2>&1 || true
}

run_suite() {
	set -a
	# shellcheck disable=SC1090
	source "$ENV_FILE"
	set +a
	cd "$ROOT"
	go test -tags integration ./test/integration/... -v -count=1 -timeout 15m
}

RUNTIME=$(runtime)
case ${1:-} in
up) up ;;
down) down ;;
logs) logs ;;
test)
	up
	status=0
	run_suite || status=$?
	if ((status != 0)); then
		echo "--- Home Assistant log (MQTT and errors) ---"
		logs | grep -E 'ERROR|WARNING|mqtt' | tail -200 || true
	fi
	down
	exit "$status"
	;;
*)
	echo "usage: $0 up|down|test|logs" >&2
	exit 2
	;;
esac
