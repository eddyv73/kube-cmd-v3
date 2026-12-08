package k8s

import (
	"sort"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DeployPod resume un pod dentro de un deployment.
type DeployPod struct {
	Name     string
	Status   string
	Ready    string
	Restarts int
	Age      string
	IP       string
	Node     string
}

// DeployCard agrega un deployment con sus pods.
type DeployCard struct {
	Name       string
	Desired    int32
	Ready      int32
	Available  int32
	Age        string
	Images     []string
	Containers []string
	Pods       []DeployPod
}

// Issues cuenta los pods del deployment que necesitan atención.
func (d DeployCard) Issues() int {
	n := 0
	for _, p := range d.Pods {
		if p.Status != "Running" && p.Status != "Succeeded" {
			n++
		}
	}
	return n
}

// NamespaceDeploys lista los deployments de un namespace con sus pods.
// Devuelve además cuántos pods quedaron fuera de todo deployment.
func (c *Client) NamespaceDeploys(namespace string) ([]DeployCard, int, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	dl, err := c.set.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, 0, err
	}
	pl, err := c.set.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, 0, err
	}
	return MatchPods(dl.Items, pl.Items), countLoose(dl.Items, pl.Items), nil
}

// MatchPods agrupa pods bajo deployments por matchLabels (función pura).
func MatchPods(deploys []appsv1.Deployment, pods []corev1.Pod) []DeployCard {
	out := make([]DeployCard, 0, len(deploys))
	for i := range deploys {
		d := &deploys[i]
		desired := int32(0)
		if d.Spec.Replicas != nil {
			desired = *d.Spec.Replicas
		}
		images := []string{}
		names := []string{}
		for _, ctr := range d.Spec.Template.Spec.Containers {
			images = append(images, ctr.Image)
			names = append(names, ctr.Name)
		}
		card := DeployCard{
			Name:       d.Name,
			Desired:    desired,
			Ready:      d.Status.ReadyReplicas,
			Available:  d.Status.AvailableReplicas,
			Age:        age(d.CreationTimestamp.Time),
			Images:     images,
			Containers: names,
		}
		for j := range pods {
			if matchLabels(d.Spec.Selector.MatchLabels, pods[j].Labels) {
				card.Pods = append(card.Pods, toDeployPod(&pods[j]))
			}
		}
		sort.Slice(card.Pods, func(a, b int) bool { return card.Pods[a].Name < card.Pods[b].Name })
		out = append(out, card)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// countLoose cuenta pods que ningún deployment reclama.
func countLoose(deploys []appsv1.Deployment, pods []corev1.Pod) int {
	n := 0
	for i := range pods {
		claimed := false
		for j := range deploys {
			if matchLabels(deploys[j].Spec.Selector.MatchLabels, pods[i].Labels) {
				claimed = true
				break
			}
		}
		if !claimed {
			n++
		}
	}
	return n
}

func matchLabels(selector, labels map[string]string) bool {
	if len(selector) == 0 {
		return false
	}
	for k, v := range selector {
		if labels[k] != v {
			return false
		}
	}
	return true
}

func toDeployPod(p *corev1.Pod) DeployPod {
	ready, total := 0, len(p.Status.ContainerStatuses)
	restarts := 0
	for _, cs := range p.Status.ContainerStatuses {
		if cs.Ready {
			ready++
		}
		restarts += int(cs.RestartCount)
	}
	return DeployPod{
		Name:     p.Name,
		Status:   podStatus(p),
		Ready:    itoa(ready) + "/" + itoa(total),
		Restarts: restarts,
		Age:      age(p.CreationTimestamp.Time),
		IP:       p.Status.PodIP,
		Node:     p.Spec.NodeName,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		return "-" + string(digits)
	}
	return string(digits)
}
