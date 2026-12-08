package k8s

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Datos de ejemplo para el modo demo (sin clúster).

// DemoRows devuelve filas de ejemplo para cada kind.
func DemoRows(kind string) [][]string {
	switch kind {
	case KindPods:
		return [][]string{
			{"api-gateway-7d4f9c8b-2xk4m", "default", "2/2", "Running", "0", "3d", "10.244.1.12", "node-1"},
			{"api-gateway-7d4f9c8b-9pq2z", "default", "2/2", "Running", "1", "3d", "10.244.2.8", "node-2"},
			{"worker-cola-5b6a1f2c-x7m9k", "default", "1/1", "Running", "0", "12h", "10.244.1.20", "node-1"},
			{"frontend-9c2e4a1b-4tr8w", "default", "1/1", "Running", "3", "2d", "10.244.2.15", "node-2"},
			{"migracion-db-8f3d2c1a-h2k6p", "default", "0/1", "Pending", "0", "4m", "<none>", "<none>"},
			{"cache-redis-6a9b3d4e-m5n8q", "infra", "1/1", "Running", "0", "9d", "10.244.3.4", "node-3"},
			{"monitor-prom-2c8e5a7b-k9p3r", "infra", "0/1", "CrashLoopBackOff", "14", "1h", "10.244.3.9", "node-3"},
			{"coredns-6f6b987cc-abc12", "kube-system", "1/1", "Running", "0", "21d", "10.244.0.3", "node-1"},
			{"coredns-6f6b987cc-def34", "kube-system", "1/1", "Running", "0", "21d", "10.244.0.4", "node-2"},
		}
	case KindDeployments:
		return [][]string{
			{"api-gateway", "default", "2/2", "2", "2", "3d"},
			{"worker-cola", "default", "1/1", "1", "1", "12h"},
			{"frontend", "default", "1/1", "1", "1", "2d"},
			{"cache-redis", "infra", "1/1", "1", "1", "9d"},
			{"monitor-prom", "infra", "0/1", "1", "0", "1h"},
			{"coredns", "kube-system", "2/2", "2", "2", "21d"},
		}
	case KindServices:
		return [][]string{
			{"api-gateway", "default", "ClusterIP", "10.96.120.4", "8080/TCP", "3d"},
			{"frontend", "default", "LoadBalancer", "10.96.44.18", "80:30080/TCP", "2d"},
			{"cache-redis", "infra", "ClusterIP", "10.96.201.77", "6379/TCP", "9d"},
			{"kube-dns", "kube-system", "ClusterIP", "10.96.0.10", "53/TCP,53/UDP", "21d"},
		}
	case KindNamespaces:
		return [][]string{
			{"default", "Active", "21d"},
			{"infra", "Active", "9d"},
			{"kube-node-lease", "Active", "21d"},
			{"kube-public", "Active", "21d"},
			{"kube-system", "Active", "21d"},
		}
	case KindNodes:
		return [][]string{
			{"node-1", "Ready", "control-plane", "v1.31.2", "21d"},
			{"node-2", "Ready", "worker", "v1.31.2", "21d"},
			{"node-3", "Ready", "worker", "v1.31.1", "18d"},
		}
	}
	return nil
}

// DemoNamespaces devuelve namespaces de ejemplo.
func DemoNamespaces() []string {
	return []string{"default", "infra", "kube-node-lease", "kube-public", "kube-system"}
}

