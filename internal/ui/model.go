package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	corev1 "k8s.io/api/core/v1"

	"kube-cmd-v3/internal/k8s"
)

// Pestañas de la aplicación.
type tabID int

const (
	tabPods tabID = iota
	tabDeployments
	tabServices
	tabNamespaces
	tabNodes
	tabCluster
	tabCount
)

type tabMeta struct {
	id    tabID
	title string
	icon  string
	kind  string
}

var tabList = []tabMeta{
	{tabPods, "Pods", "⬢", k8s.KindPods},
	{tabDeployments, "Deployments", "▲", k8s.KindDeployments},
	{tabServices, "Services", "●", k8s.KindServices},
	{tabNamespaces, "Namespaces", "▤", k8s.KindNamespaces},
	{tabNodes, "Nodes", "■", k8s.KindNodes},
	{tabCluster, "Cluster", "◉", "cluster"},
}

// Mensajes internos.
type (
	dataMsg struct {
		tab  tabID
		rows []table.Row
		err  error
	}
	namespacesMsg struct {
		names []string
		err   error
	}
	reconnectMsg struct {
		client *k8s.Client
		err    error
	}
	detailMsg struct {
		title    string
		lines    [][2]string
		sections []k8s.DescSection
		err      error
	}
	panelMsg struct {
		pods  [][]string
		nodes []k8s.NodeStat
		live  bool
		usage map[string]k8s.PodUse
		err   error
	}
	podMsg struct {
		pod       *corev1.Pod
		ns        string
		err       error
		events    []k8s.EventBrief
		openLogs  bool
		beauty    bool
		deploy    string
		pods      []string
		container string
	}
	clusterMsg struct {
		data *k8s.ClusterData
		err  error
	}
	tickMsg time.Time
)

// detailView muestra el detalle de un recurso.
type detailView struct {
	vp viewport.Model
}

// Model es el estado de la interfaz.
type Model struct {
	client  *k8s.Client
	connErr error
	demo    bool

	tab        tabID
	tables     map[tabID]table.Model
	spinner    spinner.Model
	loading    bool
	firstLoad  bool
	namespace  string // "" = all
	namespaces []string
	fetchErr   error

	view         viewMode
	focus        focusZone
	sideCursor   int
	cardCursor   int
	expanded     map[string]bool
	expandedInit bool
	stats        map[string]*nsStat
	statsOrder   []string
	history      map[string][]int
	cluster      *k8s.ClusterData
	panelNodes   []k8s.NodeStat
	panelLive    bool
	nodeCursor   int
	dashPods     map[string][]dashPod
	rightMode    rightMode
	rightNS      string
	rightPod     string
	rightCursor  int
	contCursor   int
	topCursor    int
	topByMem     bool
	podHist      map[string][]float64
	promURL      string
	promNet      map[string]k8s.NetRate
	promErr      error
	filter       string
	filtering    bool
	tabFilter    string
	tabFiltering bool
	tabFullRows  map[tabID][]table.Row

	detail      *detailView
	podExp      *podExplorer
	log         *logView
	nsDash      *nsDashView
	deployView  *deployViewState
	beauty      *beautyView
	flow        *flowView
	net         *netView
	menu        *ctxMenu
	confirm     *confirmDialog
	imgInput    *imgInputState
	statusMsg   string
	statusOK    string
	lastRefresh time.Time
	frame       int
	now         time.Time
	width       int
	height      int
	ready       bool
}

// New crea el modelo inicial.
func New(client *k8s.Client, connErr error, demo bool) Model {
	s := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(glow)),
	)
	tables := make(map[tabID]table.Model, tabCount)
	for _, t := range tabList {
		tbl := table.New(
			table.WithColumns(columnsFor(t.id)),
			table.WithRows(nil),
			table.WithFocused(true),
			table.WithHeight(10),
		)
		tbl.SetStyles(tableStyles())
		tables[t.id] = tbl
	}
	connected := demo || connErr == nil
	return Model{
		client:      client,
		connErr:     connErr,
		demo:        demo,
		view:        viewPanel,
		tab:         tabPods,
		tables:      tables,
		expanded:    map[string]bool{},
		history:     map[string][]int{},
		spinner:     s,
		loading:     connected,
		firstLoad:   true,
		lastRefresh: time.Now(),
		now:         time.Now(),
	}
}

// Init lanza la carga inicial.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spinner.Tick, tickCmd()}
	if m.demo || m.connErr == nil {
		cmds = append(cmds, m.refreshDataCmd(), namespacesCmd(m.demo, m.client))
	}
	return tea.Batch(cmds...)
}

func tickCmd() tea.Cmd {
	return tea.Tick(400*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) connected() bool {
	return m.demo || (m.client != nil && m.connErr == nil)
}

func (m Model) fetchCurrent() tea.Cmd {
	if m.tab == tabCluster {
		return fetchClusterCmd(m.demo, m.client)
	}
	return fetchCmd(m.tab, m.namespace, m.demo, m.client)
}

// refreshDataCmd trae los datos de la vista activa.
func (m Model) refreshDataCmd() tea.Cmd {
	if m.net != nil {
		return netCmd(m.net.ns, m.demo, m.client)
	}
	if m.flow != nil {
		return flowCmd(m.flow.ns, m.demo, m.client)
	}
	if m.deployView != nil {
		return nsDeploysCmd(m.deployView.ns, m.demo, m.client)
	}
	if m.nsDash != nil {
		return nsDeploysCmd(m.nsDash.ns, m.demo, m.client)
	}
	if m.view == viewPanel {
		if m.promURL != "" || m.demo {
			return tea.Batch(fetchPanelCmd(m.demo, m.client), promCmd(m.promURL, m.demo))
		}
		return fetchPanelCmd(m.demo, m.client)
	}
	return m.fetchCurrent()
}

// refreshCmd trae datos y namespaces de la vista activa.
func (m Model) refreshCmd() tea.Cmd {
	return tea.Batch(m.refreshDataCmd(), namespacesCmd(m.demo, m.client))
}

func fetchPanelCmd(demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return panelMsg{pods: k8s.DemoRows(k8s.KindPods), nodes: k8s.DemoClusterData().Nodes, live: true, usage: k8s.DemoPanelUsage()}
		}
		pods, err := c.ListPods("")
		if err != nil {
			return panelMsg{err: err}
		}
		nodes, live, _ := c.NodesSummary(pods)
		usage, _ := c.PodUsage()
		return panelMsg{pods: pods, nodes: nodes, live: live, usage: usage}
	}
}

// promMsg trae bytes/s por pod desde Prometheus ("ns/pod").
type promMsg struct {
	rates map[string]k8s.NetRate
	err   error
}

