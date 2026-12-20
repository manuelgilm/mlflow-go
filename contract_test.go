package mlflow_test

import (
	"context"
	"math"
	"os"
	"testing"

	"github.com/manuelgilm/mlflow-go"
)

// Contract tests run against a real MLflow tracking server. They skip unless
// MLFLOW_TRACKING_URI points at one that has been seeded by
// scripts/seed_mlflow.py.

const (
	seedExperiment = "mlflow-go-contract"
	seedRun        = "contract-run"
	seedModel      = "mlflow-go-prompt"
	seedPrompt     = "Say hello, world!"
	seedAlias      = "prod"
)

func newClient(t *testing.T) *mlflow.Client {
	t.Helper()
	uri := os.Getenv("MLFLOW_TRACKING_URI")
	if uri == "" {
		t.Skip("MLFLOW_TRACKING_URI not set; skipping contract test")
	}
	c, err := mlflow.New(mlflow.WithTrackingURI(uri))
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	return c
}

func TestContractExperiments(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()

	exps, err := c.Experiments.List(ctx, "ACTIVE_ONLY")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(exps) == 0 {
		t.Fatal("expected at least one experiment")
	}

	page, err := c.Experiments.Search(ctx, mlflow.ExperimentSearchRequest{ViewType: "ACTIVE_ONLY", MaxResults: 1000})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(page.Experiments) == 0 {
		t.Fatal("Search: expected at least one experiment")
	}

	id, err := c.Experiments.IDByName(ctx, seedExperiment)
	if err != nil {
		t.Fatalf("IDByName: %v", err)
	}
	if id == "" {
		t.Fatalf("expected experiment %q to exist", seedExperiment)
	}
}

func TestContractRuns(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()

	id, err := c.Experiments.IDByName(ctx, seedExperiment)
	if err != nil || id == "" {
		t.Fatalf("IDByName: %v %q", err, id)
	}

	resp, err := c.Runs.Search(ctx, mlflow.RunSearchRequest{
		ExperimentIDs: []string{id},
		Filter:        `attributes.run_name = "` + seedRun + `"`,
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(resp.Runs) == 0 {
		t.Fatalf("expected at least one run named %q", seedRun)
	}

	run, err := c.Runs.Get(ctx, resp.Runs[0].Info.RunID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	assertRunData(t, run)
}

func assertRunData(t *testing.T, run *mlflow.Run) {
	t.Helper()
	var gotMetric, gotParam, gotTag bool
	for _, m := range run.Data.Metrics {
		if m.Key == "accuracy" && math.Abs(m.Value-0.95) < 1e-9 {
			gotMetric = true
		}
	}
	for _, p := range run.Data.Params {
		if p.Key == "model" && p.Value == "logreg" {
			gotParam = true
		}
	}
	for _, tag := range run.Data.Tags {
		if tag.Key == "team" && tag.Value == "contract" {
			gotTag = true
		}
	}
	if !gotMetric || !gotParam || !gotTag {
		t.Fatalf("decoded data incomplete: metric=%v param=%v tag=%v (run=%+v)", gotMetric, gotParam, gotTag, run.Data)
	}
}

func TestContractRegistry(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()

	m, err := c.Registry.Model(ctx, seedModel)
	if err != nil {
		t.Fatalf("Model: %v", err)
	}
	if got := m.PromptText(); got != seedPrompt {
		t.Fatalf("PromptText = %q, want %q", got, seedPrompt)
	}

	mv, err := c.Registry.ModelByAlias(ctx, seedModel, seedAlias)
	if err != nil {
		t.Fatalf("ModelByAlias: %v", err)
	}
	if mv.Name != seedModel || mv.Version == "" {
		t.Fatalf("model version = %+v", mv)
	}

	resp, err := c.Registry.ModelVersions(ctx, mlflow.ModelVersionSearchRequest{
		Filter: `tag.mlflow.prompt.is_prompt = "true"`,
	})
	if err != nil {
		t.Fatalf("ModelVersions: %v", err)
	}
	if len(resp.ModelVersions) == 0 {
		t.Fatal("expected at least one model version")
	}
}

func TestContractNotFound(t *testing.T) {
	c := newClient(t)

	_, err := c.Runs.Get(context.Background(), "does-not-exist")
	if !mlflow.IsNotFound(err) {
		t.Fatalf("expected IsNotFound, got %v", err)
	}
}

func TestContractTraces(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()

	// The V3 search must find the seeded trace by experiment location.
	expID, err := c.Experiments.IDByName(ctx, seedExperiment)
	if err != nil || expID == "" {
		t.Fatalf("IDByName: %v %q", err, expID)
	}
	resp, err := c.Traces.Search(ctx, &mlflow.TraceSearchRequest{
		Locations:  []mlflow.TraceLocation{{Type: "MLFLOW_EXPERIMENT", MlflowExperiment: mlflow.TraceLocationExperiment{ExperimentID: expID}}},
		MaxResults: 10,
	})
	if err != nil {
		t.Fatalf("Traces.Search: %v", err)
	}
	if len(resp.Traces) == 0 {
		t.Fatal("expected at least one trace")
	}

	// A bogus trace id must map to an error, not a panic or empty result.
	if _, err := c.Traces.Get(ctx, "nonexistent-trace-id"); err == nil {
		t.Fatal("expected error for nonexistent trace")
	}
}

func TestContractPrompts(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()

	const name = "mlflow-go-contract-prompt"
	const template = "Respond as a {{style}} assistant."

	pv, err := c.Prompts.Register(ctx, &mlflow.RegisterPromptRequest{
		Name:     name,
		Template: template,
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	prompts, err := c.Prompts.Search(ctx)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if !hasPromptName(prompts, name) {
		t.Fatalf("Search did not find %q: %+v", name, prompts)
	}

	if err = c.Registry.SetModelAlias(ctx, name, "prod", pv.Version); err != nil {
		t.Fatalf("SetModelAlias: %v", err)
	}
	text, err := c.Prompts.Load(ctx, name+"@prod")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if text != template {
		t.Fatalf("Load = %q, want %q", text, template)
	}
}

func hasPromptName(prompts []mlflow.Prompt, name string) bool {
	for _, p := range prompts {
		if p.Name == name {
			return true
		}
	}
	return false
}

func TestContractLinkPrompts(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()

	expID, err := c.Experiments.IDByName(ctx, seedExperiment)
	if err != nil || expID == "" {
		t.Fatalf("IDByName: %v %q", err, expID)
	}
	resp, err := c.Traces.Search(ctx, &mlflow.TraceSearchRequest{
		Locations:  []mlflow.TraceLocation{{Type: "MLFLOW_EXPERIMENT", MlflowExperiment: mlflow.TraceLocationExperiment{ExperimentID: expID}}},
		MaxResults: 10,
	})
	if err != nil {
		t.Fatalf("Traces.Search: %v", err)
	}
	if len(resp.Traces) == 0 {
		t.Skip("no seeded trace to link against")
	}

	err = c.Traces.LinkPrompts(ctx, resp.Traces[0].TraceID, []mlflow.PromptVersionRef{{Name: seedModel, Version: "1"}})
	if err != nil {
		t.Fatalf("LinkPrompts: %v", err)
	}
}