// DemoDescribe devuelve un detalle de ejemplo.
func DemoDescribe(kind, name string) (string, [][2]string) {
	switch kind {
	case KindPods:
		return "⬢ Pod · " + name, [][2]string{
			{"Name", name},
			{"Namespace", "default"},
			{"Status", "Running"},
			{"Node", "node-1"},
			{"IP", "10.244.1.12"},
			{"Started", "2026-11-21 09:14:02"},
			{"Images", "mi-app/api:v2.4.1, mi-app/sidecar:v1.0.3"},
			{"Labels", "app=api-gateway, version=v2.4.1"},
		}
	case KindDeployments:
		return "▲ Deployment · " + name, [][2]string{
			{"Name", name},
			{"Namespace", "default"},
			{"Replicas", "2 desired / 2 ready / 2 available"},
			{"Strategy", "RollingUpdate"},
			{"Age", "3d"},
			{"Labels", "app=" + name},
		}
	case KindServices:
		return "● Service · " + name, [][2]string{
			{"Name", name},
			{"Namespace", "default"},
			{"Type", "ClusterIP"},
			{"Cluster IP", "10.96.120.4"},
			{"Selector", "app=" + name},
			{"Age", "3d"},
		}
	case KindNamespaces:
		return "▤ Namespace · " + name, [][2]string{
			{"Name", name},
			{"Status", "Active"},
			{"Age", "21d"},
			{"Labels", "kubernetes.io/metadata.name=" + name},
		}
	case KindNodes:
		return "■ Node · " + name, [][2]string{
			{"Name", name},
			{"Kubelet", "v1.31.2"},
			{"OS", "linux / arm64"},
			{"Kernel", "6.10.0"},
			{"Container runtime", "containerd://1.7.22"},
			{"Age", "21d"},
		}
	}
	return name, nil
}

// DemoPod construye un pod de ejemplo con referencias a configmaps y secrets.
func DemoPod(name string) *corev1.Pod {
	if name == "" {
		name = "api-gateway-7d4f9c8b-2xk4m"
	}
	now := time.Now()
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              name,
			Namespace:         "default",
			CreationTimestamp: metav1.NewTime(now.Add(-72 * time.Hour)),
			Labels:            map[string]string{"app": "api-gateway"},
		},
		Spec: corev1.PodSpec{
			NodeName: "node-1",
			Containers: []corev1.Container{
				{
					Name:  "api",
					Image: "mi-app/api:v2.4.1",
					Env: []corev1.EnvVar{
						{Name: "PORT", Value: "8080"},
						{Name: "MODE", Value: "production"},
						{
							Name: "CONFIG_URL",
							ValueFrom: &corev1.EnvVarSource{
								ConfigMapKeyRef: &corev1.ConfigMapKeySelector{
									LocalObjectReference: corev1.LocalObjectReference{Name: "api-config"},
									Key:                  "url",
								},
							},
						},
						{
							Name: "DB_PASS",
							ValueFrom: &corev1.EnvVarSource{
								SecretKeyRef: &corev1.SecretKeySelector{
									LocalObjectReference: corev1.LocalObjectReference{Name: "db-creds"},
									Key:                  "password",
								},
							},
						},
					},
					EnvFrom: []corev1.EnvFromSource{
						{ConfigMapRef: &corev1.ConfigMapEnvSource{
							LocalObjectReference: corev1.LocalObjectReference{Name: "api-config"},
						}},
					},
				},
				{Name: "sidecar", Image: "mi-app/sidecar:v1.0.3"},
			},
			Volumes: []corev1.Volume{
				{
					Name: "config",
					VolumeSource: corev1.VolumeSource{
						ConfigMap: &corev1.ConfigMapVolumeSource{
							LocalObjectReference: corev1.LocalObjectReference{Name: "api-config"},
						},
					},
				},
				{
					Name: "certs",
					VolumeSource: corev1.VolumeSource{
						Secret: &corev1.SecretVolumeSource{SecretName: "tls-certs"},
					},
				},
				{
					Name:         "tmp",
					VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}},
				},
			},
		},
		Status: corev1.PodStatus{
			Phase:     corev1.PodRunning,
			PodIP:     "10.244.1.12",
			StartTime: &metav1.Time{Time: now.Add(-72 * time.Hour)},
			ContainerStatuses: []corev1.ContainerStatus{
				{Name: "api", Ready: true, RestartCount: 1},
				{Name: "sidecar", Ready: true, RestartCount: 0},
			},
		},
	}
}