// promCmd consulta tasas de red (demo: sintéticas).
func promCmd(url string, demo bool) tea.Cmd {
	return func() tea.Msg {
		if demo {
			return promMsg{rates: k8s.DemoNetRates()}
		}
		if url == "" {
			return promMsg{}
		}
		rates, err := k8s.PodNetRates(url)
		return promMsg{rates: rates, err: err}
	}
}

// SetPromURL configura el Prometheus para tasas de red.
func (m *Model) SetPromURL(u string) {
	m.promURL = u
}

// podCmd trae el objeto completo de un pod para el explorador.
func podCmd(ns, name string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return podMsg{pod: k8s.DemoPod(name), ns: "default", events: k8s.DemoEvents()}
		}
		p, err := c.GetPod(ns, name)
		if err != nil {
			return podMsg{err: err}
		}
		events, _ := c.PodEvents(ns, name)
		return podMsg{pod: p, ns: ns, events: events}
	}
}

// podBeautyCmd trae un pod para su describe elegante.
func podBeautyCmd(ns, name string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return podMsg{pod: k8s.DemoPod(name), ns: "default", events: k8s.DemoEvents(), beauty: true}
		}
		p, err := c.GetPod(ns, name)
		if err != nil {
			return podMsg{err: err}
		}
		events, _ := c.PodEvents(ns, name)
		return podMsg{pod: p, ns: ns, events: events, beauty: true}
	}
}

// podLogCmd trae un pod para abrir directamente su visor de logs,
// posicionado en container ("" = primero).
func podLogCmd(ns, name, deploy string, pods []string, container string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return podMsg{pod: k8s.DemoPod(name), ns: "default", openLogs: true, deploy: deploy, pods: pods, container: container}
		}
		p, err := c.GetPod(ns, name)
		return podMsg{pod: p, ns: ns, err: err, openLogs: true, deploy: deploy, pods: pods, container: container}
	}
}

func deployPodsCmd(ns, deploy string, beauty, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			names := []string{}
			for _, r := range k8s.DemoRows(k8s.KindPods) {
				if ns == "" || (len(r) > 1 && r[1] == ns) {
					names = append(names, r[0])
				}
			}
			if len(names) > 3 {
				names = names[:3]
			}
			return deployPodsMsg{deploy: deploy, ns: ns, pods: names, beauty: beauty}
		}
		pods, err := c.DeployPods(ns, deploy)
		return deployPodsMsg{deploy: deploy, ns: ns, pods: pods, beauty: beauty, err: err}
	}
}

// resCmd trae el contenido de un configmap o secret como detalle.
func resCmd(refKind, ns, name string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			if refKind == refSecret {
				return detailMsg{title: "🔒 Secret · " + name + " · valores decodificados", lines: k8s.DemoSecretData(name)}
			}
			return detailMsg{title: "⚙ ConfigMap · " + name, lines: k8s.DemoConfigMapData(name)}
		}
		if refKind == refSecret {
			lines, err := c.GetSecretData(ns, name)
			return detailMsg{title: "🔒 Secret · " + name + " · valores decodificados", lines: lines, err: err}
		}
		lines, err := c.GetConfigMapData(ns, name)
		return detailMsg{title: "⚙ ConfigMap · " + name, lines: lines, err: err}
	}
}

func fetchClusterCmd(demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return clusterMsg{data: k8s.DemoClusterData()}
		}
		d, err := c.ClusterData()
		return clusterMsg{data: d, err: err}
	}
}

func fetchCmd(tab tabID, ns string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		kind := tabList[tab].kind
		var raw [][]string
		var err error
		if demo || c == nil {
			raw = filterByNS(k8s.DemoRows(kind), ns, kind)
		} else {
			switch kind {
			case k8s.KindPods:
				raw, err = c.ListPods(ns)
			case k8s.KindDeployments:
				raw, err = c.ListDeployments(ns)
			case k8s.KindServices:
				raw, err = c.ListServices(ns)
			case k8s.KindNamespaces:
				raw, err = c.ListNamespaces()
			case k8s.KindNodes:
				raw, err = c.ListNodes()
			}
		}
		if err != nil {
			return dataMsg{tab: tab, err: err}
		}
		return dataMsg{tab: tab, rows: toRows(raw, kind)}
	}
}

func namespacesCmd(demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			return namespacesMsg{names: k8s.DemoNamespaces()}
		}
		names, err := c.NamespaceNames()
		return namespacesMsg{names: names, err: err}
	}
}

func reconnectCmd() tea.Msg {
	c, err := k8s.NewClient()
	return reconnectMsg{client: c, err: err}
}

func detailCmd(kind, ns, name string, demo bool, c *k8s.Client) tea.Cmd {
	return func() tea.Msg {
		if demo || c == nil {
			title, sections := k8s.DemoDescribeFull(kind, name)
			return detailMsg{title: title, sections: sections}
		}
		title, sections, err := c.DescribeFull(kind, ns, name)
		return detailMsg{title: title, sections: sections, err: err}
	}
}

