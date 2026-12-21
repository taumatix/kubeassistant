# Roadmap

Ordered by how much each entry limits a real deployment.

kubeassistant is in beta. Every kind is `kubeassistant.taumatix.dev/v1`. An entry that changes one
adds a new optional field or accepts a new value where it can; a break that cannot be avoided is
named in the CHANGELOG, in a minor release, until 1.0.

Entries 2 to 4 come first: paths validated against the target's CRD when a binding is applied,
CEL value expressions, and bindings checked against the Home Assistant they target. Each `DeviceBinding` already reports `status.entities`, typed reasons in
`api/v1` and an Event per `Ready` transition; these are the rest.

## 1. Run the live suite against the new statuses

`status.fields` on `HomeAssistantEntityBinding` and `status.commands` on the device bindings are
tested in envtest, against a broker and a fake Home Assistant. The live suite has not been run
since either arrived, because it needs a real Home Assistant. Run it, and add the assertions that
a command from Home Assistant leaves its entry in `status.commands`. **Blocked by:** a Home
Assistant to run against.

## 2. Reject an invalid path when the binding is applied

Paths are checked against the target kind's `/openapi/v3` schema at reconcile, so `kubectl apply`
accepts `.spec.replicaz` and only status says it is wrong. CRD CEL cannot read another kind's
schema, so this needs a validating admission webhook on `DeviceBinding`, `ClusterDeviceBinding`
and `HomeAssistantEntityBinding` that runs `checkPaths` (and `compileEntities`) and refuses with
every invalid path in the message. Decide first how its serving certificate is provisioned
(cert-manager as a dependency, or the operator managing its own CA and patching the
`caBundle`), and `failurePolicy`: `Fail` blocks every binding while the operator is down,
`Ignore` lets an invalid one through to status, which already reports it. A kind whose schema is
not published yet must be admitted (a CRD and its binding are often applied together). Test it
with envtest's webhook server and through `config/default` in the manifests suite.
**Blocked by:** nothing.

## 3. Check entity bindings and device commands against the Home Assistant they target

An unknown entity id in a `HomeAssistantEntityBinding` shows only as text in `Ready`'s message,
and a `HomeAssistantDevice.spec.entities[].service` that Home Assistant does not offer is found
only when the call fails. The mirror's WebSocket connection can answer both: entity ids from the
state store it holds, services from `get_services` (refetched on `service_registered` /
`service_removed`). Report `EntityNotFound` per field (the entity binding's `status.fields`) and
`ServiceNotFound` in `status.commands[].error` before calling, with the service's accepted
`fields` checked against the command's data. Test against the live Home Assistant in the
integration suite. **Blocked by:** nothing.

## 4. CEL value expressions

A binding moves a value as is, converted only to the target field's type. Let an entity (each
direction: state published, command written) and an entity binding's field carry an optional CEL
expression over the value (`int(value) * 10`, `value == "on"`), compiled with `cel-go` when the
binding is reconciled and type-checked against the field's schema type, so an expression returning
a string for an integer field is `InvalidExpression` in status, not a failed write. Bound the cost
(`cel.CostLimit`) as the API server does. Decide the field names and the variables an expression
sees (the value only, or the target object too) before building: they are v1 API once shipped.
**Blocked by:** nothing.

## 5. Scale the per-event reconcile

A change to any target reconciles every binding of its kind, and each reconcile lists all of a
binding's targets and republishes every device, config included. On a home lab that is nothing; a
cluster with hundreds of Deployments republishes hundreds of retained configs whenever one pod
becomes ready. A target event now enqueues only the bindings whose label selector matches the object (the old
labels too, so a binding hears of an object leaving it). Still to do: publish only the object that changed, and skip a
config whose rendered payload is unchanged, which needs `Resync` to force a republish first. Each reconcile also checks every entity's path against the published schema, and each
check lists `/openapi/v3` once to see whether the kind's document hash moved: check a binding's
paths only when its generation changes or the hash does, and list once per reconcile rather than
once per entity. Measure first: count publishes and API requests per target event in the envtest
suite. Home Assistant's log in the integration suite already shows the cost: one Deployment bound
with one entity is processed as a device discovery payload two or three times within its first
second, each time "sending update" for an unchanged component. **Blocked by:** nothing.

## 6. Address list elements

Paths cannot reach into lists, so a container's image, a port, or an entry of `status.conditions`
cannot be bound. Reading is straightforward (`[0]`, or `[type="Ready"]` for a list keyed by a
field). Writing needs the list's merge semantics: an apply patch setting one element of an atomic
list replaces the whole list and takes ownership of it. Support keyed elements of `listType=map`
lists first, read-only for anything else. **Blocked by:** nothing.

## 7. Mixed-control domains and state-only topics

