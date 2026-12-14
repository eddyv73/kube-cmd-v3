# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.1.0] - 2026-12-14

### Added

- Live DASH: sidebar tree of namespaces → pods, aggregate `● LIVE` line, nodes with
  CPU/MEM sparklines and namespace cards with freshness counters.
- Full mouse support: click to select and act, wheel to scroll, right-click / ctrl+click
  for the pod menu, shift+click to go back.
- TOP blade (`T`): all pods ranked by CPU or MEM (`s`), with usage bars and per-row
  explorer, logs and menu.
- Single-line pods with CPU/MEM usage, percentages, visible requests/limits and animated
  sparklines; dead pods shaded red.
- Containers blade: per-container usage with bars, sparklines and direct logs.
- Pod explorer with containers, environment, volumes and events; `↵` opens configmaps and
  secrets with their (decoded) values.
- Live log viewer: follow/pause, scroll, container switch and pod cycling for deployments.
- Fancy pod describe (`D`) with status hero, containers, environment, volumes and events;
  sectioned describes for every resource kind.
- Animated flow (`f`) and network map (`N`): service/deploy/LB/pod topology with walking
  packets and alerts for services without endpoints.
- Deployment actions with confirmations: scale `+`/`-`, rollout restart `R`, image change
  `i`, pod restart from the context menu.
- Classic tables (`t`) for Pods, Deployments, Services, Namespaces, Nodes and Cluster,
  with row filter (`/`) and namespace cycling.
- Cluster tab with version, node capacity and live usage bars (needs metrics-server).
- Prometheus NET column (`--prom` / `PROMETHEUS_URL`): per-pod ↓/↑ bytes/s.
- Demo mode (`--demo`, `d`): full sample workload, no cluster required; friendly
  no-connection screen with retry.
- CI with gofmt, vet and tests with coverage; Makefile targets for build/test/cover/vet/fmt.
- Open-source docs: bilingual README (English/Spanish), illustrated guide, banner and
  screenshots, MIT license.
- Release pipeline: pushing a `vX.Y.Z` tag tests, cross-compiles darwin/linux ×
  amd64/arm64 binaries with SHA256SUMS and publishes the GitHub release with the
  CHANGELOG section as notes; release candidates publish as prerelease.
- `install.sh`: `curl | sh` installer with checksum verification and `--version`,
  `--source`, `--add-to-path`, `--uninstall` (`KUBECMD_PREFIX`, `KUBECMD_REPO`,
  `GITHUB_TOKEN`).
- Install-check workflow: installs the latest release on Linux/macOS (amd64 + arm64) on
  every release and weekly, exercising upgrade, version pinning, PATH and uninstall.
- `--version` flag; Makefile `release` and `install` targets; the Makefile forces
  `GO111MODULE=on` and `CGO_ENABLED=0` so builds work in any environment.

### Fixed

- Detail and fancy-describe views no longer overflow the terminal height: the hero and
  header were scrolled off-screen on terminals taller than ~28 rows.