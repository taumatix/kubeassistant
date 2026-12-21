# kubeassistant

> **Beta.** Its test suites run against a real Home Assistant and a real API server, but it
> has had little use outside them. The CRDs are `v1`; until 1.0 a change that
> cannot be additive is named in the [CHANGELOG](CHANGELOG.md). See [Stability](#stability).
> Documentation: <https://kubeassistant.taumatix.dev>.

A Kubernetes operator that publishes Kubernetes objects to Home Assistant as
devices, built on [homeassistant-go](https://github.com/taumatix/homeassistant-go)
(`github.com/taumatix/homeassistant-go`, a required module dependency).

A **binding** selects objects of one kind by label. Each matching object becomes
one Home Assistant device, and each entity of the device maps to a field of the
object: a Deployment's `spec.replicas`, a CronJob's `spec.suspend`, a custom
resource's status. Commands from Home Assistant are written back into the field.
Nothing is added to the target object: no label, annotation, finalizer or owner
reference.

Optionally it also works the other way: [Home Assistant devices mirrored into
the cluster](#mirroring-home-assistant-into-kubernetes-optional) over Home
Assistant's WebSocket API, readable and operable as Kubernetes objects. Both
directions are in beta ([Stability](#stability)).

## A binding

```yaml
apiVersion: kubeassistant.taumatix.dev/v1
kind: DeviceBinding
metadata: {name: media, namespace: home}
spec:
  target:
    apiVersion: apps/v1
    kind: Deployment
    selector: {matchLabels: {tier: media}}   # {} selects every object of the kind
  device:                                     # every string is a Go template over the object
    name: "{{ .metadata.name }}"
    manufacturer: Kubernetes
    model: "{{ .kind }}"
  entities:
    replicas:
      platform: number
      path: .spec.replicas
      options: {number: {min: 0, max: 3}}
    ready:
      platform: sensor
      path: .status.readyReplicas
```

The Deployment `home/jellyfin` labelled `tier: media` becomes the device
`ns_home_media_jellyfin`, with a number entity that scales it and a sensor
reporting its ready replicas.

- `path` names one field: `.`-separated keys, with `["a.b"]` for a key that
  contains a dot, such as `.metadata.labels["app.kubernetes.io/name"]`. List
  elements cannot be addressed.
- `channels` replaces `path` for a domain with several controls, such as
  `climate`. It maps each control, spelled as Home Assistant spells it
  (`mode`, `temperature`, `fan_mode`), to a path. Only the controls listed are
  announced.
- `readOnly: true` publishes a controllable domain without accepting commands.
  A path under `.status` or `.metadata` is always read-only, and the API server
  rejects a controllable entity with no path outside them. Home Assistant
  requires a command topic for a controllable domain's plain control, so one is
  still announced and Home Assistant still shows the control; what it sends is
  dropped, and the entity keeps showing the field's value.
- `options` carries the full Home Assistant configuration of the entity's
  domain, generated from homeassistant-go for all 32 domains.
  `name`, `deviceClass`, `unitOfMeasurement`, `stateClass`, `icon` and
  `entityCategory` sit directly on the entity as shorthand.

A device template that names an absent key, such as
`{{ .metadata.labels.version }}` on an object without that label, is an error
reported on the binding rather than a device named `<no value>`.

### Two scopes

A `DeviceBinding` is namespaced and selects objects in its own namespace only.
A `ClusterDeviceBinding` is cluster-scoped: it selects across namespaces, narrowed
by `target.namespaceSelector` (unset selects every namespace), and can target
cluster-scoped kinds such as `Node`.

```yaml
apiVersion: kubeassistant.taumatix.dev/v1
kind: ClusterDeviceBinding
metadata: {name: media}
spec:
  target:
    apiVersion: apps/v1
    kind: Deployment
    selector: {matchLabels: {tier: media}}
    namespaceSelector: {matchLabels: {home: "true"}}
  device: {name: "{{ .metadata.namespace }}/{{ .metadata.name }}"}
  entities:
    replicas: {platform: number, path: .spec.replicas}
```

Device ids are `ns_<namespace>_<binding>_<object>` for a `DeviceBinding` and
`cluster_<binding>_<namespace>_<object>` (or `cluster_<binding>_<object>` for a
cluster-scoped object) for a `ClusterDeviceBinding`. Kubernetes names never hold
`_`, so ids do not collide, and two bindings on one object are two devices. A
`.` in a name becomes `__`, since a discovery id cannot hold a dot.

`status.devices` lists what the binding published. A target that stops
matching, or is deleted, is retracted on the next reconcile by diffing against
it, including one deleted while the operator was down. Deleting the binding
retracts all of its devices before its finalizer is released.

The conditions say what is wrong when nothing appears: `TargetWatched=False`
with reason `Forbidden`, `KindNotFound` or `ClusterScopedKind`, and `Ready=False`
with `InvalidEntities`, `InvalidPath` or `RenderFailed`. `InvalidPath` is a path
the target kind's published schema does not declare, such as a misspelling, or a
writable entity on an object or a list. The reasons are constants in `api/v1`
(`ReasonInvalidPath` and the rest) and keep their meaning within v1.

`status.entities` says what the operator made of each entity, so every broken
path shows at once rather than the first:

```yaml
status:
  entities:
  - name: replicas
    platform: number
    fields:
    - path: .spec.replicas
      type: integer        # from the target kind's published schema
      writable: true       # Home Assistant commands write it
  - name: replicaz
    platform: number
    fields:
    - path: .spec.replicaz
      writable: true
      reason: InvalidPath
      message: Deployment has no field .spec.replicaz
```

An entity its platform cannot serve carries `reason: InvalidEntity` itself; a
path not checked yet, because the API server publishes no schema for a CRD
installed a moment ago, carries `SchemaUnpublished` and is checked again 30
seconds later. Each change of `Ready`'s status or reason is also recorded as an
Event on the binding (`kubectl events --for devicebinding/<name>`), once per
transition, beside the `CommandRefused` and `CommandFailed` events a command
that is not written leaves. A binding that is not ready for one of these
reasons keeps its devices in Home Assistant but takes no commands until it is
valid again.

## State and commands

On any change to a target, the value at each path is published retained: a
string as is, a number in decimal, a bool as the domain's `payloadOn` or
`payloadOff` (default `ON` and `OFF`), and a map or list as JSON. An absent field
publishes nothing, so Home Assistant shows the entity as unknown.

A command is converted to the type the target kind's schema declares for the
field, read from the OpenAPI v3 schema the API server publishes: a `number` field
holding `20` accepts `20.5`, a `text` entity on an absent integer field writes an
integer, and an int-or-string field such as `maxSurge` takes `3` as an integer
and `25%` as a string. Where the schema says nothing, as under
`x-kubernetes-preserve-unknown-fields`, the value the field holds decides, and
where it is absent too, the domain does: `number` is numeric, `switch` is a bool,
anything else a string.

A payload that does not convert, such as `2.5` for an integer field, is refused
with a Warning event `CommandRefused` on the binding and is not written. A write
the API server rejects is a `CommandFailed` event.

`status.commands` on the binding keeps the last command each control received,
whether it was written or not, so `kubectl get devicebinding media -o yaml` shows
what Home Assistant asked for last:

```yaml
status:
  commands:
    - control: replicas
      deviceID: ns_media_media_jellyfin
      target: {namespace: media, name: jellyfin}
      payload: "2.5"
      reason: CommandRefused
      message: '"2.5" is not an integer'
      time: "2026-12-12T21:40:07Z"
```

A control keeps one entry, replaced by its next command, and a binding keeps the
16 newest. The list is written under its own field manager,
`kubeassistant-commands`.

## How ownership works

A command is written as a JSON merge patch of that one field, with field
manager `home-assistant`. The API server records `home-assistant` as the
field's owner, taking it from whichever manager held it before, as a forced
apply would:

```console
$ kubectl get deployment jellyfin -n home -o yaml --show-managed-fields
```

It is not a Server-Side Apply: an apply declares every field its manager owns,
so applying one field at a time would delete the fields earlier commands set.

**This races with GitOps, deliberately.** ArgoCD will re-apply its declared
value and take the field back. That is the ordinary operator-versus-GitOps race,
the same one HPA has with `replicas`. The alternative, a wall switch that does
not work, is worse. Scope `ignoreDifferences` to the bound paths if you want
Home Assistant to win, or bind them `readOnly` if you want Kubernetes to.

## Security

A binding acts with the operator's permissions, not its author's. Anyone who can
create a `DeviceBinding` in a namespace can read, and through commands write, any
field of any kind the operator can reach in that namespace. **Granting create on
`DeviceBinding` is granting that reach**; grant it as you would write access to
those kinds.

The operator's own RBAC is the policy. The shipped ClusterRole
(`config/rbac/role.yaml`) grants nothing on targets. Add a rule for each kind you
want to expose: `get`, `list` and `watch` to publish it, and `patch` for commands.

A `DeviceBinding` needs them in its own namespace only. The operator watches a
kind in each namespace whose `DeviceBinding`s use it, so a Role is enough. To
expose Deployments in `home` and nowhere else (this is
`config/samples/target_rbac.yaml`):

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata: {name: kubeassistant-targets, namespace: home}
rules:
- apiGroups: [apps]
  resources: [deployments]
  verbs: [get, list, watch, patch]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata: {name: kubeassistant-targets, namespace: home}
roleRef: {apiGroup: rbac.authorization.k8s.io, kind: Role, name: kubeassistant-targets}
subjects:
- {kind: ServiceAccount, name: kubeassistant, namespace: kubeassistant}
```

A `ClusterDeviceBinding` needs them across the cluster, so use a ClusterRole
with the same rules and a ClusterRoleBinding. While a `ClusterDeviceBinding`
uses a kind, the operator watches it with one cluster-wide informer, which
serves that kind's `DeviceBinding`s too; when the last one goes, it returns to
one informer per namespace. An informer stops when no binding uses it.

Before watching a kind, the operator asks the API server (a
`SelfSubjectAccessReview`) whether it may list and watch it, in the binding's
namespace for a `DeviceBinding` and across the cluster for a
`ClusterDeviceBinding`; a binding whose kind is forbidden
reports `TargetWatched=False` with reason `Forbidden` and is retried every
minute, so a grant takes effect without touching the binding. Bindings that
already published keep their devices while forbidden.

Field types come from `/openapi/v3`, which Kubernetes lets every authenticated
user read through the default `system:discovery` role; the operator needs no
grant for it.

`Secret` is refused as a target whatever the RBAC says: publishing to MQTT puts
the value on a broker every Home Assistant client can read.

## Mirroring Home Assistant into Kubernetes (optional)

The other direction. Started with `--ha-url` and `--ha-token-file`, the
operator holds a connection to Home Assistant's WebSocket API and mirrors the
devices you select into the cluster. Without those flags nothing of this runs.
Its kinds are `kubeassistant.taumatix.dev/v1`, under the same guarantee as the
bindings ([Stability](#stability)).

`config/mirror` is the install with mirroring on: `config/default` plus the
two flags and the token, mounted read-only from the Secret
`kubeassistant-homeassistant`. Create a long-lived access token in Home
Assistant under your profile, Security, then:

```console
$ kubectl -n kubeassistant create secret generic kubeassistant-homeassistant \
    --from-file=token=./homeassistant-token
$ kubectl apply --server-side -k config/mirror
```

The pods do not start without that Secret. Point `--ha-url` at your Home
Assistant in an overlay, as for the broker ([Install](#install)); the default is
`http://homeassistant.homeassistant.svc:8123`. Only the leader holds the
connection.

**A `HomeAssistantMirror` creates one `HomeAssistantDevice` per selected
device** in its namespace:

```yaml
apiVersion: kubeassistant.taumatix.dev/v1
kind: HomeAssistantMirror
metadata: {name: kitchen, namespace: home}
spec:
  selector:                 # every list that is set must match; {} selects every device
    areas: [kitchen]        # area ids
    integrations: [hue]     # integration domains
    labels: [kubernetes]    # Home Assistant label ids
    deviceIDs: []           # device registry ids
  control: true             # let the devices be operated; also needs --ha-control
```

```console
$ kubectl get hadevice -n home
NAME                      NAME             AREA      CONNECTED
kitchen-lights-179b1471   Kitchen Lights   Kitchen   True
```

The status carries the device's registry details and every enabled entity
with its state and attributes (a string as is, anything else as JSON). Access
tokens are left out and `token=` in a URL is redacted, so a camera's stream
does not leak to whoever can read the object. State changes are written at
most once per `--ha-sync-interval` (default 5s) per device, and only when
something changed.

A device Home Assistant removes, or that stops matching, is deleted, but only
on the strength of a registry read over a live connection: an outage deletes
nothing. Deleting the mirror deletes its devices. Home Assistant is never
modified by any of this.

**Commands.** Writing `spec.entities` operates the device:

```yaml
spec:
  entities:
    light.kitchen_lights: {state: "on", data: {brightness: "128"}}
    cover.garage_door: {state: closed}
    cover.hall_window: {service: set_cover_position, data: {position: "30"}}
```

`state` maps to the domain's service: `on`/`off` to `turn_on`/`turn_off`, a
`number`, `text` or `select` value to `set_value`/`select_option`, a climate's
mode to `set_hvac_mode`, a cover's or valve's `open`/`closed`, a lock's
`locked`/`unlocked`, and so on. `service` names any service outright. Each
`data` value is read as JSON when it parses, so `"128"` is a number and
`"[255, 0, 0]"` a list.

A command is **sent once, when its entry changes**, not reconciled. Turning the
light off with the wall switch afterwards does not make the operator turn it
back on. `status.commands` records what was sent (`light.turn_on`) or why not,
including Home Assistant's own refusal. To send the same entry again, change it
or remove and re-add it. A command that finds no connection waits for one.

**A `HomeAssistantEntityBinding` writes entity states into an object you
already have**, the reverse of a `DeviceBinding`:

```yaml
apiVersion: kubeassistant.taumatix.dev/v1
kind: HomeAssistantEntityBinding
metadata: {name: weather, namespace: home}
spec:
  target: {apiVersion: v1, kind: ConfigMap, name: weather}
  fields:
  - {entityID: sensor.outside_temperature, path: .data.temperature}
  - {entityID: sensor.outside_temperature, attribute: unit_of_measurement, path: .data.unit}
```

Values are written as a JSON merge patch of the fields that changed, with
field manager `home-assistant-mirror`, converted to the type the target kind's
schema declares: `15.6` is a number in a number field and `"15.6"` in a
ConfigMap. Where the schema says nothing, the value the field holds decides,
and an absent field gets the string. A path the schema does not declare is
refused, as for a command. `unavailable` and `unknown` are not written: the
field keeps its last value. `.status` paths and `Secret` targets are refused.
The operator needs `get` and `patch` on the target, as for a binding
(`config/samples/target_rbac.yaml` grants one ConfigMap).

**Security.** Creating a `HomeAssistantMirror` reads every device the token can
see. With `--ha-control` and `control: true`, write access to
`homeassistantdevices` in a namespace operates those devices, locks and
garage doors included. Grant it as you would the keys. Control is off unless
both are set.

## Stability

`DeviceBinding`, `ClusterDeviceBinding`, `HomeAssistantMirror`,
`HomeAssistantDevice` and `HomeAssistantEntityBinding` are
`kubeassistant.taumatix.dev/v1`, and kubeassistant is in **beta**. The aim is that
changes within v1 are additive only: a new optional field, a newly accepted
value, a newly supported domain, and a binding that one release accepts keeps being
accepted and keeps meaning the same thing. Until 1.0 that is an intention rather
than a promise: a change that cannot be additive ships in a minor release and is
named under "Changed" in the [CHANGELOG](CHANGELOG.md). From 1.0 a breaking change
needs a `v2` API version and a `MIGRATION.md`, with v1 still served across at
least one minor release. What 1.0 waits for is
[ROADMAP.md](ROADMAP.md), entry 12.

These behaviours are what the API is built around, and the last to change:

- **A `Secret` is refused as a target**, by the API server, whatever the RBAC
  says.
- **`target.selector` is required.** `{}` selects every object of the kind;
  leaving it out is an error rather than a silent "everything".
- **Device ids** are `ns_<namespace>_<binding>_<object>` for a `DeviceBinding`
  and `cluster_<binding>[_<namespace>]_<object>` for a `ClusterDeviceBinding`,
  with a `.` in any name part encoded as `__`. Home Assistant keys a device's
  entities on its id, so a changed id would orphan every entity and its
  history; these ids do not change within v1.
- **Path syntax**: `.`-separated keys, with `["c.d"]` for a key that contains a
  dot, as in `.a.b["c.d"]`. List indices are not accepted; supporting them
  later is additive.
- **Commands** are written as a JSON merge patch of the one field the entity
  maps, with field manager `home-assistant`, converted to the type the target
  kind's schema declares ([State and commands](#state-and-commands)).
- **State encoding**: a string as is, a number in decimal, a bool as the
  domain's `payloadOn`/`payloadOff` (default `ON`/`OFF`), a map or list as JSON,
  and an absent field publishes nothing.

One exception is outside kubeassistant's control: `platform` and `options` are
generated from Home Assistant's own configuration, so a domain or option Home
Assistant removes leaves the schema when [UPSTREAM.md](UPSTREAM.md) moves to
that release. The changelog names any such removal.

For mirroring:

- **Off unless asked for.** Nothing connects to Home Assistant without
  `--ha-url`, and nothing operates a device without both `--ha-control` and the
  mirror's `control: true`.
- **Selection**: every list of `spec.selector` that is set must match, any
  value within a list does, and `{}` selects every enabled device.
- **Object names and labels**: a mirrored device is named
  `<slug of the integration's name for it>-<first 8 characters of its id>` and
  labelled `kubeassistant.taumatix.dev/mirror` and
  `kubeassistant.taumatix.dev/device-id`. Renaming a device in Home Assistant
  does not rename the object.
- **Deletion only from a live read**: a `HomeAssistantDevice` is deleted when
  Home Assistant's registry, read over a live connection, no longer has the
  device or the mirror no longer selects it. An outage deletes nothing.
- **Commands are edge-triggered**: an entry of `spec.entities` is sent once
  when it changes, and `status.commands` records the hash it was sent under, so
  neither a restart nor a change made in Home Assistant sends it again.
  `state` maps to the services listed in [Commands](#mirroring-home-assistant-into-kubernetes-optional);
  `data` values are read as JSON where they parse.
- **Attribute encoding**: a string as is, anything else as JSON; an access
  token is never copied and `token=` in a URL is redacted.
- **Entity bindings** write a JSON merge patch with field manager
  `home-assistant-mirror`, typed from the target's schema, and never write
  `unavailable` or `unknown`.

## Install

`config/default` installs the operator into the namespace `kubeassistant`: the
CRDs, a ServiceAccount, the ClusterRole and its binding, a Role for the leader
election Lease, a two-replica Deployment of `ghcr.io/taumatix/kubeassistant:v0.2.0`,
and a PodDisruptionBudget that keeps one replica up through a node drain. The
pod runs non-root, with a read-only root filesystem, every capability dropped
and the `RuntimeDefault` seccomp profile; the namespace enforces the
`restricted` Pod Security profile. Logs are JSON; `--zap-devel` switches to
readable text.

**There is no `v0.2.0` image yet** (checked 2026-12-21: the release workflow's push to
`ghcr.io` was refused with `permission_denied: read_package`, so none was published), and the
Deployment cannot pull one. Until there is, build the image from the tag for your
cluster's architecture, push it to a registry you control, and point your overlay
at it with `images:`.

```console
$ git clone --branch v0.2.0 https://github.com/taumatix/kubeassistant
$ docker build -t registry.example.com/kubeassistant:v0.2.0 kubeassistant
$ docker push registry.example.com/kubeassistant:v0.2.0
```

1. Create the namespace and, if the broker needs them, the broker credentials.
   The broker Secret is optional: without it the operator connects anonymously.

   ```console
   $ kubectl create namespace kubeassistant
   $ kubectl -n kubeassistant create secret generic kubeassistant-broker \
       --from-literal=username=kubeassistant --from-file=password=./broker-password
   ```

2. Write an overlay that points at your broker:

   ```yaml
   # my-kubeassistant/kustomization.yaml
   apiVersion: kustomize.config.k8s.io/v1beta1
   kind: Kustomization
   resources:
   # config/mirror instead of config/default turns mirroring on
   - https://github.com/taumatix/kubeassistant//config/default?ref=v0.2.0
   patches:
   - target: {kind: Deployment, name: kubeassistant}
     patch: |-
       - op: replace
         path: /spec/template/spec/containers/0/args/1
         value: --broker=mqtts://mosquitto.example:8883
   ```

   `args/1` is `--broker`; `args/0` is `--leader-elect`.

3. Install, then grant the kinds you want to expose (see [Security](#security)).
   The sample grants Deployments in the namespace `home`:

   ```console
   $ kubectl apply --server-side -k my-kubeassistant
   $ kubectl apply --server-side -f config/samples/target_rbac.yaml
   ```

4. Create a binding. `config/samples/devicebinding.yaml` binds Deployments
   labelled `tier: media` in the namespace `home`.

`make manifests` prints what `config/default` builds.

### Flags

| Flag | Default | |
|---|---|---|
| `--broker` | `tcp://localhost:1883` | `tcp://` or `mqtt://`; `mqtts://`, `ssl://` or `tls://` for TLS. Credentials in the URL are refused. |
| `--broker-username` | `$KUBEASSISTANT_BROKER_USERNAME` | Username for both connections. |
| `--broker-password-file` | | File holding the password, read on every connect, so a rotated Secret mounted as a volume applies at the next reconnect. |
| `--broker-ca-file` | | PEM CAs to trust for a TLS broker, besides the system's. |
| `--client-id` | `kubeassistant` | The read connection is `<client-id>-reader`. |
| `--discovery-prefix` | `homeassistant` | |
| `--leader-elect` | `false` (`true` in the manifest) | One replica leads; only it connects to the broker. |
| `--leader-election-namespace` | the pod's | Needed when running outside a cluster with `--leader-elect`. |
| `--sweep-settle`, `--sweep-allow-empty` | `3s`, `false` | The orphan sweep, below. |
| `--metrics-bind-address`, `--health-probe-bind-address` | `:8080`, `:8081` | `/healthz` and `/readyz` are on the probe address. |
| `--ha-url`, `--ha-token-file`, `--ha-control`, `--ha-sync-interval` | unset, unset, `false`, `5s` | Mirroring Home Assistant devices into the cluster; it runs only when `--ha-url` is set, and on the leader only. |

The password can also come from `$KUBEASSISTANT_BROKER_PASSWORD`, which is how the
shipped Deployment passes the Secret; giving both sources is an error. There is
no flag for the password itself, because a flag's value is visible in the pod
spec and the process list. An environment variable is read at start, so a
rotated Secret needs a restart; mount the Secret as a volume and use
`--broker-password-file` if it should not.

### TLS

A `mqtts://` broker with a publicly trusted certificate needs nothing more. For a
private CA, mount the CA bundle and pass `--broker-ca-file`. homeassistant-go
v1.0.0 takes no TLS configuration, so the operator adds the file to the
process's system trust store (`SSL_CERT_FILE`) before connecting, and both
connections trust exactly the same authorities. **Client certificates (mutual
TLS) are not supported yet** (see [ROADMAP.md](ROADMAP.md)).

### Leader election

With `--leader-elect`, replicas compete for the Lease `kubeassistant.taumatix.dev`
in the operator's namespace. Only the leader connects to the broker, publishes,
takes commands and sweeps. A standby holds no connection, so it cannot publish
`online` or `offline` over the leader, and has no Last Will to fire if it dies.
On a clean stop the leader reports `offline`, disconnects, then releases the
Lease, and a standby takes over at once and reports `online`. If the leader is
killed, the broker publishes its Last Will (`offline`) and a standby takes over
once the Lease expires (15 seconds by default).

### Running from a checkout

```console
$ kubectl apply --server-side -k config/crd
$ go run ./cmd/kubeassistant --broker tcp://mosquitto:1883
```

### The orphan sweep

At startup the orphan sweep clears retained discovery configs that
kubeassistant published and that no binding's `status.devices` accounts for. It
refuses to run when no bindings exist at all, which usually means an unsynced
cache; `--sweep-allow-empty` says the cluster really is empty.

### Broker access

The operator holds two broker connections: it publishes as `<client-id>` and
subscribes as `<client-id>-reader`, both with the same credentials, so a broker
access list has to admit both.
homeassistant-go drops the oldest message when a subscription's queue of 256 is
full, which a burst of retained configs fills on a small CPU limit; the
subscribing connection holds messages back instead. Commands arrive on
`kubeassistant/+/+/set` and `kubeassistant/+/+/+/set`.

Everything published is retained on the broker. When the publishing connection
drops without a clean disconnect, the broker publishes the operator's Last Will
and Home Assistant shows every entity unavailable; when it comes back, the
operator reports itself online and republishes every binding's configs, states
and availability, so a broker restarted without persistence is repopulated.

## Development

```console
$ make generate     # deepcopy, CRDs, RBAC
$ make test         # unit + envtest; needs setup-envtest binaries
$ make test-unit    # no API server required
$ make verify       # generated files current, no schema escape hatches
$ make docs         # rewrite docs/, the site at kubeassistant.taumatix.dev
$ make deploy-check # kustomize build, then apply the result to envtest
$ eval "$(test/mirror/ha.sh up)" && make test-mirror   # mirroring against a real Home Assistant
```

`make deploy-check` builds `config/default` and `config/samples` and applies them
to a real API server, then asks its RBAC authorizer what the operator's
ServiceAccount may do. It uses an installed `kustomize`, or `go run`s the pinned
one.

`make test-mirror` starts nothing itself: `test/mirror/ha.sh` runs Home
Assistant with the `demo` integration under Apple `container` or Docker, and
the suite onboards it, mirrors its devices into envtest, turns a light on and
off from Kubernetes and from Home Assistant, and binds a sensor into a
ConfigMap. CI runs it on every pull request.

`make test` runs the controller suite against a real API server via `envtest`
and a real in-process MQTT broker: it binds a Deployment, reads the retained
discovery config and state, sends a command and checks the Deployment and its
managed fields. Server-Side Apply ownership, CEL validation and RBAC are API
server behaviour and cannot be faked meaningfully.

### Against a real Home Assistant

```console
$ make test-integration
```

This starts Home Assistant 2026.11.3 and Mosquitto in containers, runs
`test/integration` against them with envtest as the Kubernetes side, and
removes them; it takes about three minutes. It needs a Docker daemon or, on a Mac
without one, Apple's [`container`](https://github.com/apple/container) with
`jq`; `KUBEASSISTANT_TEST_RUNTIME=docker` or `container` picks one, otherwise
the first that answers is used. Ports 18123 and 11883 on the host must be free.
Nothing is set up by hand: the suite creates Home Assistant's owner, a
token for the run (kept in memory, never written) and the MQTT config entry
through Home Assistant's HTTP API. CI runs it on every pull request.

The suite checks, in Home Assistant:

- an entity appearing under its `defaultEntityId` with the field's state: a
  number holding `1` shows `1`, a sensor on a label shows its string;
- commands landing in the object under the `home-assistant` field manager:
  `number.set_value` in a Deployment's `spec.replicas`, `switch.turn_on` in a
  CronJob's `spec.suspend`, and `climate.set_hvac_mode` and
  `climate.set_temperature` in two fields of a custom resource, the second
  without undoing the first;
- a `readOnly` number appearing, and a value set on it never written;
- a `ClusterDeviceBinding`'s device appearing;
- removal: one entity removed with its sibling kept, an only entity replaced,
  a deleted binding and a target leaving the selector removing the device, and
  the startup sweep removing an orphaned config that carries kubeassistant's
  origin;
- restarts: entities back after Home Assistant restarts; configs, states and
  availability republished after the broker restarts without persistence;
  entities unavailable when the operator binary is killed or loses its
  connection, and available again when it reconnects.

To iterate, `make integration-up`, then run `go test -tags integration
./test/integration/...` with `KUBEBUILDER_ASSETS` and the variables in the
`env` file it prints, and `make integration-down`. A Home Assistant can be
onboarded only once, so bring it down and up again between runs.

## Known limitations

**List elements cannot be addressed.** `.spec.template.spec.containers[0].image`
is rejected by the API server.

**Every target event reconciles every binding of its kind**, and each reconcile
lists all of a binding's targets and republishes all of them. That is fine at
home-lab scale and wasteful on a large cluster.

**A domain with both a plain and named controls** (`cover`, `vacuum`) can map its
plain control with `path` or named ones with `channels`, not both. State-only
topics such as climate's `current_temperature` cannot be mapped.

**A switch's state is published as `payloadOn`/`payloadOff`**, even where
`stateOn`/`stateOff` are set to something else.

**Mirroring holds every entity's state in memory** and receives every
`state_changed` event, selected or not. A Home Assistant with thousands of
chatty sensors costs the operator that traffic.

**Commands go to devices of `HomeAssistantDevice` objects only.** An entity
binding writes into Kubernetes and never back.

**92 of homeassistant-go's 1133 configuration fields are left out.** They are
the device registry block, which belongs to the device rather than an entity;
`origin`, which the orphan sweep uses to recognise what kubeassistant published;
and `message_expiry_interval`, which homeassistant-go types as an untyped map
that no structural schema can carry without the escape hatch this project does
not use. `make generate` reports them, and fails on a field type it does not
recognise.

**Field descriptions are brief.** They carry what homeassistant-go knows from
Home Assistant's code, cut to the first sentence and 200 characters so the CRDs
stay well inside the API server's 1MB object limit. Each binding CRD sits at
about 260KB.

## Documents

- [kubeassistant.taumatix.dev](https://kubeassistant.taumatix.dev) — the documentation site.
- [UPSTREAM.md](UPSTREAM.md) — the versions this was built and checked against.
- [ROADMAP.md](ROADMAP.md) — what is next, in priority order.
- [CHANGELOG.md](CHANGELOG.md) — what each release shipped.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
