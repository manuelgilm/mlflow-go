package mlflowtest_test

import (
	"context"
	"testing"

	"github.com/manuelgilm/mlflow-go"
	"github.com/manuelgilm/mlflow-go/mlflowtest"
)

func TestPingAgainstFakeServer(t *testing.T) {
	s := mlflowtest.New(t)
	c, err := mlflow.New(mlflow.WithTrackingURI(s.URL()))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestRunsGetAgainstFakeServer(t *testing.T) {
	s := mlflowtest.New(t)
	c, err := mlflow.New(mlflow.WithTrackingURI(s.URL()))
	if err != nil {
		t.Fatal(err)
	}

	run, err := c.Runs.Get(context.Background(), "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if run.Info.RunID != "run-1" {
		t.Fatalf("run = %+v", run)
	}
}

func TestExperimentsListAgainstFakeServer(t *testing.T) {
	s := mlflowtest.New(t)
	c, err := mlflow.New(mlflow.WithTrackingURI(s.URL()))
	if err != nil {
		t.Fatal(err)
	}

	exps, err := c.Experiments.List(context.Background(), "ACTIVE_ONLY")
	if err != nil {
		t.Fatal(err)
	}
	if len(exps) != 1 || exps[0].Name != "Default" {
		t.Fatalf("exps = %+v", exps)
	}
}

func TestFailInjectsError(t *testing.T) {
	s := mlflowtest.New(t)
	s.Fail("/api/2.0/mlflow/runs/get", 404, `{"error_code":"RESOURCE_DOES_NOT_EXIST","message":"nope"}`)

	c, err := mlflow.New(mlflow.WithTrackingURI(s.URL()))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := c.Runs.Get(context.Background(), "run-1"); !mlflow.IsNotFound(err) {
		t.Fatalf("expected IsNotFound, got %v", err)
	}
}