`cover` and `vacuum` have a plain control and named ones; a binding maps either the plain one with
`path` or named ones with `channels`, never both. Climate's `current_temperature` and similar
state-only topics have no command topic, so they cannot be mapped at all, and a switch's state is
published as `payloadOn`/`payloadOff` even when `stateOn`/`stateOff` differ. Let `channels` name the
plain control, add the domains' state-only topics to what the generator emits, and encode bools
with `stateOn`/`stateOff` where set. **Blocked by:** nothing.

## 8. A read-only control still looks controllable

Home Assistant 2026.11.3 refuses a `number`, `switch` or other read-write MQTT domain without a
`command_topic` ("required key not provided"), so a `readOnly` entity, and any
controllable entity on a `.status` path, announces one, and the operator drops what arrives there.
Home Assistant shows a slider or toggle that does nothing, and its state stays the field's
(checked by `TestAReadOnlyControlAppearsAndIgnoresCommands`). Record a `CommandRefused` event for
such a command, so the binding says why, and say in the binding's status that the entity is
read-only; a binding that wants no control at all should use `sensor` or `binary_sensor`.
**Blocked by:** nothing.

## 9. Entity options from the schema

The schema that now types commands also bounds them: an `enum` is a `select` entity's options, and
`minimum`, `maximum` and `multipleOf` are a `number` entity's `min`, `max` and `step`. Today a
binding repeats them by hand, and a `number` entity with Home Assistant's default range of 1 to 100
offers values the API server will refuse. Default each option from the schema where the binding
leaves it unset, and test it with the envtest suite's Thermostat CRD. **Blocked by:** nothing.

## 10. Commands without `patch` publish read-only

Access is reviewed for `list` and `watch` only. A binding whose namespace grants those but not
`patch` publishes writable entities whose every command fails with a `CommandFailed` event. Review
`patch` in the same scope and, without it, publish the binding as if `readOnly` were set, with a
condition saying why. Now that a namespaced Role is enough to publish, a grant missing `patch` is
the likelier mistake. **Blocked by:** nothing.

## 11. Cluster bindings watch only the namespaces they select

A `ClusterDeviceBinding` with a `namespaceSelector` on a namespaced kind still watches across the
cluster and needs a cluster-wide grant, though it reads only the namespaces it selects. Watch each
selected namespace instead (the per-namespace informers exist) and review access in
each, following namespace label changes. Measure first: every scope is its own cache with its own
watch connection, so a selector matching dozens of namespaces may cost more than one cluster-wide
informer. **Blocked by:** nothing.

## 12. Leave beta

The beta label comes off when entries 2 to 4 have shipped, because they decide what a binding
accepts and reports, and when someone other than the author has run the install on a cluster and
the issues that turned up are closed. Then tag `v1.0.0`, pin it in `config/default`, and drop the
beta wording from the README, the documentation site and `UPSTREAM.md`'s notes. From that tag the
v1 promise in the README's Stability section is the whole promise: additive changes only, a `v2`
and a `MIGRATION.md` for a break. **Blocked by:** entries 2 to 4.

## 13. Mirroring: only the selected entities' traffic

Mirroring (over the WebSocket API) subscribes to every `state_changed` event and holds
every entity's state, selected or not. Home Assistant 2026.11.3 has `subscribe_entities`, which
takes a list of entity ids: subscribe to the entities of selected devices and bound entities only,
and resubscribe when that set changes. Measure first: count events received in the live suite with
and without. **Blocked by:** nothing.

## 14. Mirroring: a status too large for the object

A `HomeAssistantDevice`'s status holds every enabled entity with its attributes, each attribute
capped at 2 KiB. A device with hundreds of entities (a media server, an energy monitor) could
reach the API server's 1.5 MiB object limit, and then every status write fails. Measure the
largest device on a real installation, and decide whether to cap entities per object, drop
attributes first, or report it as a condition. **Blocked by:** nothing.

## 15. Mirroring: write back from entity bindings

A `HomeAssistantEntityBinding` writes Home Assistant into a field and never the other way. Turning
a field change into a service call needs a rule against the loop (our own write must not become a
command) and the same edge-triggered record `HomeAssistantDevice` keeps. Wait for someone to ask:
`HomeAssistantDevice.spec.entities` already operates any entity of a mirrored device.
**Blocked by:** a user asking.

## 16. Give the read connection back to homeassistant-go

`internal/hagobroker/reader.go` exists because homeassistant-go v1.0.0's `Subscribe` drops the
oldest message once 256 are queued, and offers no way to subscribe without that queue. A retained
burst loses messages even with a trivial callback when `GOMAXPROCS` is 2 or less. When the library
offers lossless delivery, move to it and delete the second connection; the tests in
`internal/hagobroker` and `internal/controller/sweep_broker_test.go` say whether it holds. Both
connections already share credentials and trust store (`hagobroker.Dial`); the replacement must
keep that, and the tests in `internal/hagobroker/auth_test.go` and `brokertls` say whether it does.
**Blocked by:** a homeassistant-go release.