// DemoConfigMapData devuelve claves de ejemplo de un configmap.
func DemoConfigMapData(name string) [][2]string {
	return [][2]string{
		{"url", "https://api.example.com"},
		{"timeout", "30s"},
		{"retries", "3"},
		{"app.json", "{\n  \"level\": \"info\",\n  \"metrics\": true\n}"},
	}
}

// DemoSecretData devuelve claves de ejemplo de un secret (decodificadas).
func DemoSecretData(name string) [][2]string {
	return [][2]string{
		{"username", "admin-demo"},
		{"password", "s3cr3t-demo"},
	}
}

// DemoClusterData devuelve un resumen de clúster de ejemplo con métricas en vivo.
func DemoClusterData() *ClusterData {
	gi := func(n int64) int64 { return n * 1024 * 1024 * 1024 }
	return &ClusterData{
		Version:     "v1.31.2",
		Namespaces:  5,
		PodsTotal:   9,
		PodsRunning: 7,
		MetricsLive: true,
		Nodes: []NodeStat{
			{
				Name: "node-1", Ready: true, Roles: "control-plane", Version: "v1.31.2", Age: "21d",
				CPUCap: 8000, CPUAlloc: 7800, MemCap: gi(16), MemAlloc: gi(15),
				EphemCap: gi(100), PodsCap: 110, PodsUsed: 4, Restarts: 1,
				CPUUsage: 2100, MemUsage: gi(3) + gi(1)/5,
			},
			{
				Name: "node-2", Ready: true, Roles: "worker", Version: "v1.31.2", Age: "21d",
				CPUCap: 8000, CPUAlloc: 7800, MemCap: gi(16), MemAlloc: gi(15),
				EphemCap: gi(100), PodsCap: 110, PodsUsed: 3, Restarts: 4,
				CPUUsage: 5600, MemUsage: gi(9),
			},
			{
				Name: "node-3", Ready: true, Roles: "worker", Version: "v1.31.1", Age: "18d",
				CPUCap: 4000, CPUAlloc: 3800, MemCap: gi(8), MemAlloc: gi(7),
				EphemCap: gi(50), PodsCap: 110, PodsUsed: 2, Restarts: 14,
				CPUUsage: 3400, MemUsage: gi(6),
			},
		},
	}
}

// DemoNamespaceDeploys devuelve deployments de ejemplo con sus pods.
func DemoNamespaceDeploys(ns string) ([]DeployCard, int) {
	switch ns {
	case "default":
		return []DeployCard{
			{
				Name: "api-gateway", Desired: 2, Ready: 2, Available: 2, Age: "3d",
				Images:     []string{"mi-app/api:v2.4.1"},
				Containers: []string{"api"},
				Pods: []DeployPod{
					{Name: "api-gateway-7d4f9c8b-2xk4m", Status: "Running", Ready: "2/2", Age: "3d", IP: "10.244.1.12", Node: "node-1"},
					{Name: "api-gateway-7d4f9c8b-9pq2z", Status: "Running", Ready: "2/2", Restarts: 1, Age: "3d", IP: "10.244.2.8", Node: "node-2"},
				},
			},
			{
				Name: "worker-cola", Desired: 1, Ready: 1, Available: 1, Age: "12h",
				Images:     []string{"mi-app/worker:v1.9.0"},
				Containers: []string{"worker"},
				Pods: []DeployPod{
					{Name: "worker-cola-5b6a1f2c-x7m9k", Status: "Running", Ready: "1/1", Age: "12h", IP: "10.244.1.20", Node: "node-1"},
				},
			},
			{
				Name: "frontend", Desired: 1, Ready: 1, Available: 1, Age: "2d",
				Images:     []string{"mi-app/web:v3.1.2"},
				Containers: []string{"web"},
				Pods: []DeployPod{
					{Name: "frontend-9c2e4a1b-4tr8w", Status: "Running", Ready: "1/1", Restarts: 3, Age: "2d", IP: "10.244.2.15", Node: "node-2"},
				},
			},
		}, 1
	case "infra":
		return []DeployCard{
			{
				Name: "cache-redis", Desired: 1, Ready: 1, Available: 1, Age: "9d",
				Images:     []string{"redis:7.2"},
				Containers: []string{"redis"},
				Pods: []DeployPod{
					{Name: "cache-redis-6a9b3d4e-m5n8q", Status: "Running", Ready: "1/1", Age: "9d", IP: "10.244.3.4", Node: "node-3"},
				},
			},
			{
				Name: "monitor-prom", Desired: 1, Ready: 0, Available: 0, Age: "1h",
				Images:     []string{"prom/prometheus:v2.51"},
				Containers: []string{"prometheus"},
				Pods: []DeployPod{
					{Name: "monitor-prom-2c8e5a7b-k9p3r", Status: "CrashLoopBackOff", Ready: "0/1", Restarts: 14, Age: "1h", IP: "10.244.3.9", Node: "node-3"},
				},
			},
		}, 0
	case "kube-system":
		return []DeployCard{
			{
				Name: "coredns", Desired: 2, Ready: 2, Available: 2, Age: "21d",
				Images:     []string{"coredns:1.11.1"},
				Containers: []string{"coredns"},
				Pods: []DeployPod{
					{Name: "coredns-6f6b987cc-abc12", Status: "Running", Ready: "1/1", Age: "21d", IP: "10.244.0.3", Node: "node-1"},
					{Name: "coredns-6f6b987cc-def34", Status: "Running", Ready: "1/1", Age: "21d", IP: "10.244.0.4", Node: "node-2"},
				},
			},
		}, 0
	}
	return nil, 0
}

