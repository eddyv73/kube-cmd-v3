package k8s

import (
	"fmt"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv "k8s.io/metrics/pkg/client/clientset/versioned"
)

// NodeStat resume capacidad y uso de un nodo.
// CPUUsage y MemUsage valen -1 cuando no hay metrics-server.
type NodeStat struct {
	Name     string
	Ready    bool
	Roles    string
	Version  string
	Age      string
	CPUCap   int64 // milicores
	CPUAlloc int64
	MemCap   int64 // bytes
	MemAlloc int64
	EphemCap int64 // bytes de almacenamiento efímero
	PodsCap  int64
	PodsUsed int
	Restarts int
	CPUUsage int64
	MemUsage int64
}

// ClusterData agrega el estado del clúster.
type ClusterData struct {
	Version     string
	Nodes       []NodeStat
	Namespaces  int
	PodsTotal   int
	PodsRunning int
	MetricsLive bool
}

// metricUsage es el uso reportado por metrics-server.
type metricUsage struct {
	CPU int64
	Mem int64
}

// ClusterData reúne versión, nodos, pods y métricas (si existen).
func (c *Client) ClusterData() (*ClusterData, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()

	version := ""
	if v, err := c.set.Discovery().ServerVersion(); err == nil {
		version = v.GitVersion
	}

	nodeList, err := c.set.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	podList, err := c.set.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	nsList, err := c.set.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	metrics, live := c.nodeMetrics()

	return BuildClusterData(version, nodeList.Items, podList.Items, metrics, live, len(nsList.Items)), nil
}

// BuildClusterData combina nodos, pods y métricas en el resumen del clúster.
func BuildClusterData(version string, nodes []corev1.Node, pods []corev1.Pod, metrics map[string]metricUsage, live bool, nsCount int) *ClusterData {
	podsPerNode := map[string]int{}
	restartsPerNode := map[string]int{}
	running := 0
	for _, p := range pods {
		if p.Status.Phase == corev1.PodRunning {
			running++
		}
		podsPerNode[p.Spec.NodeName]++
		n := 0
		for _, cs := range p.Status.ContainerStatuses {
			n += int(cs.RestartCount)
		}
		restartsPerNode[p.Spec.NodeName] += n
	}

	out := &ClusterData{
		Version:     version,
		Namespaces:  nsCount,
		PodsTotal:   len(pods),
		PodsRunning: running,
		MetricsLive: live,
	}
	out.Nodes = nodeStatsFromNodes(nodes, podsPerNode, restartsPerNode, metrics)
	return out
}

// nodeMetrics trae el uso por nodo si hay metrics-server.
func (c *Client) nodeMetrics() (map[string]metricUsage, bool) {
	metrics := map[string]metricUsage{}
	if c.cfg == nil {
		return metrics, false
	}
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	mc, err := metricsv.NewForConfig(c.cfg)
	if err != nil {
		return metrics, false
	}
	ml, err := mc.MetricsV1beta1().NodeMetricses().List(ctx, metav1.ListOptions{})
	if err != nil {
		return metrics, false
	}
	for _, m := range ml.Items {
		metrics[m.Name] = metricUsage{
			CPU: m.Usage.Cpu().MilliValue(),
			Mem: m.Usage.Memory().Value(),
		}
	}
	return metrics, true
}

// nodeStatsFromNodes construye estadísticas con conteos precalculados.
func nodeStatsFromNodes(nodes []corev1.Node, podsUsed, restarts map[string]int, metrics map[string]metricUsage) []NodeStat {
	out := []NodeStat{}
	for i := range nodes {
		n := &nodes[i]
		st := NodeStat{
			Name:     n.Name,
			Ready:    nodeReady(n),
			Roles:    nodeRoles(n),
			Version:  n.Status.NodeInfo.KubeletVersion,
			Age:      age(n.CreationTimestamp.Time),
			CPUCap:   n.Status.Capacity.Cpu().MilliValue(),
			CPUAlloc: n.Status.Allocatable.Cpu().MilliValue(),
			MemCap:   n.Status.Capacity.Memory().Value(),
			MemAlloc: n.Status.Allocatable.Memory().Value(),
			PodsCap:  n.Status.Capacity.Pods().Value(),
			PodsUsed: podsUsed[n.Name],
			Restarts: restarts[n.Name],
			CPUUsage: -1,
			MemUsage: -1,
		}
		if q, ok := n.Status.Capacity[corev1.ResourceEphemeralStorage]; ok {
			st.EphemCap = q.Value()
		}
		if u, ok := metrics[n.Name]; ok {
			st.CPUUsage = u.CPU
			st.MemUsage = u.Mem
		}
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// NodesSummary lista nodos con capacidad, uso y conteos derivados de filas.
// Fila de pod: nombre, namespace, ready, estado, restarts, edad, ip, nodo.
func (c *Client) NodesSummary(podsRows [][]string) ([]NodeStat, bool, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	nodeList, err := c.set.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, false, err
	}
	podsUsed := map[string]int{}
	restarts := map[string]int{}
	for _, r := range podsRows {
		if len(r) < 8 || r[7] == "" {
			continue
		}
		podsUsed[r[7]]++
		n := 0
		fmt.Sscanf(r[4], "%d", &n)
		restarts[r[7]] += n
	}
	metrics, live := c.nodeMetrics()
	return nodeStatsFromNodes(nodeList.Items, podsUsed, restarts, metrics), live, nil
}

func nodeReady(n *corev1.Node) bool {
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

// FormatCores formatea milicores como cores ("8", "4.1").
func FormatCores(millicores int64) string {
	cores := float64(millicores) / 1000
	if cores == float64(int64(cores)) {
		return fmt.Sprintf("%d", int64(cores))
	}
	return fmt.Sprintf("%.1f", cores)
}

// FormatMilli formatea milicores compacto ("110m", "1", "1.5").
func FormatMilli(m int64) string {
	if m%1000 == 0 {
		return FormatCores(m)
	}
	return fmt.Sprintf("%dm", m)
}

// FormatBytes formatea bytes como Mi/Gi.
func FormatBytes(b int64) string {
	const gi = 1024 * 1024 * 1024
	const mi = 1024 * 1024
	if b >= gi {
		g := float64(b) / float64(gi)
		if g == float64(int64(g)) {
			return fmt.Sprintf("%dGi", int64(g))
		}
		return fmt.Sprintf("%.1fGi", g)
	}
	return fmt.Sprintf("%dMi", b/mi)
}

// resourceLines devuelve la capacidad o lo asignable de un nodo.
func resourceLines(n *corev1.Node, alloc bool) [][2]string {
	res := n.Status.Capacity
	if alloc {
		res = n.Status.Allocatable
	}
	lines := [][2]string{
		{"CPU", FormatCores(res.Cpu().MilliValue()) + " cores"},
		{"Memory", FormatBytes(res.Memory().Value())},
		{"Pods", fmt.Sprintf("%d", res.Pods().Value())},
	}
	if q, ok := res[corev1.ResourceEphemeralStorage]; ok {
		lines = append(lines, [2]string{"Ephemeral", FormatBytes(q.Value())})
	}
	return lines
}

func nodeRoles(n *corev1.Node) string {
	roles := []string{}
	for k := range n.Labels {
		if strings.HasPrefix(k, "node-role.kubernetes.io/") {
			roles = append(roles, strings.TrimPrefix(k, "node-role.kubernetes.io/"))
		}
	}
	if len(roles) == 0 {
		return "<none>"
	}
	sort.Strings(roles)
	return strings.Join(roles, ",")
}
