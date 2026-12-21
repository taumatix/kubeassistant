# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/). kubeassistant is in
beta: until 1.0 a change that cannot be additive is listed under "Changed"
(README, Stability).

## [Unreleased]

### Changed

- Built with homeassistant-go v1.4.0, up from v1.3.0, and `xdg-go/scram` v1.4.1. `make generate` produces no change.

## [0.2.0] - 2026-12-21

### Changed

- **A change to a target wakes only the bindings that select it.** Any change to a Deployment, say, reconciled every binding of that kind in its namespace, and each listed its targets and published every device again. A binding is now reconciled only when its label selector matches the object, whatever the object's labels were before the change. A binding with a selector that does not parse is still reconciled, so its status says so.
- **A binding that turns invalid stops taking commands.** One edited into `InvalidPath`,
  `InvalidEntities`, `InvalidSelector` or any other not-ready configuration state (a kind that does not
  exist, a Secret target, no access) kept publishing its devices, which stays, and also kept writing
  Home Assistant's commands through the paths it had before the edit, so a misspelt path was refused in
  status while commands still landed on the old field. Its commands are now dropped until the binding
  is valid again.

### Added

- `DeviceBinding` and `ClusterDeviceBinding` have `status.commands`: the last command Home Assistant
  sent to each control, with the object it was for, the payload, the time, and `Written`,
  `CommandRefused` or `CommandFailed` with the reason. A later command for the same control
  replaces its entry, and the 16 newest are kept. Until now a refused or failed command was an
  Event and nothing else. Apply the new CRDs when upgrading.
- `HomeAssistantEntityBinding` has `status.fields`: for each field, its type, the value last
  written and when, and a `reason` and `message` when it is not following Home Assistant
  (`EntityNotFound`, `AttributeRedacted`, `InvalidPath`, `NotConvertible`). Until now one joined
  message in `Ready` was all there was. The `Ready` reasons (`Disconnected`, `TargetNotFound`,
  `WriteFailed`, `FieldsNotWritten`, `Written`) are now constants in `api/v1`. Apply the new CRD
  when upgrading.
- Cover entities accept `closedTiltPositions`, `openTiltPosition`, `tiltStartAngle` and
  `tiltEndAngle`. Apply the new CRDs when upgrading.

### Changed

- Built with homeassistant-go v1.3.0, from Home Assistant 2026.12.2 (the integration tests still run
  2026.11.3), and controller-runtime v0.25.3.

## [0.1.0] - 2026-12-06

The first beta release.

### Added

- **Device bindings.** `DeviceBinding` (namespaced) and `ClusterDeviceBinding`
  publish the Kubernetes objects they select to Home Assistant as devices over
  MQTT discovery. Each entity maps to a field of the object; commands from Home
  Assistant are written back as a JSON merge patch typed from the target kind's
  OpenAPI schema. Nothing is added to the target object. Entity options are
  generated from homeassistant-go for all 32 Home Assistant domains.
- **Status you can troubleshoot from.** `status.devices`, `status.entities`
  with the type each path resolves to and a reason when it is wrong, `Ready`
  and `TargetWatched` conditions with typed reasons exported from `api/v1`, and
  an Event on each `Ready` transition.
- **Mirroring**, off unless `--ha-url` is set. `HomeAssistantMirror` reads
  Home Assistant's devices over its WebSocket API into `HomeAssistantDevice`
  objects that can be operated from Kubernetes; `HomeAssistantEntityBinding`
  writes an entity's state into a field of another object.
- **Install.** `config/default` and `config/mirror` install the operator
  non-root under the `restricted` Pod Security profile, with leader election and
  a PodDisruptionBudget. The image is `ghcr.io/taumatix/kubeassistant:v0.1.0`
  for `linux/amd64` and `linux/arm64`.
- Tests that run the operator against a real Home Assistant, a real broker and
  a real API server.