// DemoFlowFor devuelve la topología de flujo de ejemplo.
func DemoFlowFor(ns string) FlowDoc {
	switch ns {
	case "default":
		return FlowDoc{
			Links: []FlowLink{{
				Name: "frontend", Deploy: "frontend",
				Ports:     []string{"80:30080/TCP"},
				Endpoints: []string{"frontend-9c2e4a1b-4tr8w"},
				TotalPods: 1,
			}},
			Deploys: []FlowDeploy{
				{
					Name: "api-gateway", Ready: 2, Want: 2,
					Pods: []FlowPod{
						{Name: "api-gateway-7d4f9c8b-2xk4m", Status: "Running", Ready: "2/2"},
						{Name: "api-gateway-7d4f9c8b-9pq2z", Status: "Running", Ready: "2/2"},
					},
				},
				{
					Name: "worker-cola", Ready: 1, Want: 1,
					Pods: []FlowPod{
						{Name: "worker-cola-5b6a1f2c-x7m9k", Status: "Running", Ready: "1/1"},
					},
				},
				{
					Name: "frontend", Ready: 1, Want: 1,
					Pods: []FlowPod{
						{Name: "frontend-9c2e4a1b-4tr8w", Status: "Running", Ready: "1/1"},
					},
				},
			},
			ClusterIPs: []FlowClusterIP{
				{Name: "api-gateway", Ports: []string{"8080/TCP"}, Endpoints: []string{"10.96.120.4"}},
				{Name: "kube-dns", Ports: []string{"53/TCP", "53/UDP"}, Endpoints: []string{"10.96.0.10"}},
				{Name: "cache-redis", Ports: []string{"6379/TCP"}, Endpoints: []string{"10.96.201.77"}},
			},
		}
	case "infra":
		return FlowDoc{
			Deploys: []FlowDeploy{
				{
					Name: "cache-redis", Ready: 1, Want: 1,
					Pods: []FlowPod{{Name: "cache-redis-6a9b3d4e-m5n8q", Status: "Running", Ready: "1/1"}},
				},
				{
					Name: "monitor-prom", Ready: 0, Want: 1,
					Pods: []FlowPod{{Name: "monitor-prom-2c8e5a7b-k9p3r", Status: "CrashLoopBackOff", Ready: "0/1"}},
				},
			},
			ClusterIPs: []FlowClusterIP{
				{Name: "cache-redis", Ports: []string{"6379/TCP"}, Endpoints: []string{"10.96.201.77"}},
			},
		}
	}
	return FlowDoc{}
}

