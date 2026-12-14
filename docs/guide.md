# 📖 kube-cmd guide

A complete walkthrough of kube-cmd: every view, every key, and how the pieces fit together.
If you just want the overview, start at the [README](../README.md).

**Contents**

- [Install & requirements](#install--requirements)
- [First run](#first-run)
- [Views tour](#views-tour)
- [Prometheus NET column](#prometheus-net-column)
- [Demo mode](#demo-mode)
- [Key reference](#key-reference)
- [Architecture](#architecture)
- [Troubleshooting](#troubleshooting)

## Install & requirements

- **Go 1.27 or newer** (see `go.mod`).
- A cluster reachable via `~/.kube/config` — minikube, kind, k3d, Docker Desktop… kube-cmd
  uses the **current context**, exactly like `kubectl`. Without a cluster, use
  [demo mode](#demo-mode).
- Optional: **metrics-server** for CPU/MEM usage (DASH, TOP, containers, cluster tab) and
  **Prometheus** for the [NET column](#prometheus-net-column).

```bash
# install (macOS/Linux, no Go needed; verifies checksums)
curl -fsSL https://raw.githubusercontent.com/eddyv73/kube-cmd-v3/main/install.sh | sh

# or with Go
go install github.com/eddyv73/kube-cmd-v3@latest

# or from source
git clone https://github.com/eddyv73/kube-cmd-v3.git
cd kube-cmd-v3
make build          # produces ./kube-cmd-v3
```

> kube-cmd is built for lab and dev clusters. Destructive actions always ask for
> confirmation (`y`/`n`) before touching anything.

## First run

```bash
kube-cmd-v3                 # connect to the current kubeconfig context
kube-cmd-v3 --demo          # sample data, no cluster needed
kube-cmd-v3 --prom http://prometheus:9090   # + pod network rates
```

You land on the **live DASH**. Data refreshes automatically; `r` forces a refresh, `d`
toggles demo mode at any time, and `q` quits. If the cluster is unreachable you get a
friendly error screen with `r` to retry and `d` to jump into demo mode.

## Views tour

### Live DASH

![Live DASH](screenshots/dash.png)

The home screen has four zones:

- **Sidebar tree** (left): namespaces → pods. `↑↓`/`jk` moves, `←→`/`hl` collapses/expands,
  `↵` on a namespace loads its pods on the right, `↵` on a pod opens its explorer.
- **Nodes** (right): each node with CPU/MEM bars, pod counts and restarts. With pods loaded,
  this zone becomes the pods blade (below).
- **Namespace cards** (bottom): health at a glance — `4/5 ok`, restarts, the worst pod,
  and a `◷ Xs ago` freshness counter. `tab` cycles focus sidebar → nodes → cards.
- **Status line**: aggregate `● LIVE` counts, last update, and the key hints for the
  current focus.

Dead pods (CrashLoopBackOff, failed, …) are shaded red everywhere, so problems jump out.

### Namespace pods

![Namespace pods](screenshots/pods.png)

Press `↵` on a namespace (or click a card) to load its pods on the right. Each pod is a
single line: identity, status, CPU/MEM usage with percentages and requests/limits, and an
animated sparkline when there is room. `↑↓` moves, `↵` opens the containers blade, `l`
logs, `D` describe, `x` menu. `/` filters the tree and the blade at once.

### Containers blade

![Containers blade](screenshots/containers.png)

`↵` on a pod shows its containers: per-container CPU/MEM with bars, percentages and
sparklines, plus direct logs for each one. `esc` goes back to the pods blade.

### TOP

![TOP blade](screenshots/top.png)

`T` ranks **all** pods by CPU usage (press `s` to sort by MEM instead). Bars, percentages,
requests/limits; `↵` opens the explorer, `l` logs, `x` the menu, `esc` back to nodes.
The failing pod usually sits at the top — that is the point.

### Pod explorer

![Pod explorer](screenshots/explorer.png)

`↵` on a pod opens the explorer: summary (status, node, IP, restarts, created), containers,
environment, volumes and events. References marked with `↵` (configmaps and secrets) open
with their values — secrets are decoded. `l` jumps to logs, `r` reloads, `esc` goes back.

### Live logs

![Live logs](screenshots/logs.png)

`l` on a pod (or a deployment) opens the log viewer: `f`/space toggles follow, `↑↓` scrolls
(and pauses follow), `c` switches container, and for deployments `n`/`N` cycles pods without
leaving the viewer. The header shows the pod, container, follow state and line count.

### Fancy describe

![Fancy describe](screenshots/describe.png)

`D` on a pod renders a full-screen describe: a hero with the pod name and status badge,
then containers, environment (with configmap/secret references), volumes and events.
`↑↓` scrolls, `esc` goes back. Other resources get sectioned describes with `↵` from the
tables: summary, template, conditions, endpoints, quotas, events…

### Context menu & actions

![Context menu](screenshots/ctxmenu.png)

`x` or right-click opens the pod menu: explorer, logs, describe, restart pod, rollout.
Destructive entries are red and ask `y`/`n` before running. On deployments (namespace view
or tables tab 2) the actions are:

- `+`/`-` — scale replicas ±1
- `R` — rollout restart (asks first)
- `i` — change image, typed as `container=image` (asks first)

### Namespace deployments

![Namespace deployments](screenshots/namespace.png)

`o` on a namespace opens its deployments as cards: ready/desired replicas, age, and the
same action keys (`+`/`-`, `R`, `i`, `x`). `↵` or click opens a deployment; `f` and `N`
open the flow and network views below.

### Deployment pods

![Deployment pods](screenshots/deploy.png)

`↵` on a deployment lists its pods: status, ready, restarts, age, IP, node. From here
`↵` opens the explorer, `D` describe, `l` logs (with `n`/`N` pod cycling), `x` menu.

### Animated flow

![Animated flow](screenshots/flow.png)

`f` draws service → deploy → pods with walking arrows and replica bars — a quick way to
see what feeds what. `↑↓` picks a service, `↵` opens its deployment, `t` jumps to the
pods table.

### Network map

![Network map](screenshots/netmap.png)

`N` draws deploy → LB → service → pods with IPs, ports and animated packets. Services
without endpoints get a visible alert — the classic silent outage. `↑↓` picks a service,
`↵` describes it, `t` opens the pods table.

### Classic tables

![Classic tables](screenshots/tables.png)

`t` toggles the DASH ↔ classic tables: Pods, Deployments, Services, Namespaces, Nodes and
Cluster (`1`–`6` switches tabs). `↵` opens the sectioned detail, `/` filters rows, `n`/`N`
cycles namespaces, and the pod/deploy action keys work here too.

### Cluster tab

![Cluster tab](screenshots/cluster.png)

`6` (or the Cluster tab) shows the Kubernetes version, nodes, and CPU/memory/disk/pod
capacity with live usage bars. Needs metrics-server for the usage numbers.

## Prometheus NET column

With `--prom http://prometheus:9090` (or `PROMETHEUS_URL`), pods and containers gain a NET
column with per-pod ↓/↑ bytes/s, computed as
`rate(container_network_receive_bytes_total[2m])` and
`rate(container_network_transmit_bytes_total[2m])`, summed per pod. Without Prometheus the
column simply stays hidden — nothing else changes.

## Demo mode

`--demo` (or `d` at any time) swaps the client for a sample workload: three namespaces,
nine pods, a CrashLoopBackOff pod with 14 restarts, a service with no endpoints, configmaps
and secrets with values, and canned log lines. Every view and action works against it, so
you can learn the whole UI — or develop changes — without a cluster.

## Key reference

### DASH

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

### Pod explorer

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Move through sections               |
| `↵`       | Open configmap/secret               |
| `l`       | Pod logs                            |
| `r`       | Reload                              |
| `esc`     | Back                                |

### Namespace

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

### Network

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Pick service                        |
| `↵`/click | Service describe                    |
| `t`       | View pods in table                  |
| `esc`     | Back to namespace                   |

### Flow

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Pick service                        |
| `↵`/click | Open deployment                     |
| `t`       | View pods in table                  |
| `esc`     | Back to namespace                   |

### Deploy

| Key       | Action                              |
|-----------|-------------------------------------|
| `↑↓`      | Move through pods                   |
| `↵`/click | Pod explorer                        |
| `D`       | Fancy describe                      |
| `l`       | Logs (cycle pods with `n`)          |
| `x`       | Pod context menu                    |
| `esc`     | Back                                |

### Logs

| Key       | Action                              |
|-----------|-------------------------------------|
| `f`/space | Follow/pause                        |
| `↑↓`      | Scroll (pauses follow)              |
| `c`       | Switch container                    |
| `n`/`N`   | Next/previous pod (deploys)         |
| `esc`     | Back                                |

### Tables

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

## Architecture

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
│   │   ├── prom.go          # Prometheus network rates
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
└── docs/                    # this guide + screenshots
```

Two layers, one direction of dependency:

- **`internal/k8s`** talks to the cluster (client-go, metrics API, Prometheus) and returns
  plain rows and structs. It knows nothing about the UI. `demo.go` provides the same shapes
  from sample data, which is why demo mode exercises every view.
- **`internal/ui`** is a single Bubble Tea `Model`: `Update` handles keys, mouse and async
  messages; `View` renders the current blade. Fetches run as `tea.Cmd`s so the UI never
  blocks on the API server.

## Troubleshooting

- **"No connection" screen** — the current kubeconfig context is unreachable. Check
  `kubectl config current-context` and `kubectl get nodes`; `r` retries, `d` enters demo.
- **No CPU/MEM numbers** — usage needs metrics-server. Install it in your lab cluster
  (e.g. `minikube addons enable metrics-server`) and refresh with `r`.
- **No NET column** — it only appears with `--prom`/`PROMETHEUS_URL` pointing at a
  Prometheus that scrapes cAdvisor network metrics.
- **Tiny terminal** — blades need room; enlarge the window if panels look cramped.
- **Build fails with "cannot find package"** — your Go environment has modules disabled
  (`GO111MODULE=off`). Run with `GO111MODULE=on` or enable modules in your environment.