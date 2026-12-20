package mlflow

import (
	"strconv"
	"strings"
)

// Trace is the full record returned by the trace get API: info plus spans.
type Trace struct {
	TraceInfo TraceInfo `json:"trace_info"`
	Spans     []Span    `json:"spans"`
}

// TraceInfo is the V3 trace info record.
type TraceInfo struct {
	TraceID           string            `json:"trace_id"`
	ClientRequestID   string            `json:"client_request_id"`
	TraceLocation     TraceLocation     `json:"trace_location"`
	RequestPreview    string            `json:"request_preview"`
	ResponsePreview   string            `json:"response_preview"`
	RequestTime       string            `json:"request_time"`
	ExecutionDuration string            `json:"execution_duration"`
	State             string            `json:"state"`
	TraceMetadata     map[string]string `json:"trace_metadata"`
	Tags              map[string]string `json:"tags"`
}

// TraceLocation describes where a trace is stored.
type TraceLocation struct {
	Type             string                  `json:"type"`
	MlflowExperiment TraceLocationExperiment `json:"mlflow_experiment"`
}

// TraceLocationExperiment identifies the MLflow experiment a trace belongs to.
type TraceLocationExperiment struct {
	ExperimentID string `json:"experiment_id"`
}

// Span mirrors an OpenTelemetry span as serialized by the MLflow server.
type Span struct {
	Name              string      `json:"name"`
	SpanID            string      `json:"span_id"`
	ParentSpanID      string      `json:"parent_span_id"`
	StartTimeUnixNano int64       `json:"start_time_unix_nano"`
	EndTimeUnixNano   int64       `json:"end_time_unix_nano"`
	Attributes        []Attribute `json:"attributes"`
	Status            *SpanStatus `json:"status"`
}

// Attribute is a span attribute.
type Attribute struct {
	Key   string    `json:"key"`
	Value SpanValue `json:"value"`
}

// SpanValue is a span attribute value; exactly one field is set.
type SpanValue struct {
	StringValue *string         `json:"string_value"`
	IntValue    *int64          `json:"int_value"`
	DoubleValue *float64        `json:"double_value"`
	BoolValue   *bool           `json:"bool_value"`
	ArrayValue  *SpanArrayValue `json:"array_value"`
}

// SpanArrayValue is a list-valued span attribute.
type SpanArrayValue struct {
	Values []SpanValue `json:"values"`
}

// SpanStatus is the status of a span. MLflow serializes the OTel span status
// code as its enum name (e.g. "STATUS_CODE_OK"), not an integer.
type SpanStatus struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// String renders a span attribute value for display.
func (v SpanValue) String() string {
	switch {
	case v.ArrayValue != nil:
		parts := make([]string, 0, len(v.ArrayValue.Values))
		for _, e := range v.ArrayValue.Values {
			parts = append(parts, e.String())
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case v.IntValue != nil:
		return strconv.FormatInt(*v.IntValue, 10)
	case v.DoubleValue != nil:
		return strconv.FormatFloat(*v.DoubleValue, 'f', -1, 64)
	case v.BoolValue != nil:
		return strconv.FormatBool(*v.BoolValue)
	case v.StringValue != nil:
		return *v.StringValue
	}
	return ""
}

// TraceSearchRequest describes a V3 traces/search query.
type TraceSearchRequest struct {
	Locations  []TraceLocation `json:"locations"`
	Filter     string          `json:"filter,omitempty"`
	MaxResults int             `json:"max_results,omitempty"`
	OrderBy    []string        `json:"order_by,omitempty"`
	PageToken  string          `json:"page_token,omitempty"`
}

// TraceSearchResponse is a single page of trace infos.
type TraceSearchResponse struct {
	Traces        []TraceInfo `json:"traces"`
	NextPageToken string      `json:"next_page_token"`
}
