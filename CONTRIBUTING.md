# Contributing to kube-cmd

Thanks for considering a contribution! kube-cmd is a small, focused project: a beautiful
Kubernetes TUI in Go. This guide gets you from clone to merged PR.

## Getting set up

You need **Go 1.27+** (see `go.mod`). A cluster is optional — demo mode exercises the whole
UI without one.

```bash
git clone https://github.com/eddyv73/kube-cmd-v3.git
cd kube-cmd-v3
make build          # produces ./kube-cmd-v3
./kube-cmd-v3 --demo
```

With a lab cluster (minikube, kind, k3d, Docker Desktop…), kube-cmd uses the current
kubeconfig context, exactly like `kubectl`.

## How the code is organized

Two layers, one direction of dependency:

- `internal/k8s` — talks to the cluster (client-go, metrics API, Prometheus) and returns
  plain rows and structs. It knows nothing about the UI. `demo.go` provides the same shapes
  from sample data.
- `internal/ui` — a single Bubble Tea `Model`: `Update` handles keys, mouse and async
  messages; `View` renders the current blade. Fetches run as `tea.Cmd`s so the UI never
  blocks on the API server.

Conventions to follow:

- Keep the layer boundary: no UI imports in `internal/k8s`, no cluster calls in `internal/ui`.
- Code comments are written in **Spanish** — match the existing style.
- Destructive actions (restart, rollout, scale, image change) must keep their `y`/`n`
  confirmation. kube-cmd is meant for lab and dev clusters; guardrails are not optional.
- New behavior gets a test. The UI test helpers in `internal/ui/model_test.go`
  (`sizedModel`, `update`, `keyMsg`, `panelDemoModel`) make it easy to drive the model
  without a terminal or a cluster.

## Checks a PR must pass

CI runs exactly these gates (`.github/workflows/ci.yml`):

```bash
make fmt    # fails if gofmt -l is non-empty
make vet    # go vet ./...
make test   # go test -count=1 ./...
```

`make cover` adds a per-function coverage report if you want to see what your change
exercises.

## Pull requests

- Keep PRs small and focused; one user-visible change per PR is ideal.
- Describe what changes for the user, not just the code.
- UI changes: screenshots are welcome (the README tour uses `docs/screenshots/*.png`),
  and `--demo` is the easiest way to produce them.
- Add a bullet to the `[Unreleased]` section of `CHANGELOG.md`.
- Be kind in review discussions; we are all here to make a nice terminal tool.

## Reporting bugs

Open an issue with: what you did (keys/clicks), what you expected, what happened, and your
terminal + OS. If it is a rendering issue, a screenshot helps a lot.