// Update procesa mensajes y eventos.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.ready = true
		m.resize()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case tickMsg:
		m.frame++
		m.now = time.Time(msg)
		if m.flow != nil {
			m.flow.tick++
		}
		if m.net != nil {
			m.net.tick++
		}
		if m.log != nil && m.log.demo && m.log.follow && !m.log.done {
			m.log.demoCtr++
			m.log.lines = append(m.log.lines, demoLogLine(m.log.demoCtr))
			if len(m.log.lines) > maxLogLines {
				m.log.lines = m.log.lines[len(m.log.lines)-maxLogLines:]
			}
			m.log.vp.SetContent(strings.Join(m.log.lines, "\n"))
			m.log.vp.GotoBottom()
		}
		cmds := []tea.Cmd{tickCmd()}
		if m.shouldAutoRefresh() {
			m.loading = true
			cmds = append(cmds, m.refreshDataCmd())
		}
		return m, tea.Batch(cmds...)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case dataMsg:
		t := m.tables[msg.tab]
		if msg.err == nil {
			if m.tabFullRows == nil {
				m.tabFullRows = map[tabID][]table.Row{}
			}
			m.tabFullRows[msg.tab] = msg.rows
			t.SetRows(filterTableRows(msg.rows, m.tabFilter))
		}
		m.tables[msg.tab] = t
		if msg.tab == m.tab {
			m.loading = false
			m.firstLoad = false
			m.lastRefresh = time.Now()
			m.fetchErr = msg.err
		}
		return m, nil

	case promMsg:
		m.promErr = msg.err
		if msg.err == nil && msg.rates != nil {
			m.promNet = msg.rates
		}
		return m, nil

	case namespacesMsg:
		if msg.err == nil {
			m.namespaces = msg.names
			m.ensureExpanded()
			m.statsOrder = mergeOrder(m.namespaces, m.stats)
			m.clampCursors()
		}
		return m, nil

	case panelMsg:
		if msg.err != nil {
			if m.view == viewPanel {
				m.loading = false
				m.firstLoad = false
				m.fetchErr = msg.err
			}
			return m, nil
		}
		m.stats = computeStats(msg.pods)
		m.statsOrder = mergeOrder(m.namespaces, m.stats)
		m.panelNodes = msg.nodes
		m.panelLive = msg.live
		m.dashPods = computeDashPods(msg.pods, msg.usage)
		if m.podHist == nil {
			m.podHist = map[string][]float64{}
		}
		for ns, pods := range m.dashPods {
			for _, p := range pods {
				if p.cpuPct < 0 {
					continue
				}
				key := ns + "/" + p.name
				h := append(m.podHist[key], p.cpuPct)
				if len(h) > 12 {
					h = h[len(h)-12:]
				}
				m.podHist[key] = h
				for _, ctr := range p.ctrs {
					if ctr.cpuPct < 0 {
						continue
					}
					ckey := key + "#" + ctr.name
					ch := append(m.podHist[ckey], ctr.cpuPct)
					if len(ch) > 12 {
						ch = ch[len(ch)-12:]
					}
					m.podHist[ckey] = ch
				}
			}
		}
		if m.rightMode == rightPods {
			if _, ok := m.dashPods[m.rightNS]; !ok && len(m.dashPods) > 0 {
				// El namespace cargado ya no tiene pods: volver a nodos.
				if _, has := m.stats[m.rightNS]; !has {
					m.rightMode = rightNodes
				}
			}
			m.clampRightCursor()
		}
		if m.rightMode == rightTop {
			m.clampTopCursor()
		}
		for _, ns := range m.statsOrder {
			h := append(m.history[ns], m.stats[ns].restarts)
			if len(h) > 10 {
				h = h[len(h)-10:]
			}
			m.history[ns] = h
		}
		m.ensureExpanded()
		m.clampCursors()
		m.fetchErr = nil
		if m.view == viewPanel {
			m.loading = false
			m.firstLoad = false
			m.lastRefresh = time.Now()
		}
		return m, nil

	case menuMsg:
		m.loading = false
		m.menu = &ctxMenu{ns: msg.ns, pod: msg.pod, deploy: msg.deploy, items: buildMenuItems(msg.pod, msg.deploy)}
		return m, nil

	case deploySpecMsg:
		m.loading = false
		if msg.err != nil {
			m.statusOK = ""
			m.statusMsg = msg.err.Error()
			return m, nil
		}
		m.openImgInput(msg.ns, msg.deploy, msg.names, msg.images)
		return m, nil

	case resultMsg:
		m.menu = nil
		m.confirm = nil
		m.loading = false
		if msg.err != nil {
			m.statusOK = ""
			m.statusMsg = msg.err.Error()
			if len(m.statusMsg) > 140 {
				m.statusMsg = m.statusMsg[:137] + "..."
			}
		} else {
			m.statusMsg = ""
			m.statusOK = msg.label
		}
		return m, m.refreshDataCmd()

	case netMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = "Could not trace network: " + msg.err.Error()
			return m, nil
		}
		if m.net == nil || m.net.ns != msg.ns {
			m.net = &netView{ns: msg.ns}
		}
		m.net.doc = msg.doc
		if m.net.cursor >= len(msg.doc.Services) {
			m.net.cursor = len(msg.doc.Services) - 1
		}
		if m.net.cursor < 0 {
			m.net.cursor = 0
		}
		return m, nil

	case flowMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = "Could not trace flow: " + msg.err.Error()
			return m, nil
		}
		if m.flow == nil || m.flow.ns != msg.ns {
			m.flow = &flowView{ns: msg.ns}
		}
		m.flow.doc = msg.doc
		if m.flow.cursor >= len(msg.doc.Links) {
			m.flow.cursor = len(msg.doc.Links) - 1
		}
		if m.flow.cursor < 0 {
			m.flow.cursor = 0
		}
		return m, nil

	case nsDeploysMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = "Could not load deployments: " + msg.err.Error()
			return m, nil
		}
		if m.nsDash == nil || m.nsDash.ns != msg.ns {
			m.nsDash = &nsDashView{ns: msg.ns}
		}
		m.nsDash.deploys = msg.deploys
		m.nsDash.loose = msg.loose
		if m.nsDash.cursor >= len(msg.deploys) {
			m.nsDash.cursor = len(msg.deploys) - 1
		}
		if m.nsDash.cursor < 0 {
			m.nsDash.cursor = 0
		}
		if m.deployView != nil && m.deployView.ns == msg.ns {
			for _, d := range msg.deploys {
				if d.Name == m.deployView.deploy {
					m.deployView.pods = d.Pods
					if m.deployView.cursor >= len(d.Pods) {
						m.deployView.cursor = len(d.Pods) - 1
					}
					if m.deployView.cursor < 0 {
						m.deployView.cursor = 0
					}
					break
				}
			}
		}
		m.fetchErr = nil
		m.lastRefresh = time.Now()
		return m, nil

	case deployPodsMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = "Could not list pods: " + msg.err.Error()
			return m, nil
		}
		if len(msg.pods) == 0 {
			m.statusMsg = "Deployment has no pods"
			return m, nil
		}
		if msg.beauty {
			return m, podBeautyCmd(msg.ns, msg.pods[0], m.demo, m.client)
		}
		return m, podLogCmd(msg.ns, msg.pods[0], msg.deploy, msg.pods, "", m.demo, m.client)

	case logChunkMsg:
		if m.log == nil {
			return m, nil
		}
		m.log.lines = append(m.log.lines, msg.lines...)
		if len(m.log.lines) > maxLogLines {
			m.log.lines = m.log.lines[len(m.log.lines)-maxLogLines:]
		}
		m.log.vp.SetContent(strings.Join(m.log.lines, "\n"))
		if m.log.follow {
			m.log.vp.GotoBottom()
		}
		return m, waitLogChunk(m.log)

	case logDoneMsg:
		if m.log == nil || msg.cancelled {
			return m, nil
		}
		m.log.done = true
		if msg.err != nil {
			m.log.doneErr = msg.err.Error()
		}
		return m, nil

	case clusterMsg:
		if msg.err != nil {
			if m.view == viewTable && m.tab == tabCluster {
				m.loading = false
				m.firstLoad = false
				m.fetchErr = msg.err
			}
			return m, nil
		}
		m.cluster = msg.data
		m.fetchErr = nil
		if m.view == viewTable && m.tab == tabCluster {
			m.loading = false
			m.firstLoad = false
			m.lastRefresh = time.Now()
		}
		return m, nil

	case podMsg:
		m.loading = false
		if msg.err != nil || msg.pod == nil {
			m.statusMsg = "Could not load pod"
			if msg.err != nil {
				m.statusMsg += ": " + msg.err.Error()
			}
			return m, nil
		}
		if msg.openLogs {
			m.openLogView(msg.ns, msg.pod, msg.deploy, msg.pods)
			if msg.container != "" && m.log != nil {
				for i, c := range m.log.containers {
					if c == msg.container {
						m.reopenLog(i, m.log.podIdx)
						break
					}
				}
			}
			return m, waitLogChunk(m.log)
		}
		if msg.beauty {
			vp := viewport.New(m.detailWidth(), m.detailHeight())
			vp.SetContent(renderBeautyContent(msg.pod, msg.events, m.detailWidth()))
			m.beauty = &beautyView{ns: msg.ns, name: msg.pod.Name, vp: vp}
			return m, nil
		}
		m.podExp = &podExplorer{pod: msg.pod, ns: msg.ns, items: append(buildPodItems(msg.pod), eventItems(msg.events)...)}
		return m, nil

	case reconnectMsg:
		if msg.err != nil {
			m.connErr = msg.err
			m.loading = false
			return m, nil
		}
		m.client = msg.client
		m.connErr = nil
		m.loading = true
		m.firstLoad = true
		return m, tea.Batch(m.fetchCurrent(), namespacesCmd(false, msg.client))

	case detailMsg:
		m.loading = false
		if msg.err != nil {
			m.statusMsg = "Could not load detail: " + msg.err.Error()
			return m, nil
		}
		vp := viewport.New(m.detailWidth(), m.detailHeight())
		vp.SetContent(renderDetailContent(msg.title, msg.lines, msg.sections, m.detailWidth()))
		m.detail = &detailView{vp: vp}
		return m, nil
	}

	// Reenviar al spinner por si acaso (no debería llegar aquí).
	return m, nil
}

