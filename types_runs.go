package mlflow

// Run is a single MLflow run: its metadata and logged data.
type Run struct {
	Info RunInfo `json:"info"`
	Data RunData `json:"data"`
}

// RunInfo is the metadata of a run.
type RunInfo struct {
	RunID          string `json:"run_id"`
	RunName        string `json:"run_name"`
	ExperimentID   string `json:"experiment_id"`
	Status         string `json:"status"`
	StartTime      int64  `json:"start_time"`
	EndTime        int64  `json:"end_time"`
	ArtifactURI    string `json:"artifact_uri"`
	LifecycleStage string `json:"lifecycle_stage"`
}

// RunData holds the metrics, params and tags logged by a run.
type RunData struct {
	Metrics []Metric `json:"metrics"`
	Params  []Param  `json:"params"`
	Tags    []Tag    `json:"tags"`
}

// RunSearchRequest describes a runs/search query. Search follows page tokens
// internally, so callers ask for a result count rather than a page.
type RunSearchRequest struct {
	ExperimentIDs []string
	Filter        string
	OrderBy       []string
	MaxResults    int
}

// RunSearchResponse holds the merged result of following page tokens.
type RunSearchResponse struct {
	Runs    []Run
	HasMore bool
}
