<div align="center">

# ☸ kube-cmd

**Una interfaz de terminal bella para Kubernetes — dashboards en vivo, logs y acciones, sin salir de tu terminal.**

[![CI](https://github.com/eddyv73/kube-cmd-v3/actions/workflows/ci.yml/badge.svg)](https://github.com/eddyv73/kube-cmd-v3/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/eddyv73/kube-cmd-v3?style=flat-square&color=F5A524)](https://github.com/eddyv73/kube-cmd-v3/releases/latest)
[![Versión de Go](https://img.shields.io/github/go-mod/go-version/eddyv73/kube-cmd-v3?style=flat-square&color=326CE5)](go.mod)
[![Plataforma](https://img.shields.io/badge/platform-macOS%20%7C%20Linux-7DA6FF?style=flat-square)](#instalación)
[![Licencia: MIT](https://img.shields.io/badge/license-MIT-17C964?style=flat-square)](LICENSE)

[Instalar](#instalación) · [Características](#características) · [Recorrido](#recorrido) · [Teclas](#teclas) · [Guía](docs/guide.md) · [English](README.md)

</div>

![DASH en vivo de kube-cmd](docs/screenshots/dash.png)

**kube-cmd** es una TUI para Kubernetes escrita en Go con [Bubble Tea](https://github.com/charmbracelet/bubbletea).
Se siente como una app de escritorio: clic para seleccionar y actuar, clic derecho para
menús, y mira tu cluster respirar — puntos live pulsando, sparklines, tráfico animado y
contadores `◷ Xs ago`. Namespaces, pods, contenedores, logs, describes, mapas de red y
acciones sobre deployments, todo en una pantalla manejada con teclado y mouse. ¿Sin
cluster? El modo demo trae una carga de trabajo de ejemplo completa.

## Instalación

macOS y Linux, amd64 y arm64. El installer verifica el binario contra los SHA256SUMS del
release y lo deja en `~/.local/bin` — no necesita Go. Córrelo de nuevo para actualizar.

```bash
curl -fsSL https://raw.githubusercontent.com/eddyv73/kube-cmd-v3/main/install.sh | sh
```

| Opción / variable | Qué hace |
|-------------------|----------|
| `--version vX.Y.Z` | instala ese release en vez del último |
| `--source` | compila desde el código (este checkout o un clon fresco); necesita git y Go 1.27+ |
| `--add-to-path` | agrega la carpeta de instalación a tu perfil de shell si falta |
| `--uninstall` | quita kube-cmd (tu kubeconfig se conserva) |
| `KUBECMD_PREFIX` | instala en `$KUBECMD_PREFIX/bin` (default: `~/.local`) |
| `KUBECMD_REPO` | instala desde otro repositorio de GitHub |
| `GITHUB_TOKEN` | token para un repo privado (o entra con `gh auth login`) |

### Otras formas

| Cómo | Comando |
|------|---------|
| Go | `go install github.com/eddyv73/kube-cmd-v3@latest` |
| Desde el código | `git clone https://github.com/eddyv73/kube-cmd-v3.git && cd kube-cmd-v3 && make build` |
| Binarios | [releases](https://github.com/eddyv73/kube-cmd-v3/releases/latest): `kube-cmd-v3-darwin-arm64`, `kube-cmd-v3-darwin-amd64`, `kube-cmd-v3-linux-amd64`, `kube-cmd-v3-linux-arm64` |
| Con rates de red por pod | `kube-cmd-v3 --prom http://prometheus:9090` |

Compilar desde el código requiere **Go 1.27+**. Para correr, necesitas un cluster accesible
vía `~/.kube/config` (minikube, kind, k3d, Docker Desktop…) — o ningún cluster, gracias al
[modo demo](docs/guide.md#demo-mode). `make test`, `make cover` y `make vet` corren las
mismas verificaciones que CI; `make release VERSION=vX.Y.Z` cross-compila los cuatro
binarios en `dist/`.

## Inicio rápido

1. Instala o compila kube-cmd (arriba).
2. Apunta tu kubeconfig a un cluster de laboratorio — kube-cmd usa el contexto actual, igual que `kubectl`.
3. Corre `kube-cmd-v3` (o `./kube-cmd-v3` desde el código). El DASH en vivo carga de inmediato.
4. ¿Sin cluster a la mano? Corre `kube-cmd-v3 --demo` y explora toda la UI con datos de ejemplo.

> kube-cmd está pensado para clusters de laboratorio y desarrollo. Las acciones destructivas
> (restart, rollout, scale, cambio de imagen) siempre piden confirmación antes de tocar nada.

## Características

- 📊 **DASH en vivo** — árbol lateral de namespaces → pods, una línea agregada `● LIVE`,
  nodos con sparklines de CPU/MEM a la derecha y cards de namespace abajo. Los pods muertos
  se sombrean en rojo para que las fallas salten a la vista.
- 🖱 **Mouse primero** — clic para seleccionar y actuar, rueda para scroll, clic derecho
  (o ctrl+clic) para el menú del pod, shift+clic para volver. Todo funciona también con teclado.
- 🔥 **Blade TOP** — todos los pods rankeados por CPU (o MEM con `s`), con barras de uso,
  requests y limits visibles (`CPU 110m/1 11% (req 100m)`), y explorer/logs/menú a una tecla.
- 📜 **Logs en vivo** — follow/pausa, scroll, cambio de contenedor, y cicla entre los pods
  de un deployment sin salir del visor.
- 🕸 **Mapa de red y flujo animado** — deploy → LB → service → pods con IPs, paquetes
  caminando y alertas para services sin endpoints; además una vista de flujo
  service → deploy → pods con barras de réplicas.
- 🔍 **Drill-down profundo** — cards de namespace → pods del deployment → explorer del pod →
  configmaps y secrets con sus valores. Describe elegante (`D`) con héroe de estado,
  contenedores, environment, volúmenes y eventos; describes por secciones (`↵`) para cada
  tipo de recurso.
- ⚡ **Acciones con barandales** — escala réplicas `+`/`-`, rollout restart `R`, cambio de
  imagen `i` (`container=image`), restart de pods desde el menú contextual. Las destructivas
  preguntan `y`/`n`.
- 🎭 **Modo demo** — toda la UI con una carga de ejemplo realista (incluyendo un pod en
  CrashLoopBackOff y un service sin endpoints), sin cluster. Sin conexión obtienes una
  pantalla amigable con opción de reintentar.

Extras: pods en una sola línea con sparklines animados, tablas clásicas con filtro (`t`),
una pestaña de cluster con capacidad y barras de uso en vivo (`6`, necesita metrics-server),
y una columna NET con ↓/↑ bytes/s por pod cuando Prometheus está configurado (`--prom` o
`PROMETHEUS_URL`).

## Recorrido

**TOP — todos los pods rankeados por uso.** Barras, porcentajes, requests/limits; `s` alterna CPU ↔ MEM.

![Blade TOP](docs/screenshots/top.png)

**Mapa de red — deploy → LB → service → pods.** Paquetes animados, IPs, y una alerta cuando
un service no tiene endpoints.

![Mapa de red](docs/screenshots/netmap.png)

**Explorer del pod — contenedores, environment, volúmenes, eventos.** `↵` sobre una
referencia abre el configmap o secret con sus valores.

![Explorer del pod](docs/screenshots/explorer.png)

**Logs en vivo — follow, pausa, scroll, cambio de contenedor.** Los deployments ciclan pods con `n`/`N`.

![Logs en vivo](docs/screenshots/logs.png)

**Pestaña Cluster — versión, nodos, capacidad y uso en vivo.** CPU, memoria, disco y pods
por nodo (necesita metrics-server).

![Pestaña Cluster](docs/screenshots/cluster.png)

**Tablas clásicas — Pods, Deployments, Services, Namespaces, Nodes.** Filtra con `/`, actúa
con las mismas teclas que el DASH.

![Tablas clásicas](docs/screenshots/tables.png)

El recorrido completo — blade de contenedores, cards de namespace, flujo animado, describe
elegante, menús contextuales y acciones sobre deployments — vive en la [guía](docs/guide.md)
(en inglés).

## Teclas

Lo esencial en el DASH (referencia completa en la [guía](docs/guide.md#key-reference)):

| Tecla | Acción |
|-------|--------|
| `↑↓` / `jk` | Moverse en el árbol lateral |
| `←→` / `hl` | Colapsar/expandir namespace · moverse entre cards |
| `↵` / espacio | Cargar pods del namespace a la derecha · abrir pod |
| `tab` | Foco árbol → nodos → cards |
| `T` | TOP de pods por uso (`s` alterna CPU ↔ MEM) |
| `l` / `D` | Logs del pod / describe elegante |
| `x` / clic derecho | Menú contextual del pod |
| `o` | Deployments del namespace · `+`/`-` scale · `R` rollout · `i` imagen |
| `N` / `f` | Mapa de red / flujo animado |
| `/` | Filtrar pods |
| `t` | Alternar dash ↔ tablas |
| `esc` | Volver un nivel |
| `q` | Salir |

## Documentación

La [guía](docs/guide.md) es un tutorial completo con capturas (en inglés):

- 🚀 [Instalación y requisitos](docs/guide.md#install--requirements)
- 🧭 [Primera corrida](docs/guide.md#first-run)
- 🗺 [Recorrido de vistas](docs/guide.md#views-tour)
- ⌨️ [Referencia completa de teclas](docs/guide.md#key-reference)
- 📡 [Columna NET con Prometheus](docs/guide.md#prometheus-net-column)
- 🎭 [Modo demo](docs/guide.md#demo-mode)
- 🏗 [Arquitectura](docs/guide.md#architecture)
- 🛠 [Troubleshooting](docs/guide.md#troubleshooting)

## Estructura del proyecto

```
.
├── main.go                  # punto de entrada (--demo, --prom)
├── internal/
│   ├── k8s/                 # capa de datos: cliente, listados, acciones, logs,
│   │                        # describe, métricas, Prometheus, datos demo
│   └── ui/                  # Bubble Tea: modelo, vista, mouse, paneles, blades
├── docs/
│   ├── guide.md             # tutorial completo
│   └── screenshots/         # imágenes del README y la guía
├── Makefile                 # build / test / cover / vet / fmt
└── .github/workflows/ci.yml # gofmt + vet + tests con cobertura
```

## Hoja de ruta

Ideas para continuar (contribuciones bienvenidas):

- Borrar recursos huérfanos con confirmación.
- Exec interactivo dentro de pods.
- Blade de eventos/alertas y vista de comparar pods.
- Uso de disco por pod (vía Prometheus).

## Contribuir

Las contribuciones son bienvenidas — mira [CONTRIBUTING.md](CONTRIBUTING.md) (en inglés).
En corto: `make fmt`, `make vet` y `make test` deben pasar (CI los corre), y los cambios de
UI se desarrollan más fácil con `go run . --demo`. Los cambios se registran en
[CHANGELOG.md](CHANGELOG.md).

## Licencia

[MIT](LICENSE) © 2026 eddyv73