func (m Model) shouldAutoRefresh() bool {
	return m.connected() && !m.loading && m.detail == nil &&
		time.Since(m.lastRefresh) > 30*time.Second
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Salida global.
	if key == "q" || key == "ctrl+c" {
		return m, tea.Quit
	}

	// Confirmación y menú contextual (modales).
	if m.imgInput != nil {
		return m.handleImgInputKey(msg)
	}
	if m.confirm != nil {
		return m.handleConfirmKey(msg)
	}
	if m.menu != nil {
		return m.handleMenuKey(msg)
	}

	// En vista de detalle: navegar o volver.
	if m.detail != nil {
		switch key {
		case "esc", "enter":
			m.detail = nil
			return m, nil
		}
		vp, cmd := m.detail.vp.Update(msg)
		m.detail.vp = vp
		return m, cmd
	}

	// En el visor de logs.
	if m.log != nil {
		return m.handleLogKey(msg)
	}

	// En el describe elegante.
	if m.beauty != nil {
		return m.handleBeautyKey(msg)
	}

	// En la vista de flujo.
	if m.flow != nil {
		return m.handleFlowKey(msg)
	}

	// En la vista de red.
	if m.net != nil {
		return m.handleNetKey(msg)
	}

	// En el explorador del pod: navegar, abrir referencias o volver.
	if m.podExp != nil {
		return m.handleExplorerKey(msg)
	}

	// En la lista de pods del deployment.
	if m.deployView != nil {
		return m.handleDeployKey(msg)
	}

	// En el dashboard del namespace.
	if m.nsDash != nil {
		return m.handleNsDashKey(msg)
	}

	// Sin conexión: solo reintentar, demo o salir.
	if !m.connected() {
		switch key {
		case "r":
			m.loading = true
			return m, reconnectCmd
		case "d":
			m.demo = true
			m.loading = true
			m.firstLoad = true
			return m, tea.Batch(m.fetchCurrent(), namespacesCmd(true, nil))
		}
		return m, nil
	}

	// Atajos globales de vista.
	switch key {
	case "t":
		return m.toggleView()
	case "1", "2", "3", "4", "5", "6":
		m.view = viewTable
		return m.switchTab(tabID(key[0] - '1'))
	}

	if m.view == viewPanel {
		return m.handlePanelKey(msg)
	}

	if m.tabFiltering {
		return m.handleTableFilterInput(msg)
	}

	switch key {
	case "tab":
		return m.switchTab((m.tab + 1) % tabCount)
	case "shift+tab":
		return m.switchTab((m.tab + tabCount - 1) % tabCount)
	case "n":
		m.nextNamespace()
		m.loading = true
		return m, m.fetchCurrent()
	case "N":
		if m.namespace != "" {
			m.namespace = ""
			m.loading = true
			return m, m.fetchCurrent()
		}
		return m, nil
	case "r":
		m.loading = true
		m.statusMsg = ""
		m.statusOK = ""
		return m, m.refreshCmd()
	case "d":
		return m.toggleDemo()
	case "enter":
		return m.openDetail()
	case "l":
		return m.openLogFromTable()
	case "D":
		return m.openBeautyFromTable()
	case "x":
		return m.openMenuFromTable()
	case "+", "=":
		if ns, name, ok := m.selectedDeploy(); ok {
			m.loading = true
			return m, scaleDeployCmd(ns, name, 1, m.demo, m.client)
		}
		return m, nil
	case "-", "_":
		if ns, name, ok := m.selectedDeploy(); ok {
			m.loading = true
			return m, scaleDeployCmd(ns, name, -1, m.demo, m.client)
		}
		return m, nil
	case "R":
		if ns, name, ok := m.selectedDeploy(); ok {
			m.confirmRollout(ns, name)
		}
		return m, nil
	case "i":
		if ns, name, ok := m.selectedDeploy(); ok {
			m.loading = true
			return m, deploySpecCmd(ns, name, m.demo, m.client)
		}
		return m, nil
	case "/":
		m.tabFiltering = true
		return m, nil
	case "esc":
		if m.tabFilter != "" {
			m.tabFilter = ""
			m.applyTabFilter()
		}
		return m, nil
	}

	// Movimiento dentro de la tabla (↑↓, j/k, pgup/pgdn...).
	t := m.tables[m.tab]
	t, cmd := t.Update(msg)
	m.tables[m.tab] = t
	return m, cmd
}

