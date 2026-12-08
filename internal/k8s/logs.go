package k8s

import (
	"bufio"
	"context"
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// StreamLogs abre el stream de logs de un pod con follow. Cierra lines al
// terminar y envía el error final (nil si fue EOF limpio) por errCh.
func (c *Client) StreamLogs(ctx context.Context, namespace, pod, container string, tailLines int64) (<-chan string, <-chan error) {
	lines := make(chan string, 100)
	errCh := make(chan error, 1)
	go func() {
		defer close(lines)
		opts := &corev1.PodLogOptions{Follow: true, TailLines: &tailLines}
		if container != "" {
			opts.Container = container
		}
		stream, err := c.set.CoreV1().Pods(namespace).GetLogs(pod, opts).Stream(ctx)
		if err != nil {
			errCh <- err
			return
		}
		defer stream.Close()
		sc := bufio.NewScanner(stream)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-ctx.Done():
				errCh <- ctx.Err()
				return
			}
		}
		if err := sc.Err(); err != nil {
			errCh <- err
			return
		}
		errCh <- nil
	}()
	return lines, errCh
}

// DeployPods devuelve los pods de un deployment: corriendo primero,
// más nuevos primero.
func (c *Client) DeployPods(namespace, deploy string) ([]string, error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	d, err := c.set.AppsV1().Deployments(namespace).Get(ctx, deploy, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	sel := metav1.FormatLabelSelector(d.Spec.Selector)
	list, err := c.set.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{LabelSelector: sel})
	if err != nil {
		return nil, err
	}
	sort.Slice(list.Items, func(i, j int) bool {
		ri := list.Items[i].Status.Phase == corev1.PodRunning
		rj := list.Items[j].Status.Phase == corev1.PodRunning
		if ri != rj {
			return ri
		}
		return list.Items[i].CreationTimestamp.After(list.Items[j].CreationTimestamp.Time)
	})
	names := make([]string, 0, len(list.Items))
	for i := range list.Items {
		names = append(names, list.Items[i].Name)
	}
	return names, nil
}
