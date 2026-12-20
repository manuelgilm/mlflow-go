package mlflow

// Experiment is minimal metadata for an MLflow experiment.
type Experiment struct {
	ExperimentID   string `json:"experiment_id"`
	Name           string `json:"name"`
	LifecycleStage string `json:"lifecycle_stage"`
}

// ExperimentSearchRequest is the body of the experiments/search endpoint.
type ExperimentSearchRequest struct {
	ViewType   string `json:"view_type,omitempty"`
	MaxResults int    `json:"max_results,omitempty"`
	PageToken  string `json:"page_token,omitempty"`
}

// ExperimentSearchResponse is a single page of experiments.
type ExperimentSearchResponse struct {
	Experiments   []Experiment `json:"experiments"`
	NextPageToken string       `json:"next_page_token"`
}