func (m Model) switchTab(t tabID) (tea.Model, tea.Cmd) {
	if t == m.tab || t < 0 || t >= tabCount {
		return m, nil
	}
	old := m.tables[m.tab]
	old.Blur()
	m.tables[m.tab] = old
	m.tab = t
	cur := m.tables[m.tab]
	cur.Focus()
	m.tables[m.tab] = cur
	m.loading = true
	m.statusMsg = ""
	m.statusOK = ""
	return m, m.fetchCurrent()
}

func (m *Model) nextNamespace() {
	if len(m.namespaces) == 0 {
		return
	}
	if m.namespace == "" {
		m.namespace = m.namespaces[0]
		return
	}
	for i, ns := range m.namespaces {
		if ns == m.namespace {
			m.namespace = m.namespaces[(i+1)%len(m.namespaces)]
			return
		}
	}
	m.namespace = ""
}

func (m Model) openDetail() (tea.Model, tea.Cmd) {
	t := m.tables[m.tab]
	row := t.SelectedRow()
	if row == nil || len(row) == 0 {
		return m, nil
	}
	kind := tabList[m.tab].kind
	name := row[0]
	ns := m.namespace
	// Tabs con columna de namespace y filtro "todos": leerlo de la fila.
	if m.namespace == "" && (kind == k8s.KindPods || kind == k8s.KindDeployments || kind == k8s.KindServices) && len(row) > 1 {
		ns = row[1]
	}
	if kind == k8s.KindNamespaces || kind == k8s.KindNodes {
		ns = ""
	}
	if kind == k8s.KindPods {
		return m.openPodExplorer(ns, name)
	}
	m.loading = true
	return m, detailCmd(kind, ns, name, m.demo, m.client)
}

// toggleDemo alterna el modo demo y recarga la vista activa.
func (m Model) toggleDemo() (tea.Model, tea.Cmd) {
	m.demo = !m.demo
	if !m.demo && m.client == nil {
		// Sin cliente real no se puede salir del modo demo.
		m.demo = true
		return m, nil
	}
	m.loading = true
	m.firstLoad = true
	return m, tea.Batch(m.refreshDataCmd(), namespacesCmd(m.demo, m.client))
}

// toggleView alterna entre panel y tablas.
func (m Model) toggleView() (tea.Model, tea.Cmd) {
	if m.view == viewPanel {
		m.view = viewTable
		if len(m.tables[m.tab].Rows()) == 0 {
			m.loading = true
			return m, m.fetchCurrent()
		}
		return m, nil
	}
	m.view = viewPanel
	if len(m.statsOrder) == 0 {
		m.loading = true
		m.firstLoad = true
		return m, fetchPanelCmd(m.demo, m.client)
	}
	return m, nil
}

// gotoTable salta a la tabla de pods filtrada por namespace.
func (m Model) gotoTable(ns string) (tea.Model, tea.Cmd) {
	m.nsDash = nil
	m.deployView = nil
	old := m.tables[m.tab]
	old.Blur()
	m.tables[m.tab] = old
	m.view = viewTable
	m.tab = tabPods
	cur := m.tables[m.tab]
	cur.Focus()
	m.tables[m.tab] = cur
	m.namespace = ns
	m.loading = true
	m.statusMsg = ""
	m.statusOK = ""
	return m, m.fetchCurrent()
}

func (m Model) openPodExplorer(ns, name string) (tea.Model, tea.Cmd) {
	m.loading = true
	return m, podCmd(ns, name, m.demo, m.client)
}

// activateSideItem actúa sobre una fila del árbol: en una cabecera carga
// sus pods en el panel derecho (sin salir del DASH); en un pod abre su explorador.
func (m Model) activateSideItem(idx int) (tea.Model, tea.Cmd) {
	items := m.sideItems()
	if idx < 0 || idx >= len(items) {
		return m, nil
	}
	it := items[idx]
	if it.pod == "" {
		return m.loadRightPods(it.ns)
	}
	return m.openPodExplorer(it.ns, it.pod)
}

// loadRightPods carga los pods de un namespace en el panel derecho,
// sin salir del DASH, y pasa el foco a ese panel.
func (m Model) loadRightPods(ns string) (tea.Model, tea.Cmd) {
	m.rightMode = rightPods
	m.rightNS = ns
	m.rightPod = ""
	m.rightCursor = 0
	m.focus = focusNodes
	return m, nil
}

// loadRightContainers muestra los contenedores de un pod en el blade derecho.
func (m Model) loadRightContainers(ns, pod string) (tea.Model, tea.Cmd) {
	m.rightMode = rightContainers
	m.rightNS = ns
	m.rightPod = pod
	m.contCursor = 0
	m.focus = focusNodes
	return m, nil
}

func (m *Model) clampContCursor() {
	ctrs := m.rightContainers()
	if len(ctrs) == 0 {
		m.contCursor = 0
	} else if m.contCursor >= len(ctrs) {
		m.contCursor = len(ctrs) - 1
	} else if m.contCursor < 0 {
		m.contCursor = 0
	}
}

func (m *Model) clampTopCursor() {
	entries := m.topPods()
	if len(entries) == 0 {
		m.topCursor = 0
	} else if m.topCursor >= len(entries) {
		m.topCursor = len(entries) - 1
	} else if m.topCursor < 0 {
		m.topCursor = 0
	}
}

// rightSelection devuelve ns, pod y contenedor ("" si no aplica) del blade.
func (m Model) rightSelection() (ns, pod, container string) {
	if m.rightMode == rightTop {
		ns, pod := m.topSelection()
		return ns, pod, ""
	}
	ns = m.rightNS
	if m.rightMode == rightContainers {
		pod = m.rightPod
		if ctrs := m.rightContainers(); m.contCursor >= 0 && m.contCursor < len(ctrs) {
			container = ctrs[m.contCursor].name
		}
		return ns, pod, container
	}
	if pods := m.rightPods(); m.rightCursor >= 0 && m.rightCursor < len(pods) {
		pod = pods[m.rightCursor].name
	}
	return ns, pod, ""
}

func (m *Model) clampRightCursor() {
	pods := m.rightPods()
	if len(pods) == 0 {
		m.rightCursor = 0
	} else if m.rightCursor >= len(pods) {
		m.rightCursor = len(pods) - 1
	} else if m.rightCursor < 0 {
		m.rightCursor = 0
	}
}

// backToNodes devuelve el panel derecho a la vista de nodos.
func (m Model) backToNodes() (tea.Model, tea.Cmd) {
	m.rightMode = rightNodes
	m.focus = focusSidebar
	return m, nil
}

