package mlflow

// Tag is a key/value pair attached to a run or model.
type Tag struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Param is a logged run parameter.
type Param struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Metric is a single logged metric point.
type Metric struct {
	Key       string  `json:"key"`
	Value     float64 `json:"value"`
	Timestamp int64   `json:"timestamp"`
	Step      int64   `json:"step"`
}
