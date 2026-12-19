package chart_test

import (
	"strings"
	"testing"
)

func TestMigrateJobKeepsRuntimeBehavior(t *testing.T) {
	requireHelm(t)
	rendered := renderChart(t, "charts/weir")
	job := documentWith(rendered, "kind: Job", "name: weir-migrate")
	if job == "" {
		t.Fatal("missing weir-migrate Job")
	}
	for _, want := range []string{
		`"helm.sh/hook": post-install,post-upgrade`,
		`"helm.sh/hook-weight": "5"`,
		`"helm.sh/hook-delete-policy": before-hook-creation,hook-succeeded`,
		"waiting for database",
		`psql "$DATABASE_URL"`,
		"000001_create_items.up.sql",
		"000002_create_users_subscriptions_folders_article_states.up.sql",
		"000003_create_sync_credentials_greader_auth.up.sql",
		"000004_subscription_title_website.up.sql",
		"000005_create_feed_icons.up.sql",
		"key: uri",
		"mountPath: /migrations",
		"readOnly: true",
		"backoffLimit: 30",
		"restartPolicy: OnFailure",
		`image: "postgres:18-alpine"`,
	} {
		if !strings.Contains(job, want) {
			t.Fatalf("migrate Job missing %q:\n%s", want, job)
		}
	}
	if !strings.Contains(job, "psql") || !strings.Contains(job, "-f /migrations/") {
		t.Fatal("migrate Job does not apply SQL files with psql -f")
	}
	for _, line := range strings.Split(job, "\n") {
		trim := strings.TrimSpace(line)
		if strings.Contains(strings.ToLower(trim), "continue") && strings.Contains(trim, "helm.sh/") {
			t.Fatalf("migrate Job has a continue-on-failure annotation: %s", trim)
		}
	}
	disabled := renderChart(t, "charts/weir", "--set", "migration.enabled=false")
	if documentWith(disabled, "kind: Job", "name: weir-migrate") != "" {
		t.Fatal("migration.enabled=false still rendered weir-migrate")
	}
}
