# ☸ kube-cmd

A beautiful terminal interface for working with Kubernetes, written in Go with
[Bubble Tea](https://github.com/charmbracelet/bubbletea).

## Features

- **Live DASH** (main view): sidebar tree of namespaces → pods, a `● LIVE`
  aggregate line, nodes with sparklines on the right and namespace cards below.
- **Mouse**: click to select and act, wheel to scroll, right-click for the
  pod menu (or go back).
- **Context menu** with `x` or right-click: explorer, logs, describe,
  restart pod or rollout (destructive ones ask `y`/`n`).
- **Deployment actions**: `+`/`-` scales replicas, `R` rollout restart and
  `i` changes the image (`container=image`) from cards or table.
- **Drill-down**: click a namespace → deployments as cards →
  deployment pod list → explorer, logs or describe.
- **Single-line pods**: identity + CPU/MEM usage and % in one row, with an
  animated sparkline when it fits, plus a NET column (↓/↑ bytes/s) when
  Prometheus is configured.
- **Dead pods in red**: failed rows are shaded to spot them instantly.
- **Containers blade**: inside the pod, % per container with
  bars, animated sparkline and direct logs for each one.
- **TOP blade** with `T`: all pods ranked by CPU (or MEM with `s`),
  with bars, explorer, logs and menu per row.
- **Visible requests/limits**: usage/cap/request in pods and containers
  (`CPU 110m/1 11% (req 100m)`).
- **Fancy describe** with `D`: hero with status, containers,
  variables, volumes and events.
- **Animated flow** with `f`: service → deploy → pods with walking arrows
  and replica bars.
- **Network map** with `N`: deploy → LB → service → pods with IPs,
  animated packets and alerts for services without endpoints.
- **Animations**: pulsing LIVE dot, glow on the selected card,
  `◷ Xs ago` counters and a live clock.
- **Pod explorer** with `↵`: containers, variables, volumes and events;
  from there `↵` opens configmaps and secrets with their values.
- **Live logs** with `l`: pods and deployments (with follow, container
  switch and pod cycling).
- **Cluster tab** with `6`: version, nodes, CPU/mem/disk/pods capacity
  and live usage bars (needs metrics-server).
- **Classic tables** with `t`: Pods, Deployments, Services, Namespaces, Nodes and Cluster.
- **Sectioned describes** with `↵`: summary, template, conditions,
  endpoints, quotas, events, …
- **Demo mode** with sample data to explore without a cluster.
- Friendly screen when there is no connection, with a retry option.

## Requirements

- Go 1.24 or newer.
- A cluster reachable via `~/.kube/config` (minikube, kind, k3d, Docker Desktop…).
  Without a cluster you can use demo mode.

> Project rule: only the local lab cluster is operated against.

## Usage

```bash
go run .            # connect to your cluster
go run . --demo     # explore the UI with sample data
go run . --prom http://prometheus:9090   # + pod network rates

go build -o kube-cmd-v3 .   # build the binary
./kube-cmd-v3
```

`--prom` (or `PROMETHEUS_URL` env) points at Prometheus for the NET column
(`rate(container_network_*_bytes_total[2m])`, summed per pod).

## Keys

DASH:

| Key         | Action                              |
|-------------|-------------------------------------|
| `↑↓`/`jk`   | Move in the sidebar tree            |
| `←→`/`hl`   | Collapse/expand (list) or card      |
| `tab`       | Focus list → nodes → cards          |
| `↵`/space   | Load NS pods on the right           |
| `o`         | Open namespace deployments          |
| 2nd click   | Pods blade → containers             |
| `↵` on pod  | View containers with %              |
| `T`         | TOP pods by usage (`s` sorts)       |
| `esc`       | Blade back (pods → NODES)           |
| `l` / `D`   | Pod logs / fancy describe           |
| `x`         | Pod context menu                    |
| `n` / `P`   | Next/previous namespace             |
| `N`         | Namespace network map               |
| `/`         | Filter pods (tree and blade)        |
| `t`         | Toggle dash ↔ tables                |
| `r`         | Refresh                             |
| `d`         | Toggle demo mode                    |
| click/wheel | Select, act, scroll                 |
| right-click | Pod menu (or back)                  |
| ctrl+click  | Same as right-click                 |
| shift+click | Go back                             |
| `q`         | Quit                                |

Pod explorer:

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Move through sections               |
| `↵`       | Open configmap/secret               |
| `l`       | Pod logs                            |
| `r`       | Reload                              |
| `esc`     | Back                                |

Namespace:

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓←→`    | Move through cards                  |
| `↵`/click | Open deployment                     |
| `+`/`-`   | Scale replicas ±1                   |
| `R`       | Rollout restart (asks first)        |
| `i`       | Change image (asks first)           |
| `x`       | Deployment menu                     |
| `f`       | View animated flow                  |
| `N`       | View network map                    |
| `t`       | View pods in table                  |
| `esc`     | Back to DASH                        |

Network:

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Pick service                        |
| `↵`/click | Service describe                    |
| `t`       | View pods in table                  |
| `esc`     | Back to namespace                   |

Flow:

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Pick service                        |
| `↵`/click | Open deployment                     |
| `t`       | View pods in table                  |
| `esc`     | Back to namespace                   |

Deploy:

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Move through pods                   |
| `↵`/click | Pod explorer                        |
| `D`       | Fancy describe                      |
| `l`       | Logs (cycle pods with `n`)          |
| `x`       | Pod context menu                    |
| `esc`     | Back                                |

Logs:

| Key       | Action                              |
|-----------|-------------------------------------|
| `f`/space | Follow/pause                        |
| `↑↓`      | Scroll (pauses follow)              |
| `c`       | Switch container                    |
| `n`/`N`   | Next/previous pod (deploys)         |
| `esc`     | Back                                |

Tables:

| Key       | Action                    |
|-----------|---------------------------|
| `1`–`6`   | Switch tab                |
| `↑↓/jk`   | Move through the list     |
| `↵`       | View resource detail      |
| `l`       | Logs (pods and deploys)   |
| `D`       | Fancy describe (pods)     |
| `x`       | Context menu              |
| `/`       | Filter rows               |
| `+`/`-`   | Scale deploy (tab 2)      |
| `R`       | Rollout deploy (tab 2)    |
| `i`       | Image deploy (tab 2)      |
| `n` / `N` | Next namespace / all      |
| `t`       | Back to dash              |
| `r`       | Refresh                   |
| `d`       | Toggle demo mode          |
| `q`       | Quit                      |

## Layout

```
.
├── main.go                  # entry point
├── internal/
│   ├── k8s/
│   │   ├── client.go        # Kubernetes client (listings)
│   │   ├── actions.go       # restart, rollout, scale, image
│   │   ├── resources.go     # pod, configmaps and secrets
│   │   ├── cluster.go       # cluster summary and metrics
│   │   ├── logs.go          # log stream, pods per deployment
│   │   ├── describe.go      # sectioned describes and events
│   │   ├── nsview.go        # deployments + pods per namespace
│   │   ├── podusage.go      # per-pod usage and history
│   │   ├── flow.go          # service → pods topology
│   │   ├── netmap.go        # deploy → service → pods topology
│   │   └── demo.go          # demo mode sample data
│   └── ui/
│       ├── model.go         # Bubble Tea state and logic
│       ├── view.go          # view rendering
│       ├── mouse.go         # clicks, wheel and right button
│       ├── panel.go         # live dash (sidebar, cards, sparklines)
│       ├── nsdash.go        # namespace and deploy dashboard
│       ├── ctxmenu.go       # context menu and confirmations
│       ├── deployact.go     # scale, rollout and image dialogs
│       ├── flow.go          # animated flow view
│       ├── netmap.go        # animated network view
│       ├── beauty.go        # fancy pod describe
│       ├── explorer.go      # explorer inside the pod
│       ├── logs.go          # live log viewer
│       ├── cluster.go       # CLUSTER view with bars
│       └── styles.go        # theme and color palette
└── README.md
```

## Ideas to continue

- Delete stray resources with confirmation.
- Interactive exec inside pods.
- Events/alerts blade and compare-pods view.
- Per-pod disk usage (via Prometheus).

## License

[MIT](LICENSE)
