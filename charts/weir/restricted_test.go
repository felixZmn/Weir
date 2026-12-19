package chart_test

import (
	"fmt"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"
)

type renderedWorkload struct {
	name string
	kind string
	spec corev1.PodSpec
}

func renderedChartWorkloads(t *testing.T, extra ...string) []renderedWorkload {
	t.Helper()
	requireHelm(t)
	rendered := renderChart(t, "charts/weir", extra...)
	var out []renderedWorkload
	for _, doc := range splitHelmDocs(rendered) {
		kind := documentKind(doc)
		switch kind {
		case "Deployment":
			var dep appsv1.Deployment
			if err := yaml.Unmarshal([]byte(doc), &dep); err != nil {
				t.Fatalf("decode Deployment: %v\n%s", err, doc)
			}
			name := dep.Name
			switch dep.Labels["app.kubernetes.io/component"] {
			case "api":
				name = "api"
			case "operator":
				name = "operator"
			}
			out = append(out, renderedWorkload{name: name, kind: kind, spec: dep.Spec.Template.Spec})
		case "Job":
			var job batchv1.Job
			if err := yaml.Unmarshal([]byte(doc), &job); err != nil {
				t.Fatalf("decode Job: %v\n%s", err, doc)
			}
			out = append(out, renderedWorkload{name: job.Name, kind: kind, spec: job.Spec.Template.Spec})
		}
	}
	return out
}

func workloadByName(t *testing.T, workloads []renderedWorkload, name string) renderedWorkload {
	t.Helper()
	for _, w := range workloads {
		if w.name == name {
			return w
		}
	}
	t.Fatalf("missing rendered workload %s", name)
	return renderedWorkload{}
}

func hasWorkload(workloads []renderedWorkload, name string) bool {
	for _, w := range workloads {
		if w.name == name {
			return true
		}
	}
	return false
}

func splitHelmDocs(rendered string) []string {
	var docs []string
	for _, doc := range strings.Split(rendered, "\n---\n") {
		doc = strings.TrimSpace(doc)
		if doc == "" || doc == "---" {
			continue
		}
		docs = append(docs, doc)
	}
	return docs
}

func documentKind(doc string) string {
	for _, line := range strings.Split(doc, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "kind:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "kind:"))
		}
	}
	return ""
}

func restrictedFailures(spec corev1.PodSpec) []string {
	var fails []string
	if spec.HostNetwork {
		fails = append(fails, "hostNetwork is true")
	}
	if spec.HostPID {
		fails = append(fails, "hostPID is true")
	}
	if spec.HostIPC {
		fails = append(fails, "hostIPC is true")
	}
	if spec.SecurityContext != nil && spec.SecurityContext.RunAsUser != nil && *spec.SecurityContext.RunAsUser == 0 {
		fails = append(fails, "pod runAsUser is 0")
	}
	for _, vol := range spec.Volumes {
		if !restrictedVolume(vol) {
			fails = append(fails, fmt.Sprintf("volume %s is not a restricted type", vol.Name))
		}
	}
	containers := append([]corev1.Container{}, spec.InitContainers...)
	containers = append(containers, spec.Containers...)
	for _, c := range spec.EphemeralContainers {
		containers = append(containers, corev1.Container{
			Name:            c.Name,
			SecurityContext: c.SecurityContext,
		})
	}
	for _, c := range containers {
		fails = append(fails, restrictedContainerFailures(spec, c)...)
	}
	return fails
}