## 17. Mutual TLS, and a TLS configuration for homeassistant-go (after 1.0)

The publishing connection's `tls.Config` is built inside homeassistant-go v1.0.0 with nothing but
`MinVersion` (`mqtt/conn_v5.go:140`, and `mqtt/conn_v311.go:83` for 3.1.1), and no `Option` reaches
it. So a private CA gets in only through `SSL_CERT_FILE` (`hagobroker.TrustCAFile`, process-wide),
and a client certificate cannot be presented at all: a broker requiring mutual TLS cannot be used.
Two smaller defects in the same code: `buildPahoConnectPacket` (`mqtt/conn_v5.go:245`) converts
`time.Until(auth.ExpiresAt).Seconds()` to `uint32`, which for a zero `ExpiresAt` is a negative float
whose conversion is implementation-defined, and replaces the CONNECT's properties wholesale
(kubeassistant sets `ExpiresAt` to now+60s to keep the anonymous session expiry); and `Connect`
returns only `context deadline exceeded` when the broker refuses the credentials, without the reason
code. Needs a `WithTLSConfig` option (or `WithRootCAs` and `WithClientCertificate`) and a reported
CONNACK reason upstream; then add `--broker-cert-file`/`--broker-key-file`, pass one `tls.Config` to
both connections and drop `TrustCAFile`. homeassistant-go v1.2.0 added `WithTLSConfig`, and the
version built with here has it, so the line numbers above are from v1.0.0. **Blocked by:** nothing
for the client certificate.

## 18. A deposed leader's Last Will can land after the new leader's online (after 1.0)

A leader that loses its Lease exits without the clean shutdown (controller-runtime skips it), so
the broker publishes its Last Will (`offline`). When the process exits, its socket closes and the
Will fires before a standby can take the Lease. But a leader cut off from both the API server and
the broker is noticed by the broker only after 1.5 keep-alives (30 seconds), possibly after the new
leader has published `online`, and the retained `offline` then marks every device unavailable
until the next leader change. Have the leader subscribe to its own availability topic and
republish `online` when it sees `offline`. **Blocked by:** nothing.

## 19. Authenticated metrics (after 1.0)

The metrics endpoint (`:8080`) serves plain HTTP with no authentication, and nothing scrapes it:
serve it through controller-runtime's secure metrics with authn/authz, and ship a Service and an
optional ServiceMonitor. **Blocked by:** nothing.

## 20. Rotate the broker password without a restart (after 1.0)

The shipped Deployment passes the password as `$KUBEASSISTANT_BROKER_PASSWORD`, which is read at
start, so a rotated Secret takes effect only when the pod restarts. `--broker-password-file` rereads
on every connect, but a Secret mounted as a volume cannot be optional the way an environment
variable is: with no Secret the file is missing and every connect fails, so the same manifest would
no longer serve an anonymous broker. Mount the Secret as an optional volume and teach the operator
that a missing password file means anonymous, or ship an overlay for authenticated brokers, and
test a rotation across a reconnect. **Blocked by:** nothing.

## 7. `TestAResyncRepublishesWhatTheBrokerForgot` fails about one run in three under `make test`

Found on 2026-12-21 while preparing v0.2.0: it failed in a full `make test` and in one of three isolated reruns
(`go test -race -run TestAResyncRepublishesWhatTheBrokerForgot ./internal/controller/` with the envtest binaries),
with `…/replicas/state still retained` from `forget` in `resync_test.go`. `forget` publishes an empty retained
payload for the config, state and availability topics and waits for the broker to hold none of them, but the
operator is running and can publish the state again in between (a Deployment status update is enough), so the wait can
fail through no fault of the resync under test. CI passed on the release PR and on `main`, so the failure is
load-dependent. The leaked-goroutine dump above the assertion in the failing output is the leader-election
renewal still running when the test ends; I have not looked at whether it matters. Quiesce the operator before
`forget` (stop the manager, or wait for the state to stop changing), or have the test assert only what it owns, and run it
with `-count=30` to show the flake is gone. **Blocked by:** nothing.

## 8. Publish the container image

The release workflow's `Build and push` step failed on the v0.2.0 tag with `failed to push ghcr.io/taumatix/kubeassistant:0.2.0:
denied: permission_denied: read_package`, so no image was published (and the README had said the same of v0.1.0 since 2026-12-10). The
workflow's token cannot read the existing package, which happens when the package is not connected to this repository.
In GitHub's package settings give the repository write access under "Manage Actions access", and make the package public
(GitHub offers no API for either). Then re-run the failed `release` workflow for v0.2.0, check an anonymous pull of the tag, and
take the "no image" paragraph out of the README and the install page. The `verify` job that follows the push has never run.
**Blocked by:** a person with admin on the package.