// goBack retrocede un nivel del DASH: la comparten esc y el mouse.
func (m Model) goBack() (tea.Model, tea.Cmd) {
	if m.filter != "" {
		m.filter = ""
		m.clampCursors()
		m.clampRightCursor()
		m.clampContCursor()
		m.clampTopCursor()
		return m, nil
	}
	if m.rightMode == rightContainers {
		m.rightMode = rightPods
		m.focus = focusNodes
		return m, nil
	}
	if m.rightMode == rightPods || m.rightMode == rightTop {
		return m.backToNodes()
	}
	return m, nil
}

// openSelectedNsDash abre el dashboard del namespace seleccionado (tecla o).
func (m Model) openSelectedNsDash() (tea.Model, tea.Cmd) {
	switch m.focus {
	case focusCards:
		if m.cardCursor >= 0 && m.cardCursor < len(m.statsOrder) {
			return m.openNsDash(m.statsOrder[m.cardCursor])
		}
	case focusSidebar:
		items := m.sideItems()
		if m.sideCursor >= 0 && m.sideCursor < len(items) {
			return m.openNsDash(items[m.sideCursor].ns)
		}
	case focusNodes:
		if m.rightMode == rightPods || m.rightMode == rightContainers {
			return m.openNsDash(m.rightNS)
		}
	}
	return m, nil
}

// openNetForSelected abre el mapa de red del namespace seleccionado (tecla N).
func (m Model) openNetForSelected() (tea.Model, tea.Cmd) {
	switch m.focus {
	case focusCards:
		if m.cardCursor >= 0 && m.cardCursor < len(m.statsOrder) {
			return m.openNet(m.statsOrder[m.cardCursor])
		}
	case focusSidebar:
		items := m.sideItems()
		if m.sideCursor >= 0 && m.sideCursor < len(items) {
			return m.openNet(items[m.sideCursor].ns)
		}
	case focusNodes:
		if m.rightMode == rightPods || m.rightMode == rightContainers {
			return m.openNet(m.rightNS)
		}
	}
	return m, nil
}

// openNet abre el mapa de red de un namespace.
func (m Model) openNet(ns string) (tea.Model, tea.Cmd) {
	m.net = &netView{ns: ns}
	m.loading = true
	return m, netCmd(ns, m.demo, m.client)
}

// openNsDash abre el dashboard de deployments de un namespace.
func (m Model) openNsDash(ns string) (tea.Model, tea.Cmd) {
	m.nsDash = &nsDashView{ns: ns}
	m.loading = true
	return m, nsDeploysCmd(ns, m.demo, m.client)
}

// openNodeDescribe abre el describe de un nodo (teclado y mouse).
func (m Model) openNodeDescribe(idx int) (tea.Model, tea.Cmd) {
	if idx < 0 || idx >= len(m.panelNodes) {
		return m, nil
	}
	m.loading = true
	return m, detailCmd(k8s.KindNodes, "", m.panelNodes[idx].Name, m.demo, m.client)
}

func (m Model) sideItems() []sideItem {
	return flattenSidebar(m.statsOrder, m.stats, m.expanded, m.filter)
}

func (m *Model) clampCursors() {
	if n := len(m.sideItems()); n == 0 {
		m.sideCursor = 0
	} else if m.sideCursor >= n {
		m.sideCursor = n - 1
	} else if m.sideCursor < 0 {
		m.sideCursor = 0
	}
	if n := len(m.statsOrder); n == 0 {
		m.cardCursor = 0
	} else if m.cardCursor >= n {
		m.cardCursor = n - 1
	} else if m.cardCursor < 0 {
		m.cardCursor = 0
	}
	if n := len(m.panelNodes); n == 0 {
		m.nodeCursor = 0
	} else if m.nodeCursor >= n {
		m.nodeCursor = n - 1
	} else if m.nodeCursor < 0 {
		m.nodeCursor = 0
	}
}

// ensureExpanded expande por defecto los namespaces de usuario.
func (m *Model) ensureExpanded() {
	if m.expandedInit {
		return
	}
	if len(m.namespaces) == 0 && len(m.stats) == 0 {
		return
	}
	m.expandedInit = true
	for _, ns := range m.namespaces {
		if !strings.HasPrefix(ns, "kube-") {
			m.expanded[ns] = true
		}
	}
	for ns := range m.stats {
		if _, ok := m.expanded[ns]; !ok && !strings.HasPrefix(ns, "kube-") {
			m.expanded[ns] = true
		}
	}
}

// handleFilterInput captura texto para el filtro del DASH.
func (m Model) handleFilterInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc, tea.KeyEnter:
		m.filtering = false
		return m, nil
	case tea.KeyBackspace:
		if len(m.filter) > 0 {
			m.filter = m.filter[:len(m.filter)-1]
		}
	case tea.KeyRunes:
		m.filter += string(msg.Runes)
	case tea.KeySpace:
		m.filter += " "
	default:
		return m, nil
	}
	m.clampCursors()
	m.clampRightCursor()
	m.clampContCursor()
	m.clampTopCursor()
	return m, nil
}

// handleTableFilterInput captura texto para el filtro de tablas.
func (m Model) handleTableFilterInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc, tea.KeyEnter:
		m.tabFiltering = false
		return m, nil
	case tea.KeyBackspace:
		if m.tabFilter != "" {
			r := []rune(m.tabFilter)
			m.tabFilter = string(r[:len(r)-1])
		}
	case tea.KeyRunes:
		m.tabFilter += string(msg.Runes)
	case tea.KeySpace:
		m.tabFilter += " "
	default:
		return m, nil
	}
	m.applyTabFilter()
	return m, nil
}

