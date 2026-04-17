package domain

// BenchmarkResult holds timing data for a single request.
type BenchmarkResult struct {
	Format       string `json:"format"`
	DurationMs   float64 `json:"duration_ms"`
	PayloadBytes int     `json:"payload_bytes"`
}

// BenchmarkSummary aggregates results for one format across N runs.
type BenchmarkSummary struct {
	Format       string  `json:"format"`
	Runs         int     `json:"runs"`
	AvgMs        float64 `json:"avg_ms"`
	MinMs        float64 `json:"min_ms"`
	MaxMs        float64 `json:"max_ms"`
	AvgBytes     int     `json:"avg_bytes"`
}

// BenchmarkComparison is the full comparison returned to the frontend.
type BenchmarkComparison struct {
	SOAP    BenchmarkSummary   `json:"soap"`
	REST    BenchmarkSummary   `json:"rest"`
	Results []BenchmarkResult  `json:"results"`
}
