package k8s

import (
	"fmt"
	"sort"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// NetDeploy resume un deployment con sus pods.
type NetDeploy struct {
	Name  string
	Ready int32
	Want  int32
	Pods  []string
}

// NetService es un servicio con sus pods destino.
type NetService struct {
	Name    string
	Kind    string // "LB" o "ClusterIP"
	Ports   []string
	Pods    []string
	HasPods bool
}

// NetPod es un pod destino con IP y estado.
type NetPod struct {
	Name   string
	IP     string
	Status string
}

// NetDoc agrupa la topología de red de un namespace.
type NetDoc struct {
	Deploys  []NetDeploy
	Services []NetService
	Pods     []NetPod
}

// NetForNamespace construye la topología desde objetos tipados (pura).
func NetForNamespace(deployments []appsv1.Deployment, services []corev1.Service, endpoints []corev1.Endpoints, pods []corev1.Pod) NetDoc {
	statusOf := map[string]string{}
	for i := range pods {
		statusOf[pods[i].Name] = string(pods[i].Status.Phase)
	}
	// Pods e IPs por servicio desde endpoints.
	epPods := map[string][]string{}
	epIP := map[string]string{}
	for _, ep := range endpoints {
		seen := map[string]bool{}
		for _, ss := range ep.Subsets {
			for _, addr := range ss.Addresses {
				if addr.TargetRef != nil && addr.TargetRef.Kind == "Pod" && !seen[addr.TargetRef.Name] {
					seen[addr.TargetRef.Name] = true
					epPods[ep.Name] = append(epPods[ep.Name], addr.TargetRef.Name)
					epIP[addr.TargetRef.Name] = addr.IP
				}
			}
		}
		sort.Strings(epPods[ep.Name])
	}

	doc := NetDoc{}
	for _, card := range MatchPods(deployments, pods) {
		pods := []string{}
		for _, p := range card.Pods {
			pods = append(pods, p.Name)
		}
		doc.Deploys = append(doc.Deploys, NetDeploy{
			Name: card.Name, Ready: card.Ready, Want: card.Desired, Pods: pods,
		})
	}
	sort.Slice(doc.Deploys, func(i, j int) bool { return doc.Deploys[i].Name < doc.Deploys[j].Name })

	for _, svc := range services {
		kind := "ClusterIP"
		if svc.Spec.Type == corev1.ServiceTypeLoadBalancer {
			kind = "LB"
		}
		ports := []string{}
		for _, p := range svc.Spec.Ports {
			if p.NodePort != 0 && svc.Spec.Type == corev1.ServiceTypeLoadBalancer {
				ports = append(ports, fmt.Sprintf("%d:%d", p.Port, p.NodePort))
			} else {
				ports = append(ports, itoa(int(p.Port)))
			}
		}
		pl := epPods[svc.Name]
		doc.Services = append(doc.Services, NetService{
			Name: svc.Name, Kind: kind, Ports: ports,
			Pods: pl, HasPods: len(pl) > 0,
		})
	}
	sort.Slice(doc.Services, func(i, j int) bool { return doc.Services[i].Name < doc.Services[j].Name })

	seenPods := map[string]bool{}
	for _, pl := range epPods {
		for _, name := range pl {
			seenPods[name] = true
		}
	}
	for name := range seenPods {
		st := statusOf[name]
		if st == "" {
			st = "Unknown"
		}
		doc.Pods = append(doc.Pods, NetPod{Name: name, IP: epIP[name], Status: st})
	}
	sort.Slice(doc.Pods, func(i, j int) bool { return doc.Pods[i].Name < doc.Pods[j].Name })
	return doc
}

// NetDataFor trae los objetos y construye la red del namespace.
func (c *Client) NetDataFor(namespace string) (NetDoc, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	dl, err := c.set.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return NetDoc{}, err
	}
	sl, err := c.set.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return NetDoc{}, err
	}
	el, err := c.set.CoreV1().Endpoints(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return NetDoc{}, err
	}
	pl, err := c.set.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return NetDoc{}, err
	}
	return NetForNamespace(dl.Items, sl.Items, el.Items, pl.Items), nil
}

// SplitLB separa servicios LoadBalancer del resto (orden estable).
func SplitLB(doc NetDoc) (lb, rest []NetService) {
	for _, s := range doc.Services {
		if s.Kind == "LB" {
			lb = append(lb, s)
		} else {
			rest = append(rest, s)
		}
	}
	return lb, rest
}

// SvcIndex devuelve el índice de un servicio en el documento (-1 si no está).
func SvcIndex(doc NetDoc, name string) int {
	for i, s := range doc.Services {
		if s.Name == name {
			return i
		}
	}
	return -1
}

// NetSvcPods devuelve los pods (con IP y estado) de un servicio.
func NetSvcPods(doc NetDoc, svc string) []NetPod {
	var names []string
	for _, s := range doc.Services {
		if s.Name == svc {
			names = s.Pods
			break
		}
	}
	byName := map[string]NetPod{}
	for _, p := range doc.Pods {
		byName[p.Name] = p
	}
	out := []NetPod{}
	for _, n := range names {
		if p, ok := byName[n]; ok {
			out = append(out, p)
		} else {
			out = append(out, NetPod{Name: n, Status: "Unknown"})
		}
	}
	return out
}

// NetDeploySvcs devuelve los servicios que enrutan pods de un deployment.
func NetDeploySvcs(doc NetDoc, deploy string) []string {
	var pods []string
	for _, d := range doc.Deploys {
		if d.Name == deploy {
			pods = d.Pods
			break
		}
	}
	inDeploy := map[string]bool{}
	for _, p := range pods {
		inDeploy[p] = true
	}
	out := []string{}
	for _, s := range doc.Services {
		for _, p := range s.Pods {
			if inDeploy[p] {
				out = append(out, s.Name)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}
