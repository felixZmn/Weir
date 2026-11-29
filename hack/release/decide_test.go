package release

import "testing"

func TestDecide(t *testing.T) {
	t.Run("ignored only with no release", func(t *testing.T) {
		plan, err := Decide(Input{Paths: []string{"specs/011-automated-delivery/spec.md", "README.md"}, HasRelease: false})
		if err != nil {
			t.Fatal(err)
		}
		if plan != (Plan{}) {
			t.Fatalf("ignored plan = %+v", plan)
		}
	})

	t.Run("docs plus web still builds the api", func(t *testing.T) {
		plan, err := Decide(Input{
			Paths:            []string{"specs/x.md", "web/src/reader/shell.tsx"},
			HasRelease:       true,
			PreviousAPI:      "sha256:old",
			APIDigest:        "sha256:new",
			PreviousOperator: "sha256:op",
			OperatorDigest:   "sha256:op",
		})
		if err != nil {
			t.Fatal(err)
		}
		if !plan.BuildAPI || plan.BuildOperator || !plan.PublishAPI || plan.PublishOperator || !plan.PublishChart {
			t.Fatalf("web plan = %+v", plan)
		}
	})

	t.Run("store builds both", func(t *testing.T) {
		plan, err := Decide(Input{
			Paths:            []string{"internal/store/items.go"},
			HasRelease:       true,
			PreviousOperator: "sha256:a",
			OperatorDigest:   "sha256:b",
			PreviousAPI:      "sha256:c",
			APIDigest:        "sha256:d",
		})
		if err != nil {
			t.Fatal(err)
		}
		if !plan.BuildOperator || !plan.BuildAPI || !plan.PublishOperator || !plan.PublishAPI {
			t.Fatalf("store plan = %+v", plan)
		}
	})

	t.Run("controller builds operator only", func(t *testing.T) {
		plan, err := Decide(Input{
			Paths:            []string{"internal/controller/feed_controller.go"},
			HasRelease:       true,
			PreviousOperator: "sha256:a",
			OperatorDigest:   "sha256:b",
		})
		if err != nil {
			t.Fatal(err)
		}
		if !plan.BuildOperator || plan.BuildAPI || !plan.PublishOperator || plan.PublishAPI || !plan.PublishChart {
			t.Fatalf("controller plan = %+v", plan)
		}
	})

	t.Run("chart path does not build an image", func(t *testing.T) {
		plan, err := Decide(Input{Paths: []string{"charts/weir/values.yaml"}, HasRelease: true, ChartChanged: true})
		if err != nil {
			t.Fatal(err)
		}
		if plan.BuildOperator || plan.BuildAPI || plan.PublishOperator || plan.PublishAPI || !plan.PublishChart {
			t.Fatalf("chart plan = %+v", plan)
		}
	})

	t.Run("equal digest is not published", func(t *testing.T) {
		plan, err := Decide(Input{
			Paths:            []string{"web/src/main.tsx"},
			HasRelease:       true,
			PreviousAPI:      "sha256:same",
			APIDigest:        "sha256:same",
			PreviousOperator: "sha256:op",
		})
		if err != nil {
			t.Fatal(err)
		}
		if !plan.BuildAPI || plan.PublishAPI || plan.PublishChart {
			t.Fatalf("unchanged plan = %+v", plan)
		}
	})

	t.Run("first qualifying push signs both", func(t *testing.T) {
		plan, err := Decide(Input{Paths: []string{"web/src/main.tsx"}, HasRelease: false})
		if err != nil {
			t.Fatal(err)
		}
		want := Plan{BuildOperator: true, BuildAPI: true, PublishOperator: true, PublishAPI: true, PublishChart: true}
		if plan != want {
			t.Fatalf("bootstrap plan = %+v", plan)
		}
	})

	t.Run("release tool alone publishes nothing", func(t *testing.T) {
		plan, err := Decide(Input{Paths: []string{"hack/release/decide.go", ".github/workflows/delivery.yml"}, HasRelease: false})
		if err != nil {
			t.Fatal(err)
		}
		if plan != (Plan{}) {
			t.Fatalf("tooling plan = %+v", plan)
		}
	})

	t.Run("release tool plus web still builds the api", func(t *testing.T) {
		plan, err := Decide(Input{
			Paths:            []string{"hack/release/publish.sh", "web/src/main.tsx"},
			HasRelease:       true,
			PreviousAPI:      "sha256:old",
			APIDigest:        "sha256:new",
			PreviousOperator: "sha256:op",
			OperatorDigest:   "sha256:op",
		})
		if err != nil {
			t.Fatal(err)
		}
		if !plan.BuildAPI || plan.BuildOperator || !plan.PublishAPI || plan.PublishOperator || !plan.PublishChart {
			t.Fatalf("mixed plan = %+v", plan)
		}
	})

	t.Run("unclassified path", func(t *testing.T) {
		plan, err := Decide(Input{Paths: []string{"hack/unknown.sh"}})
		if err == nil {
			t.Fatal("expected error")
		}
		if plan != (Plan{}) {
			t.Fatalf("unclassified plan = %+v", plan)
		}
	})
}
