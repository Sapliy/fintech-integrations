package datadog

import (
	"context"
	"time"
)

// MetricSeries represents a metric time series.
type MetricSeries struct {
	Metric string          `json:"metric"`
	Points [][]interface{} `json:"points"` // [ [timestamp, value], ... ]
	Type   string          `json:"type"`   // gauge, rate, count
	Host   string          `json:"host,omitempty"`
	Tags   []string        `json:"tags,omitempty"`
}

type MetricsPayload struct {
	Series []MetricSeries `json:"series"`
}

// SubmitMetrics sends metrics to DataDog API v1.
func (c *Connector) SubmitMetrics(ctx context.Context, series []MetricSeries) error {
	payload := MetricsPayload{Series: series}
	return c.doRequest(ctx, "POST", "/v1/series", payload)
}

// Helper to create a point
func NewPoint(value float64) []interface{} {
	return []interface{}{time.Now().Unix(), value}
}
