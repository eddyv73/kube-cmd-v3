<div align="center">

# ☸ kube-cmd

**A beautiful terminal interface for Kubernetes — live dashboards, logs and actions, without leaving your terminal.**

[![CI](https://github.com/eddyv73/kube-cmd-v3/actions/workflows/ci.yml/badge.svg)](https://github.com/eddyv73/kube-cmd-v3/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/eddyv73/kube-cmd-v3?style=flat-square&color=F5A524)](https://github.com/eddyv73/kube-cmd-v3/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/eddyv73/kube-cmd-v3?style=flat-square&color=326CE5)](go.mod)
[![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux-7DA6FF?style=flat-square)](#install)
[![License: MIT](https://img.shields.io/badge/license-MIT-17C964?style=flat-square)](LICENSE)

[Install](#install) · [Features](#features) · [Tour](#tour) · [Keys](#keys) · [Guide](docs/guide.md) · [Español](README.es.md)

</div>

![kube-cmd live dash](docs/screenshots/dash.png)

**kube-cmd** is a TUI for Kubernetes written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea).
It feels like a desktop app: click to select and act, right-click for menus, and watch your
cluster breathe — pulsing live dots, sparklines, animated traffic and `◷ Xs ago` counters.
Namespaces, pods, containers, logs, describes, network maps and deployment actions, all in
one keyboard-and-mouse driven screen. No cluster? Demo mode ships a full sample workload.

## Install

macOS and Linux, amd64 and arm64. The installer verifies the binary against the release's
SHA256SUMS and puts it in `~/.local/bin` — no Go needed. Run it again to upgrade.

```bash
curl -fsSL https://raw.githubusercontent.com/eddyv73/kube-cmd-v3/main/install.sh | sh
```

| Option / variable | What it does |
|-------------------|--------------|
| `--version vX.Y.Z` | install that release instead of the latest |
| `--source` | build from source (this checkout or a fresh clone); needs git and Go 1.27+ |
| `--add-to-path` | add the install folder to your shell profile if it is missing |
| `--uninstall` | remove kube-cmd (your kubeconfig is kept) |
| `KUBECMD_PREFIX` | install into `$KUBECMD_PREFIX/bin` (default: `~/.local`) |
| `KUBECMD_REPO` | install from another GitHub repository |
| `GITHUB_TOKEN` | token for a private repository (or log in with `gh auth login`) |

### Other ways

| How | Command |
|-----|---------|
| Go | `go install github.com/eddyv73/kube-cmd-v3@latest` |
| From source | `git clone https://github.com/eddyv73/kube-cmd-v3.git && cd kube-cmd-v3 && make build` |
| Binaries | [releases](https://github.com/eddyv73/kube-cmd-v3/releases/latest): `kube-cmd-v3-darwin-arm64`, `kube-cmd-v3-darwin-amd64`, `kube-cmd-v3-linux-amd64`, `kube-cmd-v3-linux-arm64` |
| With pod network rates | `kube-cmd-v3 --prom http://prometheus:9090` |

Building from source requires **Go 1.27+**. To run, you need a cluster reachable through
`~/.kube/config` (minikube, kind, k3d, Docker Desktop…) — or no cluster at all, thanks to
[demo mode](docs/guide.md#demo-mode). `make test`, `make cover` and `make vet` run the same
gates as CI; `make release VERSION=vX.Y.Z` cross-compiles the four binaries into `dist/`.

## Quick start

1. Install or build kube-cmd (above).
2. Point your kubeconfig at a lab cluster — kube-cmd uses the current context, like `kubectl`.
3. Run `kube-cmd-v3` (or `./kube-cmd-v3` from source). The live DASH loads immediately.
4. No cluster handy? Run `kube-cmd-v3 --demo` and explore the whole UI with sample data.

> kube-cmd is built for lab and dev clusters. Destructive actions (restart, rollout, scale,
> image change) always ask for confirmation before touching anything.

## Features

- 📊 **Live DASH** — sidebar tree of namespaces → pods, an aggregate `● LIVE` line, nodes
  with CPU/MEM sparklines on the right and namespace cards below. Dead pods are shaded red
  so failures jump out.
- 🖱 **Mouse-first** — click to select and act, wheel to scroll, right-click (or ctrl+click)
  for the pod menu, shift+click to go back. Everything also works from the keyboard.
- 🔥 **TOP blade** — every pod ranked by CPU (or MEM with `s`), with usage bars, requests
  and limits visible (`CPU 110m/1 11% (req 100m)`), and explorer/logs/menu one key away.
- 📜 **Live logs** — follow/pause, scroll, switch containers, and cycle through the pods of
  a deployment without leaving the viewer.
- 🕸 **Network map & animated flow** — deploy → LB → service → pods with IPs, walking
  packets and alerts for services without endpoints; plus a service → deploy → pods flow
  view with replica bars.
- 🔍 **Deep drill-down** — namespace cards → deployment pods → pod explorer → configmaps
  and secrets with their values. Fancy describe (`D`) with a status hero, containers,
  environment, volumes and events; sectioned describes (`↵`) for every resource kind.
- ⚡ **Actions with guardrails** — scale replicas `+`/`-`, rollout restart `R`, change image
  `i` (`container=image`), restart pods from the context menu. Destructive ones ask `y`/`n`.
- 🎭 **Demo mode** — the entire UI with a realistic sample workload (including a
  CrashLoopBackOff pod and a service with no endpoints), no cluster required. Without a
  connection you get a friendly screen with a retry option.

Extras: single-line pods with animated sparklines, classic tables with filter (`t`), a
cluster tab with capacity and live usage bars (`6`, needs metrics-server), and a NET column
with per-pod ↓/↑ bytes/s when Prometheus is configured (`--prom` or `PROMETHEUS_URL`).

## Tour

**TOP — every pod ranked by usage.** Bars, percentages, requests/limits; `s` flips CPU ↔ MEM.

![TOP blade](docs/screenshots/top.png)

**Network map — deploy → LB → service → pods.** Animated packets, IPs, and a warning when a
service has no endpoints.

![Network map](docs/screenshots/netmap.png)

**Pod explorer — containers, environment, volumes, events.** `↵` on a reference opens the
configmap or secret with its values.

![Pod explorer](docs/screenshots/explorer.png)

**Live logs — follow, pause, scroll, switch containers.** Deployments cycle pods with `n`/`N`.

![Live logs](docs/screenshots/logs.png)

**Cluster tab — version, nodes, capacity and live usage.** CPU, memory, disk and pods per
node (needs metrics-server).

![Cluster tab](docs/screenshots/cluster.png)

**Classic tables — Pods, Deployments, Services, Namespaces, Nodes.** Filter with `/`, act
with the same keys as the DASH.

![Classic tables](docs/screenshots/tables.png)

The full walkthrough — containers blade, namespace cards, animated flow, fancy describe,
context menus and deployment actions — lives in the [guide](docs/guide.md).

## Keys

The essentials on the DASH (full reference in the [guide](docs/guide.md#key-reference)):

| Key | Action |
|-----|--------|
| `↑↓` / `jk` | Move in the sidebar tree |
| `←→` / `hl` | Collapse/expand namespace · move between cards |
| `↵` / space | Load namespace pods on the right · open pod |
| `tab` | Focus sidebar → nodes → cards |
| `T` | TOP pods by usage (`s` sorts CPU ↔ MEM) |
| `l` / `D` | Pod logs / fancy describe |
| `x` / right-click | Pod context menu |
| `o` | Namespace deployments · `+`/`-` scale · `R` rollout · `i` image |
| `N` / `f` | Network map / animated flow |
| `/` | Filter pods |
| `t` | Toggle dash ↔ tables |
| `esc` | Back one level |
| `q` | Quit |

## Documentation

The [guide](docs/guide.md) is a complete tutorial with screenshots:

- 🚀 [Install & requirements](docs/guide.md#install--requirements)
- 🧭 [First run](docs/guide.md#first-run)
- 🗺 [Views tour](docs/guide.md#views-tour)
- ⌨️ [Full key reference](docs/guide.md#key-reference)
- 📡 [Prometheus NET column](docs/guide.md#prometheus-net-column)
- 🎭 [Demo mode](docs/guide.md#demo-mode)
- 🏗 [Architecture](docs/guide.md#architecture)
- 🛠 [Troubleshooting](docs/guide.md#troubleshooting)

## Project layout

```
.
├── main.go                  # entry point (--demo, --prom)
├── internal/
│   ├── k8s/                 # data layer: client, listings, actions, logs,
│   │                        # describe, metrics, Prometheus, demo data
│   └── ui/                  # Bubble Tea: model, view, mouse, panels, blades
├── docs/
│   ├── guide.md             # full tutorial
│   └── screenshots/         # README & guide images
├── Makefile                 # build / test / cover / vet / fmt
└── .github/workflows/ci.yml # gofmt + vet + tests with coverage
```

## Roadmap

Ideas to continue (contributions welcome):

- Delete stray resources with confirmation.
- Interactive exec inside pods.
- Events/alerts blade and compare-pods view.
- Per-pod disk usage (via Prometheus).

## Contributing

Contributions are welcome — see [CONTRIBUTING.md](CONTRIBUTING.md). In short: `make fmt`,
`make vet` and `make test` must pass (CI runs them), and UI changes are easiest to develop
with `go run . --demo`. Changes are tracked in [CHANGELOG.md](CHANGELOG.md).

## License

[MIT](LICENSE) © 2026 eddyv73