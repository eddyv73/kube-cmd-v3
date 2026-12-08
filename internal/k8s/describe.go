package k8s

import (
	"fmt"
	"sort"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DescSection agrupa líneas de un describe por sección.
type DescSection struct {
	Title string
	Lines [][2]string
}

// EventBrief resume un evento de Kubernetes.
type EventBrief struct {
	Type   string
	Reason string
	Msg    string
	Count  int
	Age    string
}

// objEvents lista los eventos de un objeto (recientes primero, máx limit).
func (c *Client) objEvents(namespace, kind, name string, limit int) ([]EventBrief, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	sel := fmt.Sprintf("involvedObject.kind=%s,involvedObject.name=%s", kind, name)
	list, err := c.set.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{FieldSelector: sel})
	if err != nil {
		return nil, err
	}
	sort.Slice(list.Items, func(i, j int) bool {
		return list.Items[i].LastTimestamp.After(list.Items[j].LastTimestamp.Time)
	})
	out := []EventBrief{}
	for i := range list.Items {
		if len(out) >= limit {
			break
		}
		e := &list.Items[i]
		ageStr := "—"
		if !e.LastTimestamp.IsZero() {
			ageStr = age(e.LastTimestamp.Time)
		}
		out = append(out, EventBrief{
			Type: e.Type, Reason: e.Reason, Msg: e.Message,
			Count: int(e.Count), Age: ageStr,
		})
	}
	return out, nil
}

// PodEvents devuelve los últimos eventos de un pod.
func (c *Client) PodEvents(namespace, name string) ([]EventBrief, error) {
	return c.objEvents(namespace, "Pod", name, 8)
}

// eventLines convierte eventos en líneas clave/valor.
func eventLines(events []EventBrief) [][2]string {
	if len(events) == 0 {
		return [][2]string{{"(no events)", "—"}}
	}
	lines := [][2]string{}
	for _, e := range events {
		key := e.Reason
		if e.Type == "Warning" {
			key = "⚠ " + key
		}
		val := e.Msg
		if e.Count > 1 {
			val += fmt.Sprintf(" (×%d)", e.Count)
		}
		val += " · " + e.Age
		lines = append(lines, [2]string{key, val})
	}
	return lines
}

func joinMap(m map[string]string) string {
	if len(m) == 0 {
		return "<ninguno>"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		v := m[k]
		if len(v) > 60 {
			v = v[:57] + "..."
		}
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, ", ")
}

