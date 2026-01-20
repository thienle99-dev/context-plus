package telemetry

import (
	"sync"
	"time"
)

// ToolMetrics tracks metrics for a specific tool
type ToolMetrics struct {
	Name         string        `json:"name"`
	CallCount    int64         `json:"call_count"`
	ErrorCount   int64         `json:"error_count"`
	TotalLatency time.Duration `json:"total_latency_ms"`
	P50Latency   time.Duration `json:"p50_latency_ms"`
	P90Latency   time.Duration `json:"p90_latency_ms"`
	P99Latency   time.Duration `json:"p99_latency_ms"`
	RetryCount   int64         `json:"retry_count"`
	TokenLimit   int64         `json:"token_limit_hits"`
	LastCalled   time.Time     `json:"last_called"`
}

// MetricsCollector collects and aggregates tool metrics
type MetricsCollector struct {
	mu      sync.RWMutex
	metrics map[string]*ToolMetrics
	latency map[string][]time.Duration // For percentile calculation
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		metrics: make(map[string]*ToolMetrics),
		latency: make(map[string][]time.Duration),
	}
}

// RecordCall records a tool call with its duration and error status
func (mc *MetricsCollector) RecordCall(toolName string, duration time.Duration, err error) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if _, exists := mc.metrics[toolName]; !exists {
		mc.metrics[toolName] = &ToolMetrics{
			Name: toolName,
		}
		mc.latency[toolName] = make([]time.Duration, 0, 1000)
	}

	m := mc.metrics[toolName]
	m.CallCount++
	m.TotalLatency += duration
	m.LastCalled = time.Now()

	if err != nil {
		m.ErrorCount++
	}

	// Store latency for percentile calculation
	mc.latency[toolName] = append(mc.latency[toolName], duration)

	// Keep only last 1000 latencies to avoid memory bloat
	if len(mc.latency[toolName]) > 1000 {
		mc.latency[toolName] = mc.latency[toolName][len(mc.latency[toolName])-1000:]
	}

	// Calculate percentiles
	mc.calculatePercentiles(toolName)
}

// RecordRetry records a retry attempt
func (mc *MetricsCollector) RecordRetry(toolName string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if m, exists := mc.metrics[toolName]; exists {
		m.RetryCount++
	}
}

// RecordTokenLimitHit records when a token limit is hit
func (mc *MetricsCollector) RecordTokenLimitHit(toolName string) {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	if m, exists := mc.metrics[toolName]; exists {
		m.TokenLimit++
	}
}

// GetMetrics returns all collected metrics
func (mc *MetricsCollector) GetMetrics() map[string]*ToolMetrics {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	// Deep copy to avoid race conditions
	result := make(map[string]*ToolMetrics)
	for k, v := range mc.metrics {
		copied := *v
		result[k] = &copied
	}
	return result
}

// GetToolMetrics returns metrics for a specific tool
func (mc *MetricsCollector) GetToolMetrics(toolName string) *ToolMetrics {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	if m, exists := mc.metrics[toolName]; exists {
		copied := *m
		return &copied
	}
	return nil
}

// calculatePercentiles calculates p50, p90, p99 latencies
func (mc *MetricsCollector) calculatePercentiles(toolName string) {
	latencies := mc.latency[toolName]
	if len(latencies) == 0 {
		return
	}

	// Sort latencies (simple bubble sort for small arrays)
	sorted := make([]time.Duration, len(latencies))
	copy(sorted, latencies)

	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i] > sorted[j] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	m := mc.metrics[toolName]
	m.P50Latency = sorted[len(sorted)*50/100]
	m.P90Latency = sorted[len(sorted)*90/100]
	m.P99Latency = sorted[len(sorted)*99/100]
}

// Reset clears all metrics
func (mc *MetricsCollector) Reset() {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	mc.metrics = make(map[string]*ToolMetrics)
	mc.latency = make(map[string][]time.Duration)
}