// DemoPanelUsage devuelve uso y red de ejemplo por "ns/pod".
func DemoPanelUsage() map[string]PodUse {
	mi := func(n int64) int64 { return n * 1024 * 1024 }
	return map[string]PodUse{
		"default/api-gateway-7d4f9c8b-2xk4m": {CPU: 120, Mem: mi(256), CPUPct: 0.12, MemPct: 0.25, Basis: "lim", ReqCPU: 100, LimCPU: 1000, ReqMem: mi(128), LimMem: mi(1024), Ports: []string{"8080"}, Services: []string{"api-gateway"}, Containers: []ContainerUse{
			{Name: "api", CPU: 110, Mem: mi(244), CPUPct: 0.11, MemPct: 0.24, ReqCPU: 100, LimCPU: 1000, ReqMem: mi(128), LimMem: mi(1024)},
			{Name: "sidecar", CPU: 10, Mem: mi(12), CPUPct: 0.02, MemPct: 0.03, ReqCPU: 5, LimCPU: 500, ReqMem: mi(8), LimMem: mi(400)},
		}},
		"default/api-gateway-7d4f9c8b-9pq2z": {CPU: 450, Mem: mi(320), CPUPct: 0.45, MemPct: 0.31, Basis: "lim", ReqCPU: 100, LimCPU: 1000, ReqMem: mi(128), LimMem: mi(1024), Ports: []string{"8080"}, Services: []string{"api-gateway"}, Containers: []ContainerUse{
			{Name: "api", CPU: 430, Mem: mi(300), CPUPct: 0.43, MemPct: 0.29, ReqCPU: 100, LimCPU: 1000, ReqMem: mi(128), LimMem: mi(1024)},
			{Name: "sidecar", CPU: 20, Mem: mi(20), CPUPct: 0.04, MemPct: 0.05, ReqCPU: 5, LimCPU: 500, ReqMem: mi(8), LimMem: mi(400)},
		}},
		"default/worker-cola-5b6a1f2c-x7m9k": {CPU: 80, Mem: mi(128), CPUPct: 0.08, MemPct: 0.12, Basis: "req", ReqCPU: 1000, ReqMem: mi(1024), Containers: []ContainerUse{
			{Name: "worker", CPU: 80, Mem: mi(128), CPUPct: 0.08, MemPct: 0.12, ReqCPU: 1000, ReqMem: mi(1024)},
		}},
		"default/frontend-9c2e4a1b-4tr8w": {CPU: 670, Mem: mi(430), CPUPct: 0.67, MemPct: 0.42, Basis: "lim", ReqCPU: 500, LimCPU: 1000, ReqMem: mi(256), LimMem: mi(1024), Ports: []string{"80"}, Services: []string{"frontend"}, Containers: []ContainerUse{
			{Name: "web", CPU: 670, Mem: mi(430), CPUPct: 0.67, MemPct: 0.42, ReqCPU: 500, LimCPU: 1000, ReqMem: mi(256), LimMem: mi(1024)},
		}},
		"infra/cache-redis-6a9b3d4e-m5n8q": {CPU: 220, Mem: mi(190), CPUPct: 0.22, MemPct: 0.18, Basis: "lim", ReqCPU: 100, LimCPU: 1000, ReqMem: mi(128), LimMem: mi(1024), Ports: []string{"6379"}, Services: []string{"cache-redis"}, Containers: []ContainerUse{
			{Name: "redis", CPU: 220, Mem: mi(190), CPUPct: 0.22, MemPct: 0.18, ReqCPU: 100, LimCPU: 1000, ReqMem: mi(128), LimMem: mi(1024)},
		}},
		"infra/monitor-prom-2c8e5a7b-k9p3r": {CPU: 910, Mem: mi(780), CPUPct: 0.91, MemPct: 0.76, Basis: "lim", ReqCPU: 500, LimCPU: 1000, ReqMem: mi(512), LimMem: mi(1024), Ports: []string{"9090"}, Containers: []ContainerUse{
			{Name: "prometheus", CPU: 910, Mem: mi(780), CPUPct: 0.91, MemPct: 0.76, ReqCPU: 500, LimCPU: 1000, ReqMem: mi(512), LimMem: mi(1024)},
		}},
		"kube-system/coredns-6f6b987cc-abc12": {CPU: 50, Mem: mi(70), CPUPct: 0.05, MemPct: 0.06, Basis: "req", ReqCPU: 1000, ReqMem: mi(1024), Ports: []string{"53"}, Services: []string{"kube-dns"}, Containers: []ContainerUse{
			{Name: "coredns", CPU: 50, Mem: mi(70), CPUPct: 0.05, MemPct: 0.06, ReqCPU: 1000, ReqMem: mi(1024)},
		}},
		"kube-system/coredns-6f6b987cc-def34": {CPU: 60, Mem: mi(72), CPUPct: 0.06, MemPct: 0.07, Basis: "req", ReqCPU: 1000, ReqMem: mi(1024), Ports: []string{"53"}, Services: []string{"kube-dns"}, Containers: []ContainerUse{
			{Name: "coredns", CPU: 60, Mem: mi(72), CPUPct: 0.06, MemPct: 0.07, ReqCPU: 1000, ReqMem: mi(1024)},
		}},
	}
}