func restrictedContainerFailures(spec corev1.PodSpec, c corev1.Container) []string {
	var fails []string
	sc := c.SecurityContext
	if sc != nil && sc.Privileged != nil && *sc.Privileged {
		fails = append(fails, fmt.Sprintf("container %s is privileged", c.Name))
	}
	if sc == nil || sc.AllowPrivilegeEscalation == nil || *sc.AllowPrivilegeEscalation {
		fails = append(fails, fmt.Sprintf("container %s lacks allowPrivilegeEscalation: false", c.Name))
	}
	podNonRoot := spec.SecurityContext != nil && spec.SecurityContext.RunAsNonRoot != nil && *spec.SecurityContext.RunAsNonRoot
	containerNonRoot := sc != nil && sc.RunAsNonRoot != nil && *sc.RunAsNonRoot
	if !podNonRoot && !containerNonRoot {
		fails = append(fails, fmt.Sprintf("neither pod nor container %s sets runAsNonRoot: true", c.Name))
	}
	if sc != nil && sc.RunAsUser != nil && *sc.RunAsUser == 0 {
		fails = append(fails, fmt.Sprintf("container %s runAsUser is 0", c.Name))
	}
	podSeccomp := podSeccompType(spec)
	containerSeccomp := containerSeccompType(sc)
	if podSeccomp == "" && containerSeccomp == "" {
		fails = append(fails, fmt.Sprintf("seccomp is unset for container %s", c.Name))
	}
	if podSeccomp == corev1.SeccompProfileTypeUnconfined || containerSeccomp == corev1.SeccompProfileTypeUnconfined {
		fails = append(fails, fmt.Sprintf("seccomp is Unconfined for container %s", c.Name))
	}
	if podSeccomp != "" && podSeccomp != corev1.SeccompProfileTypeRuntimeDefault && podSeccomp != corev1.SeccompProfileTypeLocalhost && podSeccomp != corev1.SeccompProfileTypeUnconfined {
		fails = append(fails, fmt.Sprintf("pod seccomp %s is not RuntimeDefault or Localhost", podSeccomp))
	}
	if containerSeccomp != "" && containerSeccomp != corev1.SeccompProfileTypeRuntimeDefault && containerSeccomp != corev1.SeccompProfileTypeLocalhost && containerSeccomp != corev1.SeccompProfileTypeUnconfined {
		fails = append(fails, fmt.Sprintf("container %s seccomp %s is not RuntimeDefault or Localhost", c.Name, containerSeccomp))
	}
	if !dropsAllCapabilities(sc) {
		fails = append(fails, fmt.Sprintf("container %s does not drop ALL capabilities", c.Name))
	}
	if extra := addedCapabilitiesBesidesNetBind(sc); len(extra) > 0 {
		fails = append(fails, fmt.Sprintf("container %s adds capabilities %v", c.Name, extra))
	}
	return fails
}

func restrictedVolume(vol corev1.Volume) bool {
	src := vol.VolumeSource
	allowed := 0
	if src.ConfigMap != nil {
		allowed++
	}
	if src.CSI != nil {
		allowed++
	}
	if src.DownwardAPI != nil {
		allowed++
	}
	if src.EmptyDir != nil {
		allowed++
	}
	if src.Ephemeral != nil {
		allowed++
	}
	if src.PersistentVolumeClaim != nil {
		allowed++
	}
	if src.Projected != nil {
		allowed++
	}
	if src.Secret != nil {
		allowed++
	}
	if allowed != 1 {
		return false
	}
	return src.HostPath == nil &&
		src.GCEPersistentDisk == nil &&
		src.AWSElasticBlockStore == nil &&
		src.GitRepo == nil &&
		src.NFS == nil &&
		src.ISCSI == nil &&
		src.Glusterfs == nil &&
		src.RBD == nil &&
		src.FlexVolume == nil &&
		src.Cinder == nil &&
		src.CephFS == nil &&
		src.Flocker == nil &&
		src.FC == nil &&
		src.AzureFile == nil &&
		src.VsphereVolume == nil &&
		src.Quobyte == nil &&
		src.AzureDisk == nil &&
		src.PhotonPersistentDisk == nil &&
		src.PortworxVolume == nil &&
		src.ScaleIO == nil &&
		src.StorageOS == nil
}

func podSeccompType(spec corev1.PodSpec) corev1.SeccompProfileType {
	if spec.SecurityContext == nil || spec.SecurityContext.SeccompProfile == nil {
		return ""
	}
	return spec.SecurityContext.SeccompProfile.Type
}

func containerSeccompType(sc *corev1.SecurityContext) corev1.SeccompProfileType {
	if sc == nil || sc.SeccompProfile == nil {
		return ""
	}
	return sc.SeccompProfile.Type
}

func dropsAllCapabilities(sc *corev1.SecurityContext) bool {
	if sc == nil || sc.Capabilities == nil {
		return false
	}
	for _, cap := range sc.Capabilities.Drop {
		if strings.EqualFold(string(cap), "ALL") {
			return true
		}
	}
	return false
}

func addedCapabilitiesBesidesNetBind(sc *corev1.SecurityContext) []string {
	if sc == nil || sc.Capabilities == nil {
		return nil
	}
	var extra []string
	for _, cap := range sc.Capabilities.Add {
		if !strings.EqualFold(string(cap), "NET_BIND_SERVICE") {
			extra = append(extra, string(cap))
		}
	}
	return extra
}