// filterTableRows filtra filas por subcadena (todas las celdas).
func filterTableRows(rows []table.Row, q string) []table.Row {
	if q == "" {
		return rows
	}
	q = strings.ToLower(q)
	out := []table.Row{}
	for _, r := range rows {
		for _, c := range r {
			if strings.Contains(strings.ToLower(c), q) {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// applyTabFilter reaplica el filtro sobre las filas completas de la pestaña.
func (m *Model) applyTabFilter() {
	full, ok := m.tabFullRows[m.tab]
	if !ok {
		return
	}
	t := m.tables[m.tab]
	t.SetRows(filterTableRows(full, m.tabFilter))
	t.GotoTop()
	m.tables[m.tab] = t
}

// handlePanelKey procesa teclas en la vista de panel.
func (m Model) handlePanelKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.filtering {
		return m.handleFilterInput(msg)
	}
	key := msg.String()
	switch key {
	case "/":
		m.filtering = true
		m.focus = focusSidebar
		return m, nil
	case "tab":
		switch m.focus {
		case focusSidebar:
			m.focus = focusNodes
		case focusNodes:
			m.focus = focusCards
		default:
			m.focus = focusSidebar
		}
		return m, nil
	case "r":
		m.loading = true
		m.statusMsg = ""
		m.statusOK = ""
		return m, m.refreshCmd()
	case "d":
		return m.toggleDemo()
	case "o":
		return m.openSelectedNsDash()
	case "n":
		m.focus = focusSidebar
		m.jumpHeader(1)
		return m, nil
	case "N":
		return m.openNetForSelected()
	case "P":
		m.focus = focusSidebar
		m.jumpHeader(-1)
		return m, nil
	case "T":
		m.rightMode = rightTop
		m.focus = focusNodes
		m.clampTopCursor()
		return m, nil
	case "s":
		if m.rightMode == rightTop {
			m.topByMem = !m.topByMem
			m.clampTopCursor()
		}
		return m, nil
	case "l":
		if m.focus == focusNodes && m.rightMode != rightNodes {
			ns, pod, container := m.rightSelection()
			if pod != "" {
				m.loading = true
				return m, podLogCmd(ns, pod, "", nil, container, m.demo, m.client)
			}
			return m, nil
		}
		if m.focus == focusSidebar {
			items := m.sideItems()
			if m.sideCursor >= 0 && m.sideCursor < len(items) && items[m.sideCursor].pod != "" {
				it := items[m.sideCursor]
				m.loading = true
				return m, podLogCmd(it.ns, it.pod, "", nil, "", m.demo, m.client)
			}
		}
		return m, nil
	case "D":
		if m.focus == focusNodes && m.rightMode != rightNodes {
			ns, pod, _ := m.rightSelection()
			if pod != "" {
				m.loading = true
				return m, podBeautyCmd(ns, pod, m.demo, m.client)
			}
			return m, nil
		}
		if m.focus == focusSidebar {
			items := m.sideItems()
			if m.sideCursor >= 0 && m.sideCursor < len(items) && items[m.sideCursor].pod != "" {
				it := items[m.sideCursor]
				m.loading = true
				return m, podBeautyCmd(it.ns, it.pod, m.demo, m.client)
			}
		}
		return m, nil
	case "x":
		if m.focus == focusNodes && m.rightMode != rightNodes {
			ns, pod, _ := m.rightSelection()
			if pod != "" {
				return m, m.openPodMenu(ns, pod)
			}
			return m, nil
		}
		if m.focus == focusSidebar {
			items := m.sideItems()
			if m.sideCursor >= 0 && m.sideCursor < len(items) && items[m.sideCursor].pod != "" {
				it := items[m.sideCursor]
				return m, m.openPodMenu(it.ns, it.pod)
			}
		}
		return m, nil
	case "esc":
		return m.goBack()
	}

	if m.focus == focusCards {
		switch key {
		case "left", "h", "up", "k":
			m.cardCursor--
		case "right", "l", "down", "j":
			m.cardCursor++
		case "enter", " ":
			if m.cardCursor >= 0 && m.cardCursor < len(m.statsOrder) {
				return m.loadRightPods(m.statsOrder[m.cardCursor])
			}
			return m, nil
		default:
			return m, nil
		}
		m.clampCursors()
		return m, nil
	}

	if m.focus == focusNodes {
		if m.rightMode == rightTop {
			entries := m.topPods()
			switch key {
			case "up", "k":
				m.topCursor--
			case "down", "j":
				m.topCursor++
			case "pgup":
				m.topCursor -= 10
			case "pgdown":
				m.topCursor += 10
			case "home":
				m.topCursor = 0
			case "end":
				m.topCursor = len(entries) - 1
			case "enter":
				if ns, pod := m.topSelection(); pod != "" {
					return m.openPodExplorer(ns, pod)
				}
				return m, nil
			default:
				return m, nil
			}
			m.clampTopCursor()
			return m, nil
		}
		if m.rightMode == rightContainers {
			ctrs := m.rightContainers()
			switch key {
			case "up", "k":
				m.contCursor--
			case "down", "j":
				m.contCursor++
			case "home":
				m.contCursor = 0
			case "end":
				m.contCursor = len(ctrs) - 1
			case "enter", " ":
				if m.rightPod != "" {
					return m.openPodExplorer(m.rightNS, m.rightPod)
				}
				return m, nil
			default:
				return m, nil
			}
			m.clampContCursor()
			return m, nil
		}
		if m.rightMode == rightPods {
			pods := m.rightPods()
			switch key {
			case "up", "k":
				m.rightCursor--
			case "down", "j":
				m.rightCursor++
			case "pgup":
				m.rightCursor -= 10
			case "pgdown":
				m.rightCursor += 10
			case "home":
				m.rightCursor = 0
			case "end":
				m.rightCursor = len(pods) - 1
			case "enter", " ":
				if m.rightCursor >= 0 && m.rightCursor < len(pods) {
					return m.loadRightContainers(m.rightNS, pods[m.rightCursor].name)
				}
				return m, nil
			default:
				return m, nil
			}
			m.clampRightCursor()
			return m, nil
		}
		switch key {
		case "up", "k":
			m.nodeCursor--
		case "down", "j":
			m.nodeCursor++
		case "enter":
			return m.openNodeDescribe(m.nodeCursor)
		default:
			return m, nil
		}
		m.clampCursors()
		return m, nil
	}

	items := m.sideItems()
	switch key {
	case "up", "k":
		m.sideCursor--
	case "down", "j":
		m.sideCursor++
	case "pgup":
		m.sideCursor -= 10
	case "pgdown":
		m.sideCursor += 10
	case "home":
		m.sideCursor = 0
	case "end":
		m.sideCursor = len(items) - 1
	case "left", "h":
		m.collapseAtCursor(items)
	case "right":
		m.expandAtCursor(items)
	case "enter", " ":
		return m.activateSideItem(m.sideCursor)
	default:
		return m, nil
	}
	m.clampCursors()
	return m, nil
}

func (m *Model) collapseAtCursor(items []sideItem) {
	if m.sideCursor < 0 || m.sideCursor >= len(items) {
		return
	}
	it := items[m.sideCursor]
	if it.pod == "" {
		m.expanded[it.ns] = false
		return
	}
	for i := m.sideCursor; i >= 0; i-- {
		if items[i].pod == "" {
			m.sideCursor = i
			return
		}
	}
}

func (m *Model) expandAtCursor(items []sideItem) {
	if m.sideCursor < 0 || m.sideCursor >= len(items) {
		return
	}
	if items[m.sideCursor].pod == "" {
		m.expanded[items[m.sideCursor].ns] = true
	}
}

// jumpHeader mueve el cursor a la siguiente cabecera de namespace.
func (m *Model) jumpHeader(dir int) {
	items := flattenSidebar(m.statsOrder, m.stats, m.expanded, m.filter)
	if len(items) == 0 {
		return
	}
	if dir > 0 {
		for i := m.sideCursor + 1; i < len(items); i++ {
			if items[i].pod == "" {
				m.sideCursor = i
				return
			}
		}
		return
	}
	for i := m.sideCursor - 1; i >= 0; i-- {
		if items[i].pod == "" {
			m.sideCursor = i
			return
		}
	}
}

// handleExplorerKey procesa teclas dentro del explorador del pod.
func (m Model) handleExplorerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	exp := m.podExp
	switch key {
	case "esc":
		m.podExp = nil
		return m, nil
	case "r":
		m.loading = true
		return m, podCmd(exp.ns, exp.pod.Name, m.demo, m.client)
	case "l":
		m.openLogView(exp.ns, exp.pod, "", nil)
		return m, waitLogChunk(m.log)
	case "x":
		return m, m.openPodMenu(exp.ns, exp.pod.Name)
	case "up", "k":
		exp.cursor--
	case "down", "j":
		exp.cursor++
	case "pgup":
		exp.cursor -= 10
	case "pgdown":
		exp.cursor += 10
	case "home":
		exp.cursor = 0
	case "end":
		exp.cursor = len(exp.items) - 1
	case "enter":
		if exp.cursor < 0 || exp.cursor >= len(exp.items) {
			return m, nil
		}
		it := exp.items[exp.cursor]
		if it.refKind == "" {
			return m, nil
		}
		m.loading = true
		return m, resCmd(it.refKind, exp.ns, it.refName, m.demo, m.client)
	default:
		return m, nil
	}
	if exp.cursor < 0 {
		exp.cursor = 0
	}
	if exp.cursor >= len(exp.items) {
		exp.cursor = len(exp.items) - 1
	}
	return m, nil
}

func (m Model) resize() {
	w := m.width - 6
	if w < 20 {
		w = 20
	}
	h := m.height - 9
	if h < 5 {
		h = 5
	}
	for id, t := range m.tables {
		t.SetWidth(w)
		t.SetHeight(h)
		m.tables[id] = t
	}
	if m.detail != nil {
		m.detail.vp.Width = m.detailWidth()
		m.detail.vp.Height = m.detailHeight()
	}
	if m.log != nil {
		m.log.vp.Width = m.logWidth()
		m.log.vp.Height = m.logHeight()
	}
	if m.beauty != nil {
		m.beauty.vp.Width = m.detailWidth()
		m.beauty.vp.Height = m.detailHeight()
	}
}

func (m Model) detailWidth() int {
	w := m.width - 14
	if w < 30 {
		w = 30
	}
	return w
}

func (m Model) detailHeight() int {
	h := m.height - 14
	if h < 6 {
		h = 6
	}
	return h
}

// filterByNS filtra filas demo por namespace (columna 1 en kinds con namespace).
func filterByNS(rows [][]string, ns, kind string) [][]string {
	if ns == "" {
		return rows
	}
	switch kind {
	case k8s.KindPods, k8s.KindDeployments, k8s.KindServices:
		out := [][]string{}
		for _, r := range rows {
			if len(r) > 1 && r[1] == ns {
				out = append(out, r)
			}
		}
		return out
	}
	return rows
}

// toRows convierte filas crudas en filas de tabla con iconos de estado.
func toRows(raw [][]string, kind string) []table.Row {
	rows := make([]table.Row, 0, len(raw))
	for _, r := range raw {
		row := append([]string{}, r...)
		switch kind {
		case k8s.KindPods:
			if len(row) > 3 {
				row[3] = statusIcon(row[3]) + " " + row[3]
			}
		case k8s.KindDeployments:
			if len(row) > 2 {
				row[2] = deployIcon(row[2]) + " " + row[2]
			}
		case k8s.KindNamespaces:
			if len(row) > 1 {
				row[1] = statusIcon(row[1]) + " " + row[1]
			}
		case k8s.KindNodes:
			if len(row) > 1 {
				row[1] = statusIcon(row[1]) + " " + row[1]
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func deployIcon(ready string) string {
	parts := strings.Split(ready, "/")
	if len(parts) != 2 {
		return "○"
	}
	if parts[0] == parts[1] && parts[0] != "0" {
		return "●"
	}
	if parts[0] == "0" {
		return "✖"
	}
	return "◐"
}

func columnsFor(tab tabID) []table.Column {
	switch tab {
	case tabPods:
		return []table.Column{
			{Title: "NAME", Width: 32},
			{Title: "NAMESPACE", Width: 14},
			{Title: "READY", Width: 7},
			{Title: "STATUS", Width: 20},
			{Title: "RESTARTS", Width: 9},
			{Title: "AGE", Width: 6},
			{Title: "IP", Width: 14},
			{Title: "NODE", Width: 16},
		}
	case tabDeployments:
		return []table.Column{
			{Title: "NAME", Width: 30},
			{Title: "NAMESPACE", Width: 14},
			{Title: "READY", Width: 10},
			{Title: "UPDATED", Width: 10},
			{Title: "AVAIL", Width: 10},
			{Title: "AGE", Width: 6},
		}
	case tabServices:
		return []table.Column{
			{Title: "NAME", Width: 26},
			{Title: "NAMESPACE", Width: 14},
			{Title: "TYPE", Width: 12},
			{Title: "CLUSTER-IP", Width: 14},
			{Title: "PORTS", Width: 20},
			{Title: "AGE", Width: 6},
		}
	case tabNamespaces:
		return []table.Column{
			{Title: "NAME", Width: 30},
			{Title: "STATUS", Width: 14},
			{Title: "AGE", Width: 6},
		}
	case tabNodes:
		return []table.Column{
			{Title: "NAME", Width: 28},
			{Title: "STATUS", Width: 12},
			{Title: "ROLES", Width: 18},
			{Title: "VERSION", Width: 12},
			{Title: "AGE", Width: 6},
		}
	case tabCluster:
		// La pestaña clúster usa vista propia, no tabla.
		return []table.Column{{Title: "", Width: 10}}
	}
	return nil
}

func tableStyles() table.Styles {
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(accent).
		BorderBottom(true).
		Bold(true).
		Foreground(accentSoft)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(accent).
		Bold(true)
	s.Cell = s.Cell.Foreground(fg)
	return s
}

// View se implementa en view.go.
func (m Model) View() string { return m.render() }