// DemoNetRates devuelve bytes/s de ejemplo por pod ("ns/pod").
func DemoNetRates() map[string]NetRate {
	return map[string]NetRate{
		"default/api-gateway-7d4f9c8b-2xk4m": {Rx: 12800, Tx: 4200},
		"default/api-gateway-7d4f9c8b-9pq2z": {Rx: 9600, Tx: 3800},
		"default/worker-cola-5b6a1f2c-x7m9k": {Rx: 1200, Tx: 300},
		"default/frontend-9c2e4a1b-4tr8w":    {Rx: 45200, Tx: 12800},
		"infra/cache-redis-6a9b3d4e-m5n8q":   {Rx: 82000, Tx: 81000},
	}
}

// DemoNetFor devuelve la topología de red de ejemplo.
func DemoNetFor(ns string) NetDoc {
	switch ns {
	case "default":
		return NetDoc{
			Deploys: []NetDeploy{
				{Name: "api-gateway", Ready: 2, Want: 2, Pods: []string{"api-gateway-7d4f9c8b-2xk4m", "api-gateway-7d4f9c8b-9pq2z"}},
				{Name: "frontend", Ready: 1, Want: 1, Pods: []string{"frontend-9c2e4a1b-4tr8w"}},
				{Name: "worker-cola", Ready: 1, Want: 1, Pods: []string{"worker-cola-5b6a1f2c-x7m9k"}},
			},
			Services: []NetService{
				{Name: "api-gateway", Kind: "ClusterIP", Ports: []string{"8080"}, Pods: []string{"api-gateway-7d4f9c8b-2xk4m", "api-gateway-7d4f9c8b-9pq2z"}, HasPods: true},
				{Name: "frontend", Kind: "LB", Ports: []string{"80:30080"}, Pods: []string{"frontend-9c2e4a1b-4tr8w"}, HasPods: true},
				{Name: "cola", Kind: "ClusterIP", Ports: []string{"5672"}, HasPods: false},
			},
			Pods: []NetPod{
				{Name: "api-gateway-7d4f9c8b-2xk4m", IP: "10.244.1.12", Status: "Running"},
				{Name: "api-gateway-7d4f9c8b-9pq2z", IP: "10.244.2.8", Status: "Running"},
				{Name: "frontend-9c2e4a1b-4tr8w", IP: "10.244.2.15", Status: "Running"},
			},
		}
	case "infra":
		return NetDoc{
			Services: []NetService{
				{Name: "cache-redis", Kind: "ClusterIP", Ports: []string{"6379"}, Pods: []string{"cache-redis-6a9b3d4e-m5n8q"}, HasPods: true},
			},
			Pods: []NetPod{
				{Name: "cache-redis-6a9b3d4e-m5n8q", IP: "10.244.3.4", Status: "Running"},
			},
		}
	}
	return NetDoc{}
}

