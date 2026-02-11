package response

// StandardResponse is the new standardized API response format
// with requestId and traceId for observability
type StandardResponse struct {
	RequestID string      `json:"request_id"`
	TraceID   string      `json:"trace_id,omitempty"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
}

// StandardResponseWithMeta includes pagination/query metadata
type StandardResponseWithMeta struct {
	RequestID string      `json:"request_id"`
	TraceID   string      `json:"trace_id,omitempty"`
	Message   string      `json:"message"`
	Meta      interface{} `json:"meta,omitempty"`
	Data      interface{} `json:"data,omitempty"`
}
