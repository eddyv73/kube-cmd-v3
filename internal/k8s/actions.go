package k8s

import (
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// PodOwnerChain devuelve el controlador raíz (kind, nombre) de un pod,
// siguiendo ReplicaSet → Deployment. Sin dueño devuelve ("", "").
func (c *Client) PodOwnerChain(namespace, pod string) (kind, name string, err error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	p, err := c.set.CoreV1().Pods(namespace).Get(ctx, pod, metav1.GetOptions{})
	if err != nil {
		return "", "", err
	}
	for _, o := range p.OwnerReferences {
		if o.Controller == nil || !*o.Controller {
			continue
		}
		if o.Kind == "ReplicaSet" {
			rs, err := c.set.AppsV1().ReplicaSets(namespace).Get(ctx, o.Name, metav1.GetOptions{})
			if err == nil {
				for _, ro := range rs.OwnerReferences {
					if ro.Controller != nil && *ro.Controller && ro.Kind == "Deployment" {
						return "Deployment", ro.Name, nil
					}
				}
			}
			return "ReplicaSet", o.Name, nil
		}
		return o.Kind, o.Name, nil
	}
	return "", "", nil
}

// RestartPod elimina un pod para que su controlador lo recree.
func (c *Client) RestartPod(namespace, pod string) error {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	return c.set.CoreV1().Pods(namespace).Delete(ctx, pod, metav1.DeleteOptions{})
}

// RolloutRestart reinicia un deployment (anotación restartedAt).
func (c *Client) RolloutRestart(namespace, deploy string) error {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	patch := fmt.Sprintf(`{"spec":{"template":{"metadata":{"annotations":{"kubectl.kubernetes.io/restartedAt":%q}}}}}`, time.Now().UTC().Format(time.RFC3339))
	_, err := c.set.AppsV1().Deployments(namespace).Patch(ctx, deploy, types.StrategicMergePatchType, []byte(patch), metav1.PatchOptions{})
	return err
}

// DeleteDeployment elimina un deployment.
func (c *Client) DeleteDeployment(namespace, deploy string) error {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	return c.set.AppsV1().Deployments(namespace).Delete(ctx, deploy, metav1.DeleteOptions{})
}

// ScaleDeployment fija el número de réplicas de un deployment.
func (c *Client) ScaleDeployment(namespace, deploy string, replicas int32) error {
	if replicas < 0 {
		replicas = 0
	}
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	patch := fmt.Sprintf(`{"spec":{"replicas":%d}}`, replicas)
	_, err := c.set.AppsV1().Deployments(namespace).Patch(ctx, deploy, types.MergePatchType, []byte(patch), metav1.PatchOptions{})
	return err
}

// DeploySpec devuelve las réplicas deseadas y los pares contenedor/imagen
// de un deployment. Sin réplicas explícitas asume 1.
func (c *Client) DeploySpec(namespace, deploy string) (desired int32, names, images []string, err error) {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	d, err := c.set.AppsV1().Deployments(namespace).Get(ctx, deploy, metav1.GetOptions{})
	if err != nil {
		return 0, nil, nil, err
	}
	desired = int32(1)
	if d.Spec.Replicas != nil {
		desired = *d.Spec.Replicas
	}
	for _, ctr := range d.Spec.Template.Spec.Containers {
		names = append(names, ctr.Name)
		images = append(images, ctr.Image)
	}
	return desired, names, images, nil
}

// SetImage cambia la imagen de un contenedor del deployment.
// Dispara un rollout. Falla si el contenedor no existe.
func (c *Client) SetImage(namespace, deploy, container, image string) error {
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	d, err := c.set.AppsV1().Deployments(namespace).Get(ctx, deploy, metav1.GetOptions{})
	if err != nil {
		return err
	}
	found := false
	for _, ctr := range d.Spec.Template.Spec.Containers {
		if ctr.Name == container {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("deployment %s/%s has no container %q", namespace, deploy, container)
	}
	patch := fmt.Sprintf(`{"spec":{"template":{"spec":{"containers":[{"name":%q,"image":%q}]}}}}`, container, image)
	_, err = c.set.AppsV1().Deployments(namespace).Patch(ctx, deploy, types.StrategicMergePatchType, []byte(patch), metav1.PatchOptions{})
	return err
}
