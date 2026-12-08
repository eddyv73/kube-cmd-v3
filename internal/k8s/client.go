package k8s

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Kinds de recursos soportados por la interfaz.
const (
	KindPods        = "pods"
	KindDeployments = "deployments"
	KindServices    = "services"
	KindNamespaces  = "namespaces"
	KindNodes       = "nodes"
)

// Client envuelve el clientset de Kubernetes con metadatos de conexión.
type Client struct {
	set         kubernetes.Interface
	cfg         *rest.Config
	ContextName string
	Server      string
}

// NewClient crea un cliente usando kubeconfig (o configuración in-cluster).
// Falla rápido si el clúster no es alcanzable.
func NewClient() (*Client, error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	overrides := &clientcmd.ConfigOverrides{}
	cfgLoader := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides)

	raw, err := cfgLoader.RawConfig()
	if err != nil {
		return nil, fmt.Errorf("could not read kubeconfig: %w", err)
	}
	ctxName := raw.CurrentContext
	if ctxName == "" {
		ctxName = "in-cluster"
	}

	restCfg, err := cfgLoader.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("could not build config: %w", err)
	}
	restCfg.Timeout = 6 * time.Second

	set, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, fmt.Errorf("could not create client: %w", err)
	}

	// Verificación rápida de conectividad.
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if _, err := set.Discovery().ServerVersion(); err != nil {
		_ = ctx // la llamada usa el timeout de restCfg
		return nil, fmt.Errorf("could not reach cluster (%s): %w", restCfg.Host, err)
	}

	return &Client{set: set, cfg: restCfg, ContextName: ctxName, Server: restCfg.Host}, nil
}

func ctxWithTimeout() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}

// ListPods devuelve filas [nombre, namespace, ready, estado, restarts, edad, ip, nodo].
func (c *Client) ListPods(namespace string) ([][]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	list, err := c.set.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	sort.Slice(list.Items, func(i, j int) bool {
		if list.Items[i].Namespace == list.Items[j].Namespace {
			return list.Items[i].Name < list.Items[j].Name
		}
		return list.Items[i].Namespace < list.Items[j].Namespace
	})
	rows := make([][]string, 0, len(list.Items))
	for i := range list.Items {
		p := &list.Items[i]
		ready, total := 0, len(p.Status.ContainerStatuses)
		restarts := 0
		for _, cs := range p.Status.ContainerStatuses {
			if cs.Ready {
				ready++
			}
			restarts += int(cs.RestartCount)
		}
		rows = append(rows, []string{
			p.Name,
			p.Namespace,
			fmt.Sprintf("%d/%d", ready, total),
			podStatus(p),
			fmt.Sprintf("%d", restarts),
			age(p.CreationTimestamp.Time),
			p.Status.PodIP,
			p.Spec.NodeName,
		})
	}
	return rows, nil
}

// ListDeployments devuelve filas [nombre, namespace, ready, up-to-date, available, edad].
func (c *Client) ListDeployments(namespace string) ([][]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	list, err := c.set.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	sort.Slice(list.Items, func(i, j int) bool {
		if list.Items[i].Namespace == list.Items[j].Namespace {
			return list.Items[i].Name < list.Items[j].Name
		}
		return list.Items[i].Namespace < list.Items[j].Namespace
	})
	rows := make([][]string, 0, len(list.Items))
	for i := range list.Items {
		d := &list.Items[i]
		rows = append(rows, []string{
			d.Name,
			d.Namespace,
			fmt.Sprintf("%d/%d", d.Status.ReadyReplicas, d.Status.Replicas),
			fmt.Sprintf("%d", d.Status.UpdatedReplicas),
			fmt.Sprintf("%d", d.Status.AvailableReplicas),
			age(d.CreationTimestamp.Time),
		})
	}
	return rows, nil
}

// ListServices devuelve filas [nombre, namespace, tipo, cluster-ip, puertos, edad].
func (c *Client) ListServices(namespace string) ([][]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	list, err := c.set.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	sort.Slice(list.Items, func(i, j int) bool {
		if list.Items[i].Namespace == list.Items[j].Namespace {
			return list.Items[i].Name < list.Items[j].Name
		}
		return list.Items[i].Namespace < list.Items[j].Namespace
	})
	rows := make([][]string, 0, len(list.Items))
	for i := range list.Items {
		s := &list.Items[i]
		ports := make([]string, 0, len(s.Spec.Ports))
		for _, p := range s.Spec.Ports {
			if p.NodePort != 0 {
				ports = append(ports, fmt.Sprintf("%d:%d/%s", p.Port, p.NodePort, p.Protocol))
			} else {
				ports = append(ports, fmt.Sprintf("%d/%s", p.Port, p.Protocol))
			}
		}
		rows = append(rows, []string{
			s.Name,
			s.Namespace,
			string(s.Spec.Type),
			s.Spec.ClusterIP,
			strings.Join(ports, ","),
			age(s.CreationTimestamp.Time),
		})
	}
	return rows, nil
}

// ListNamespaces devuelve filas [nombre, estado, edad].
func (c *Client) ListNamespaces() ([][]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	list, err := c.set.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	sort.Slice(list.Items, func(i, j int) bool { return list.Items[i].Name < list.Items[j].Name })
	rows := make([][]string, 0, len(list.Items))
	for i := range list.Items {
		ns := &list.Items[i]
		rows = append(rows, []string{ns.Name, string(ns.Status.Phase), age(ns.CreationTimestamp.Time)})
	}
	return rows, nil
}

// NamespaceNames devuelve solo los nombres, para el selector de namespace.
func (c *Client) NamespaceNames() ([]string, error) {
	rows, err := c.ListNamespaces()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(rows))
	for _, r := range rows {
		names = append(names, r[0])
	}
	return names, nil
}

// ListNodes devuelve filas [nombre, estado, roles, versión, edad].
func (c *Client) ListNodes() ([][]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	list, err := c.set.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	sort.Slice(list.Items, func(i, j int) bool { return list.Items[i].Name < list.Items[j].Name })
	rows := make([][]string, 0, len(list.Items))
	for i := range list.Items {
		n := &list.Items[i]
		status := "NotReady"
		for _, cond := range n.Status.Conditions {
			if cond.Type == corev1.NodeReady {
				if cond.Status == corev1.ConditionTrue {
					status = "Ready"
				}
				break
			}
		}
		roles := []string{}
		for k := range n.Labels {
			if strings.HasPrefix(k, "node-role.kubernetes.io/") {
				roles = append(roles, strings.TrimPrefix(k, "node-role.kubernetes.io/"))
			}
		}
		if len(roles) == 0 {
			roles = append(roles, "<none>")
		}
		sort.Strings(roles)
		rows = append(rows, []string{
			n.Name, status, strings.Join(roles, ","),
			n.Status.NodeInfo.KubeletVersion, age(n.CreationTimestamp.Time),
		})
	}
	return rows, nil
}

func podStatus(p *corev1.Pod) string {
	if p.DeletionTimestamp != nil {
		return "Terminating"
	}
	for _, cs := range p.Status.ContainerStatuses {
		if cs.State.Waiting != nil && cs.State.Waiting.Reason != "" {
			return cs.State.Waiting.Reason
		}
		if cs.State.Terminated != nil && cs.State.Terminated.Reason != "" {
			return cs.State.Terminated.Reason
		}
	}
	return string(p.Status.Phase)
}

func age(t time.Time) string {
	d := time.Since(t)
	if d < 0 {
		d = 0
	}
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}
