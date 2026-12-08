package k8s

import (
	"sort"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv "k8s.io/metrics/pkg/client/clientset/versioned"
)

// ContainerUse es el uso de un contenedor con % propio.
type ContainerUse struct {
	Name   string
	CPU    int64
	Mem    int64
	CPUPct float64 // -1 si se desconoce
	MemPct float64
	ReqCPU int64
	LimCPU int64
	ReqMem int64
	LimMem int64
}

// PodUse es el uso y red de un pod. CPUPct/MemPct valen -1 si se desconocen.
type PodUse struct {
	CPU        int64 // milicores
	Mem        int64 // bytes
	CPUPct     float64
	MemPct     float64
	Basis      string // "lim", "req" o ""
	ReqCPU     int64
	LimCPU     int64
	ReqMem     int64
	LimMem     int64
	Ports      []string
	Services   []string
	Containers []ContainerUse
}

// podSample es una muestra de uso cruda.
type podSample struct{ cpu, mem int64 }

// PodUsage trae uso y red por pod, indexado por "namespace/nombre".
func (c *Client) PodUsage() (map[string]PodUse, bool) {
	if c.cfg == nil {
		return nil, false
	}
	ctx, cancel := ctxWithTimeout()
	defer cancel()
	pl, err := c.set.CoreV1().Pods("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, false
	}
	mc, err := metricsv.NewForConfig(c.cfg)
	if err != nil {
		return nil, false
	}
	ml, err := mc.MetricsV1beta1().PodMetricses("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, false
	}
	samples := map[string]podSample{}
	ctrSamples := map[string]map[string]podSample{}
	for _, m := range ml.Items {
		var cpu, mem int64
		per := map[string]podSample{}
		for _, ctr := range m.Containers {
			c := ctr.Usage.Cpu().MilliValue()
			mm := ctr.Usage.Memory().Value()
			cpu += c
			mem += mm
			per[ctr.Name] = podSample{c, mm}
		}
		samples[m.Namespace+"/"+m.Name] = podSample{cpu, mem}
		ctrSamples[m.Namespace+"/"+m.Name] = per
	}
	sl, err := c.set.CoreV1().Services("").List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, false
	}
	return buildPodUse(pl.Items, samples, ctrSamples, sl.Items), true
}

// buildPodUse combina pods, muestras y servicios (función pura).
func buildPodUse(pods []corev1.Pod, samples map[string]podSample, ctrSamples map[string]map[string]podSample, services []corev1.Service) map[string]PodUse {
	out := map[string]PodUse{}
	for i := range pods {
		p := &pods[i]
		ports := []string{}
		seen := map[string]bool{}
		for _, ctr := range p.Spec.Containers {
			for _, cp := range ctr.Ports {
				v := itoa(int(cp.ContainerPort))
				if !seen[v] {
					seen[v] = true
					ports = append(ports, v)
				}
			}
		}
		sort.Strings(ports)
		svcs := []string{}
		for j := range services {
			s := &services[j]
			if s.Namespace != p.Namespace {
				continue
			}
			if matchLabels(s.Spec.Selector, p.Labels) {
				svcs = append(svcs, s.Name)
			}
		}
		sort.Strings(svcs)
		key := p.Namespace + "/" + p.Name
		u := PodUse{CPUPct: -1, MemPct: -1, Ports: ports, Services: svcs}
		if s, ok := samples[key]; ok {
			u = podUseFor(p, s, ctrSamples[key])
			u.Ports, u.Services = ports, svcs
		}
		out[key] = u
	}
	return out
}

// pctOf calcula % contra limits (o requests). Base "" si no hay.
func pctOf(usage, lim, req int64) (float64, string) {
	switch {
	case lim > 0:
		return float64(usage) / float64(lim), "lim"
	case req > 0:
		return float64(usage) / float64(req), "req"
	}
	return -1, ""
}

// podUseFor calcula el % de un pod y sus contenedores vs limits (o requests).
func podUseFor(pod *corev1.Pod, total podSample, ctrSamples map[string]podSample) PodUse {
	var limC, limM, reqC, reqM int64
	u := PodUse{CPU: total.cpu, Mem: total.mem, CPUPct: -1, MemPct: -1}
	for _, c := range pod.Spec.Containers {
		var lc, lm, rc, rq int64
		if q, ok := c.Resources.Limits[corev1.ResourceCPU]; ok {
			lc = q.MilliValue()
		}
		if q, ok := c.Resources.Limits[corev1.ResourceMemory]; ok {
			lm = q.Value()
		}
		if q, ok := c.Resources.Requests[corev1.ResourceCPU]; ok {
			rc = q.MilliValue()
		}
		if q, ok := c.Resources.Requests[corev1.ResourceMemory]; ok {
			rq = q.Value()
		}
		limC += lc
		limM += lm
		reqC += rc
		reqM += rq
		cu := ContainerUse{Name: c.Name, CPUPct: -1, MemPct: -1,
			ReqCPU: rc, LimCPU: lc, ReqMem: rq, LimMem: lm}
		if s, ok := ctrSamples[c.Name]; ok {
			cu.CPU, cu.Mem = s.cpu, s.mem
			cu.CPUPct, _ = pctOf(s.cpu, lc, rc)
			cu.MemPct, _ = pctOf(s.mem, lm, rq)
		}
		u.Containers = append(u.Containers, cu)
	}
	u.CPUPct, u.Basis = pctOf(total.cpu, limC, reqC)
	u.MemPct, _ = pctOf(total.mem, limM, reqM)
	if u.Basis == "" {
		_, u.Basis = pctOf(total.mem, limM, reqM)
	}
	u.ReqCPU, u.LimCPU, u.ReqMem, u.LimMem = reqC, limC, reqM, limM
	return u
}
