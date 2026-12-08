package k8s

import (
	"sort"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// FlowPod es un pod destino del flujo.
type FlowPod struct {
	Name   string
	Status string
	Ready  string
}

// FlowDeploy es el deployment medio del flujo.
type FlowDeploy struct {
	Name  string
	Ready int32
	Want  int32
	Pods  []FlowPod
}

// FlowClusterIP es un servicio ClusterIP con sus endpoints.
type FlowClusterIP struct {
	Name      string
	Ports     []string
	Endpoints []string // IPs
}

// FlowLink es un servicio LoadBalancer con sus destinos.
type FlowLink struct {
	Name      string
	Deploy    string
	Ports     []string
	Endpoints []string // nombres de pod
	TotalPods int
}

// FlowDoc agrupa la topología del flujo por namespace.
type FlowDoc struct {
	ClusterIPs []FlowClusterIP
	Links      []FlowLink
	Deploys    []FlowDeploy
}

// FlowForNamespace construye la topología desde objetos tipados (pura).
func FlowForNamespace(services []corev1.Service, endpoints []corev1.Endpoints, deployments []appsv1.Deployment, pods []corev1.Pod) FlowDoc {
	// Endpoints: IPs únicas y pods referenciados por servicio.
	epIPs := map[string][]string{}
	epPods := map[string][]string{}
	for _, ep := range endpoints {
		ips := map[string]bool{}
		podSet := map[string]bool{}
		for _, ss := range ep.Subsets {
			for _, addr := range ss.Addresses {
				ips[addr.IP] = true
				if addr.TargetRef != nil && addr.TargetRef.Kind == "Pod" {
					podSet[addr.TargetRef.Name] = true
				}
			}
		}
		lst := []string{}
		for ip := range ips {
			lst = append(lst, ip)
		}
		sort.Strings(lst)
		epIPs[ep.Name] = lst
		names := []string{}
		for name := range podSet {
			names = append(names, name)
		}
		sort.Strings(names)
		epPods[ep.Name] = names
	}

	// Deployments y mapa pod -> deployment.
	podDeploy := map[string]string{}
	doc := FlowDoc{}
	for _, card := range MatchPods(deployments, pods) {
		var ready int32
		for _, p := range card.Pods {
			if p.Status == "Running" {
				ready++
			}
		}
		fd := FlowDeploy{Name: card.Name, Ready: ready, Want: card.Desired}
		for _, p := range card.Pods {
			fd.Pods = append(fd.Pods, FlowPod{Name: p.Name, Status: p.Status, Ready: p.Ready})
			podDeploy[p.Name] = card.Name
		}
		doc.Deploys = append(doc.Deploys, fd)
	}
	sort.Slice(doc.Deploys, func(i, j int) bool { return doc.Deploys[i].Name < doc.Deploys[j].Name })

	for _, svc := range services {
		ports := []string{}
		for _, p := range svc.Spec.Ports {
			if p.NodePort != 0 {
				ports = append(ports, itoa(int(p.Port))+":"+itoa(int(p.NodePort))+"/"+string(p.Protocol))
			} else {
				ports = append(ports, itoa(int(p.Port))+"/"+string(p.Protocol))
			}
		}
		if svc.Spec.Type == corev1.ServiceTypeLoadBalancer {
			pl := epPods[svc.Name]
			deploy := ""
			if len(pl) > 0 {
				deploy = podDeploy[pl[0]]
			}
			doc.Links = append(doc.Links, FlowLink{
				Name: svc.Name, Deploy: deploy, Ports: ports,
				Endpoints: pl, TotalPods: len(pl),
			})
		} else {
			doc.ClusterIPs = append(doc.ClusterIPs, FlowClusterIP{
				Name: svc.Name, Ports: ports, Endpoints: epIPs[svc.Name],
			})
		}
	}
	sort.Slice(doc.Links, func(i, j int) bool { return doc.Links[i].Name < doc.Links[j].Name })
	sort.Slice(doc.ClusterIPs, func(i, j int) bool { return doc.ClusterIPs[i].Name < doc.ClusterIPs[j].Name })
	return doc
}

// FlowDataFor trae los objetos y construye el flujo del namespace.
func (c *Client) FlowDataFor(namespace string) (FlowDoc, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	sl, err := c.set.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return FlowDoc{}, err
	}
	el, err := c.set.CoreV1().Endpoints(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return FlowDoc{}, err
	}
	dl, err := c.set.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return FlowDoc{}, err
	}
	pl, err := c.set.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return FlowDoc{}, err
	}
	return FlowForNamespace(sl.Items, el.Items, dl.Items, pl.Items), nil
}