func assertRestricted(t *testing.T, w renderedWorkload) {
	t.Helper()
	if fails := restrictedFailures(w.spec); len(fails) > 0 {
		t.Fatalf("%s failed restricted checks: %s", w.name, strings.Join(fails, "; "))
	}
}

func TestRestrictedHelpersExtractChartPods(t *testing.T) {
	workloads := renderedChartWorkloads(t)
	for _, name := range []string{"api", "operator", "weir-migrate", "weir-retire-subscription"} {
		w := workloadByName(t, workloads, name)
		if len(w.spec.Containers) == 0 {
			t.Fatalf("%s has no containers", name)
		}
	}
}

func TestMigrateJobExplicitSecurityFields(t *testing.T) {
	w := workloadByName(t, renderedChartWorkloads(t), "weir-migrate")
	if w.spec.SecurityContext == nil {
		t.Fatal("migrate pod has no securityContext")
	}
	psc := w.spec.SecurityContext
	if psc.RunAsNonRoot == nil || !*psc.RunAsNonRoot {
		t.Fatal("migrate pod runAsNonRoot is not true")
	}
	if psc.RunAsUser == nil || *psc.RunAsUser != 70 {
		t.Fatalf("migrate pod runAsUser = %v, want 70", psc.RunAsUser)
	}
	if psc.RunAsGroup == nil || *psc.RunAsGroup != 70 {
		t.Fatalf("migrate pod runAsGroup = %v, want 70", psc.RunAsGroup)
	}
	if psc.SeccompProfile == nil || psc.SeccompProfile.Type != corev1.SeccompProfileTypeRuntimeDefault {
		t.Fatal("migrate pod seccompProfile.type is not RuntimeDefault")
	}
	if psc.RunAsUser != nil && *psc.RunAsUser == 0 {
		t.Fatal("migrate pod runAsUser is 0")
	}
	var migrate *corev1.Container
	for i := range w.spec.Containers {
		if w.spec.Containers[i].Name == "migrate" {
			migrate = &w.spec.Containers[i]
			break
		}
	}
	if migrate == nil {
		t.Fatal("missing migrate container")
	}
	if migrate.SecurityContext == nil {
		t.Fatal("migrate container has no securityContext")
	}
	csc := migrate.SecurityContext
	if csc.AllowPrivilegeEscalation == nil || *csc.AllowPrivilegeEscalation {
		t.Fatal("migrate container allowPrivilegeEscalation is not false")
	}
	if csc.RunAsNonRoot == nil || !*csc.RunAsNonRoot {
		t.Fatal("migrate container runAsNonRoot is not true")
	}
	if csc.RunAsUser == nil || *csc.RunAsUser != 70 {
		t.Fatalf("migrate container runAsUser = %v, want 70", csc.RunAsUser)
	}
	if csc.RunAsUser != nil && *csc.RunAsUser == 0 {
		t.Fatal("migrate container runAsUser is 0")
	}
	if !dropsAllCapabilities(csc) {
		t.Fatal("migrate container does not drop ALL capabilities")
	}
}

func TestRenderedWorkloadsPassRestrictedChecks(t *testing.T) {
	workloads := renderedChartWorkloads(t)
	for _, name := range []string{"weir-migrate", "api", "operator", "weir-retire-subscription"} {
		assertRestricted(t, workloadByName(t, workloads, name))
	}
}

func TestDisableFlagsKeepRemainingWorkloadsRestricted(t *testing.T) {
	cases := []struct {
		flag    string
		omitted string
	}{
		{"migration.enabled=false", "weir-migrate"},
		{"api.enabled=false", "api"},
		{"database.enabled=false", ""},
	}
	for _, tc := range cases {
		t.Run(tc.flag, func(t *testing.T) {
			rendered := renderChart(t, "charts/weir", "--set", tc.flag)
			if tc.flag == "database.enabled=false" && strings.Contains(rendered, "kind: PostgresCluster") {
				t.Fatal("database.enabled=false still rendered PostgresCluster")
			}
			workloads := renderedChartWorkloads(t, "--set", tc.flag)
			if tc.omitted != "" && hasWorkload(workloads, tc.omitted) {
				t.Fatalf("%s still rendered %s", tc.flag, tc.omitted)
			}
			for _, name := range []string{"api", "operator", "weir-retire-subscription"} {
				if hasWorkload(workloads, name) {
					assertRestricted(t, workloadByName(t, workloads, name))
				}
			}
			if hasWorkload(workloads, "weir-migrate") {
				assertRestricted(t, workloadByName(t, workloads, "weir-migrate"))
			}
		})
	}
}