// DemoLogLines devuelve líneas de log de ejemplo.
func DemoLogLines(pod string) []string {
	return []string{
		"2026-11-24 02:20:01 starting " + pod + " …",
		"2026-11-24 02:20:01 loading config from api-config",
		"2026-11-24 02:20:02 listening on :8080",
		"2026-11-24 02:20:05 GET /health 200 1ms",
		"2026-11-24 02:20:09 GET /api/pods 200 3ms",
		"2026-11-24 02:20:12 reconciling state… ok",
		"2026-11-24 02:20:18 POST /api/refresh 200 11ms",
		"2026-11-24 02:20:21 API heartbeat ok",
		"2026-11-24 02:20:25 cache refreshed (42 objects)",
		"2026-11-24 02:20:29 GET /api/pods 200 2ms",
	}
}

// DemoEvents devuelve eventos de ejemplo.
func DemoEvents() []EventBrief {
	return []EventBrief{
		{Type: "Normal", Reason: "Scheduled", Msg: "assigned to node-1", Count: 1, Age: "3d"},
		{Type: "Normal", Reason: "Pulled", Msg: "image pulled", Count: 1, Age: "3d"},
		{Type: "Normal", Reason: "Started", Msg: "container api started", Count: 2, Age: "2d"},
		{Type: "Warning", Reason: "BackOff", Msg: "back-off restart", Count: 3, Age: "1d"},
	}
}

// DemoDescribeFull devuelve un describe seccionado de ejemplo.
func DemoDescribeFull(kind, name string) (string, []DescSection) {
	switch kind {
	case KindPods:
		_, lines := DemoDescribe(kind, name)
		return "⬢ Pod · " + name, []DescSection{
			{"SUMMARY", lines},
			{"EVENTS", eventLines(DemoEvents())},
		}
	case KindDeployments:
		_, lines := DemoDescribe(kind, name)
		return "▲ Deployment · " + name, []DescSection{
			{"SUMMARY", lines},
			{"TEMPLATE", [][2]string{{"api", "mi-app/api:v2.4.1"}}},
			{"CONDITIONS", [][2]string{{"Available", "True"}, {"Progressing", "True · NewReplicaSetAvailable"}}},
			{"EVENTS", eventLines(DemoEvents()[:2])},
		}
	case KindServices:
		_, lines := DemoDescribe(kind, name)
		return "● Service · " + name, []DescSection{
			{"SUMMARY", lines},
			{"ENDPOINTS", [][2]string{{"http/TCP", "10.244.1.12:8080, 10.244.2.8:8080"}}},
		}
	case KindNamespaces:
		_, lines := DemoDescribe(kind, name)
		return "▤ Namespace · " + name, []DescSection{
			{"SUMMARY", lines},
			{"QUOTAS", [][2]string{{"(no quotas)", "—"}}},
			{"LIMITS", [][2]string{{"(no limits)", "—"}}},
		}
	case KindNodes:
		_, lines := DemoDescribe(kind, name)
		return "■ Node · " + name, []DescSection{
			{"SUMMARY", lines},
			{"CAPACITY", [][2]string{{"CPU", "8 cores"}, {"Memory", "16Gi"}, {"Pods", "110"}, {"Ephemeral", "100Gi"}}},
			{"ALLOCATABLE", [][2]string{{"CPU", "7.8 cores"}, {"Memory", "15Gi"}, {"Pods", "110"}}},
			{"CONDITIONS", [][2]string{{"Ready", "True"}, {"DiskPressure", "False"}, {"MemoryPressure", "False"}}},
		}
	}
	return name, nil
}
