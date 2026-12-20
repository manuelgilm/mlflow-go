package mlflow

// RegisteredModel is a named model in the registry, with its latest versions.
type RegisteredModel struct {
	Name                 string         `json:"name"`
	CreationTimestamp    int64          `json:"creation_timestamp"`
	LastUpdatedTimestamp int64          `json:"last_updated_timestamp"`
	LatestVersions       []ModelVersion `json:"latest_versions"`
	Tags                 []Tag          `json:"tags"`
}

// ModelVersion is a single version of a registered model.
type ModelVersion struct {
	Name                 string `json:"name"`
	Version              string `json:"version"`
	CreationTimestamp    int64  `json:"creation_timestamp"`
	LastUpdatedTimestamp int64  `json:"last_updated_timestamp"`
	CurrentStage         string `json:"current_stage"`
	Description          string `json:"description"`
	Source               string `json:"source"`
	RunID                string `json:"run_id"`
	Status               string `json:"status"`
	Tags                 []Tag  `json:"tags"`
	RunLink              string `json:"run_link"`
}

// ModelVersionSearchRequest describes a model-versions/search query.
type ModelVersionSearchRequest struct {
	Filter     string
	MaxResults int
	OrderBy    []string
	PageToken  string
}

// ModelVersionSearchResponse is a single page of model versions.
type ModelVersionSearchResponse struct {
	ModelVersions []ModelVersion `json:"model_versions"`
	NextPageToken string         `json:"next_page_token,omitempty"`
}

// PromptText returns the prompt text carried by this registered model's first
// latest version, or "" if it has no versions or no mlflow.prompt.text tag.
func (m *RegisteredModel) PromptText() string {
	if len(m.LatestVersions) == 0 {
		return ""
	}
	return m.LatestVersions[0].PromptText()
}

// PromptText returns the prompt text carried by this model version, or "" if
// the version has no mlflow.prompt.text tag.
func (mv *ModelVersion) PromptText() string {
	for _, t := range mv.Tags {
		if t.Key == "mlflow.prompt.text" {
			return t.Value
		}
	}
	return ""
}