// DescribeFull devuelve un describe por secciones estilo kubectl.
func (c *Client) DescribeFull(kind, namespace, name string) (string, []DescSection, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	switch kind {
	case KindPods:
		p, err := c.set.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return "", nil, err
		}
		ctrs := [][2]string{}
		for _, ctr := range p.Spec.Containers {
			ctrs = append(ctrs, [2]string{ctr.Name, ctr.Image})
		}
		events, _ := c.objEvents(namespace, "Pod", name, 8)
		return "⬢ Pod · " + name, []DescSection{
			{"SUMMARY", [][2]string{
				{"Name", p.Name},
				{"Namespace", p.Namespace},
				{"Status", podStatus(p)},
				{"Node", p.Spec.NodeName},
				{"IP", p.Status.PodIP},
				{"Restarts", fmt.Sprintf("%d", PodRestarts(p))},
				{"Age", age(p.CreationTimestamp.Time)},
			}},
			{"CONTAINERS", ctrs},
			{"EVENTS", eventLines(events)},
		}, nil

	case KindDeployments:
		d, err := c.set.AppsV1().Deployments(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return "", nil, err
		}
		desired := int32(0)
		if d.Spec.Replicas != nil {
			desired = *d.Spec.Replicas
		}
		ctrs := [][2]string{}
		for _, ctr := range d.Spec.Template.Spec.Containers {
			ctrs = append(ctrs, [2]string{ctr.Name, ctr.Image})
		}
		conds := [][2]string{}
		for _, cd := range d.Status.Conditions {
			val := string(cd.Status)
			if cd.Reason != "" {
				val += " · " + cd.Reason
			}
			conds = append(conds, [2]string{string(cd.Type), val})
		}
		if len(conds) == 0 {
			conds = append(conds, [2]string{"(no conditions)", "—"})
		}
		events, _ := c.objEvents(namespace, "Deployment", name, 8)
		return "▲ Deployment · " + name, []DescSection{
			{"SUMMARY", [][2]string{
				{"Name", d.Name},
				{"Namespace", d.Namespace},
				{"Replicas", fmt.Sprintf("%d desired / %d ready / %d available", desired, d.Status.ReadyReplicas, d.Status.AvailableReplicas)},
				{"Strategy", string(d.Spec.Strategy.Type)},
				{"Selector", metav1.FormatLabelSelector(d.Spec.Selector)},
				{"Age", age(d.CreationTimestamp.Time)},
			}},
			{"TEMPLATE", ctrs},
			{"CONDITIONS", conds},
			{"EVENTS", eventLines(events)},
		}, nil

	case KindServices:
		s, err := c.set.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return "", nil, err
		}
		ports := []string{}
		for _, p := range s.Spec.Ports {
			ports = append(ports, fmt.Sprintf("%d→%s/%s", p.Port, p.TargetPort.String(), p.Protocol))
		}
		eps := [][2]string{}
		if el, err := c.set.CoreV1().Endpoints(namespace).Get(ctx, name, metav1.GetOptions{}); err == nil {
			for _, ss := range el.Subsets {
				addrs := []string{}
				for _, a := range ss.Addresses {
					addrs = append(addrs, a.IP)
				}
				for _, p := range ss.Ports {
					eps = append(eps, [2]string{fmt.Sprintf("%s/%s", p.Name, p.Protocol), strings.Join(addrs, ", ") + ":" + fmt.Sprintf("%d", p.Port)})
				}
			}
		}
		if len(eps) == 0 {
			eps = append(eps, [2]string{"(no endpoints)", "—"})
		}
		events, _ := c.objEvents(namespace, "Service", name, 8)
		return "● Service · " + name, []DescSection{
			{"SUMMARY", [][2]string{
				{"Name", s.Name},
				{"Namespace", s.Namespace},
				{"Type", string(s.Spec.Type)},
				{"Cluster IP", s.Spec.ClusterIP},
				{"Ports", strings.Join(ports, ", ")},
				{"Selector", joinMap(s.Spec.Selector)},
				{"Age", age(s.CreationTimestamp.Time)},
			}},
			{"ENDPOINTS", eps},
			{"EVENTS", eventLines(events)},
		}, nil

	case KindNamespaces:
		ns, err := c.set.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return "", nil, err
		}
		quotas := [][2]string{}
		if ql, err := c.set.CoreV1().ResourceQuotas(name).List(ctx, metav1.ListOptions{}); err == nil {
			for _, q := range ql.Items {
				hard := []string{}
				for res, qty := range q.Spec.Hard {
					hard = append(hard, string(res)+"="+qty.String())
				}
				sort.Strings(hard)
				quotas = append(quotas, [2]string{q.Name, strings.Join(hard, ", ")})
			}
		}
		if len(quotas) == 0 {
			quotas = append(quotas, [2]string{"(no quotas)", "—"})
		}
		limits := [][2]string{}
		if ll, err := c.set.CoreV1().LimitRanges(name).List(ctx, metav1.ListOptions{}); err == nil {
			for _, l := range ll.Items {
				limits = append(limits, [2]string{l.Name, fmt.Sprintf("%d reglas", len(l.Spec.Limits))})
			}
		}
		if len(limits) == 0 {
			limits = append(limits, [2]string{"(no limits)", "—"})
		}
		return "▤ Namespace · " + name, []DescSection{
			{"SUMMARY", [][2]string{
				{"Name", ns.Name},
				{"Status", string(ns.Status.Phase)},
				{"Labels", joinMap(ns.Labels)},
				{"Age", age(ns.CreationTimestamp.Time)},
			}},
			{"QUOTAS", quotas},
			{"LIMITS", limits},
		}, nil

	case KindNodes:
		n, err := c.set.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return "", nil, err
		}
		info := n.Status.NodeInfo
		capLines := resourceLines(n, false)
		allocLines := resourceLines(n, true)
		conds := [][2]string{}
		for _, cd := range n.Status.Conditions {
			val := string(cd.Status)
			if cd.Reason != "" {
				val += " · " + cd.Reason
			}
			conds = append(conds, [2]string{string(cd.Type), val})
		}
		taints := [][2]string{}
		for _, t := range n.Spec.Taints {
			taints = append(taints, [2]string{t.Key, t.Value + " · " + string(t.Effect)})
		}
		if len(taints) == 0 {
			taints = append(taints, [2]string{"(no taints)", "—"})
		}
		return "■ Node · " + name, []DescSection{
			{"SUMMARY", [][2]string{
				{"Name", n.Name},
				{"Roles", nodeRoles(n)},
				{"Kubelet", info.KubeletVersion},
				{"OS", info.OperatingSystem + " / " + info.Architecture},
				{"Kernel", info.KernelVersion},
				{"Runtime", info.ContainerRuntimeVersion},
				{"Age", age(n.CreationTimestamp.Time)},
			}},
			{"CAPACITY", capLines},
			{"ALLOCATABLE", allocLines},
			{"CONDITIONS", conds},
			{"TAINTS", taints},
		}, nil
	}
	return "", nil, fmt.Errorf("unknown kind: %s", kind)
}
