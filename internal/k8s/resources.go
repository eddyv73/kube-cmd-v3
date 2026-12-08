package k8s

import (
	"fmt"
	"sort"
	"strings"
	"unicode"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetPod devuelve el objeto completo de un pod.
func (c *Client) GetPod(namespace, name string) (*corev1.Pod, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	return c.set.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
}

// GetConfigMapData devuelve las claves de un configmap ordenadas.
func (c *Client) GetConfigMapData(namespace, name string) ([][2]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	cm, err := c.set.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	lines := [][2]string{}
	for k, v := range cm.Data {
		lines = append(lines, [2]string{k, truncVal(v, 400)})
	}
	for k, v := range cm.BinaryData {
		lines = append(lines, [2]string{k, fmt.Sprintf("<binary %d bytes>", len(v))})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i][0] < lines[j][0] })
	if len(lines) == 0 {
		lines = append(lines, [2]string{"(empty)", "no keys"})
	}
	return lines, nil
}

// GetSecretData devuelve las claves de un secret decodificadas y ordenadas.
func (c *Client) GetSecretData(namespace, name string) ([][2]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	s, err := c.set.CoreV1().Secrets(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	lines := [][2]string{}
	for k, v := range s.Data {
		lines = append(lines, [2]string{k, secretVal(v)})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i][0] < lines[j][0] })
	if len(lines) == 0 {
		lines = append(lines, [2]string{"(empty)", "no keys"})
	}
	return lines, nil
}

// secretVal decodifica un valor de secret para mostrarlo.
func secretVal(v []byte) string {
	if !printable(string(v)) {
		return fmt.Sprintf("<binary %d bytes>", len(v))
	}
	return truncVal(string(v), 400)
}

func truncVal(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + fmt.Sprintf("… (%d more bytes)", len(s)-n)
}

func printable(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\t' || r == '\r' {
			continue
		}
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// PodRefs resume las referencias a configmaps y secrets de un pod.
type PodRefs struct {
	ConfigMaps []string
	Secrets    []string
}

// PodReferences lista los configmaps y secrets referenciados por un pod.
func PodReferences(pod *corev1.Pod) PodRefs {
	cms := map[string]bool{}
	secrets := map[string]bool{}
	for _, c := range pod.Spec.Containers {
		for _, e := range c.Env {
			if e.ValueFrom == nil {
				continue
			}
			if e.ValueFrom.ConfigMapKeyRef != nil {
				cms[e.ValueFrom.ConfigMapKeyRef.Name] = true
			}
			if e.ValueFrom.SecretKeyRef != nil {
				secrets[e.ValueFrom.SecretKeyRef.Name] = true
			}
		}
		for _, ef := range c.EnvFrom {
			if ef.ConfigMapRef != nil {
				cms[ef.ConfigMapRef.Name] = true
			}
			if ef.SecretRef != nil {
				secrets[ef.SecretRef.Name] = true
			}
		}
	}
	for _, v := range pod.Spec.Volumes {
		switch {
		case v.ConfigMap != nil:
			cms[v.ConfigMap.Name] = true
		case v.Secret != nil:
			secrets[v.Secret.SecretName] = true
		case v.Projected != nil:
			for _, src := range v.Projected.Sources {
				if src.ConfigMap != nil {
					cms[src.ConfigMap.Name] = true
				}
				if src.Secret != nil {
					secrets[src.Secret.Name] = true
				}
			}
		}
	}
	return PodRefs{ConfigMaps: sortedKeys(cms), Secrets: sortedKeys(secrets)}
}

func sortedKeys(m map[string]bool) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// PodRestarts suma los reinicios de los contenedores de un pod.
func PodRestarts(pod *corev1.Pod) int {
	n := 0
	for _, cs := range pod.Status.ContainerStatuses {
		n += int(cs.RestartCount)
	}
	return n
}

// PodSummaryLine resume un pod en una línea legible.
func PodSummaryLine(pod *corev1.Pod) string {
	parts := []string{}
	for _, c := range pod.Spec.Containers {
		parts = append(parts, c.Name)
	}
	return strings.Join(parts, ", ")
}
