# Upstream

kubeassistant is bound to homeassistant-go, which supplies the publishing MQTT client and the Home
Assistant configuration types the CRDs are generated from, to paho.golang for the subscribing
connection, to Home Assistant's MQTT behaviour, and to Kubernetes through controller-runtime. This
file says which versions it was built and checked against.

```yaml
- name: homeassistant-go
  kind: go-module
  module: github.com/taumatix/homeassistant-go
  version: v1.0.0
  checked: 2026-11-30
  note: >-
    the publishing MQTT client, and the domains/ packages `make generate` reads to derive the
    per-domain CRD surface. A new Home Assistant domain or option reaches kubeassistant only by
    regenerating against a newer release. This release was generated from Home Assistant core
    2026.11.3. It is commit fd4eb84; an earlier tag of the same name was removed, and a machine
    that fetched it has to clear its module cache. Its Subscribe is not used: see
    internal/hagobroker/reader.go.

- name: paho.golang
  kind: go-module
  module: github.com/eclipse/paho.golang
  version: v0.24.0
  checked: 2026-11-30
  note: the subscribing MQTT 5 connection (internal/hagobroker)

- name: home-assistant-image
  kind: literal
  value: "ghcr.io/home-assistant/home-assistant:2026.11.3"
  checked: 2026-12-05
  note: >-
    the Home Assistant the integration suite targets (HA_IMAGE in hack/integration.sh), the same
    core release homeassistant-go v1.0.0 was generated from. Its onboarding uses this release's
    HTTP API, read from the image's source: see test/integration/onboarding_test.go.

- name: home-assistant-websocket-api
  kind: literal
  value: "ghcr.io/home-assistant/home-assistant:2026.11.3"
  checked: 2026-12-05
  note: >-
    mirroring reads config/device_registry/list, config/entity_registry/list,
    config/area_registry/list, config_entries/get, get_states and the state_changed and
    *_registry_updated events, and calls call_service. internal/hamirror/testdata holds this
    version's literal answers; the event names were read from its source. test/mirror/ha.sh runs
    this image and make test-mirror passed against it on 2026-12-05.

- name: mosquitto-image
  kind: literal
  value: "eclipse-mosquitto:2"
  checked: 2026-12-05
  note: the broker the integration suite targets (MQTT_IMAGE in hack/integration.sh)

- name: controller-runtime
  kind: go-module
  module: sigs.k8s.io/controller-runtime
  version: v0.25.2
  checked: 2026-11-27
  note: with k8s.io/* v0.37.1 and envtest 1.37.0 (ENVTEST_K8S_VERSION in the Makefile and ci.yml)
```
