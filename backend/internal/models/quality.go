package models

import "time"

type QualityScore struct {
	StreamID       string               `json:"stream_id"`
	OverallScore   float64              `json:"overall_score"`
	Grade          string               `json:"grade"`
	NodeScores     map[string]NodeScore `json:"node_scores"`
	Timestamp      time.Time            `json:"timestamp"`
	Recommendations []string            `json:"recommendations"`
}

type NodeScore struct {
	NodeID      string             `json:"node_id"`
	NodeType    NodeType           `json:"node_type"`
	Score       float64            `json:"score"`
	Grade       string             `json:"grade"`
	MetricScore map[string]float64 `json:"metric_scores"`
	Issues      []string           `json:"issues"`
}

type DiagnosticResult struct {
	StreamID          string           `json:"stream_id"`
	HasIssue          bool             `json:"has_issue"`
	RootCauseNode     *Node            `json:"root_cause_node,omitempty"`
	RootCauseMetric   string           `json:"root_cause_metric,omitempty"`
	RootCauseValue    float64          `json:"root_cause_value,omitempty"`
	Threshold         float64          `json:"threshold,omitempty"`
	Severity          string           `json:"severity"`
	Suggestions       []string         `json:"suggestions"`
	AffectedNodes     []string         `json:"affected_nodes"`
	AnalysisPath      []string         `json:"analysis_path"`
	Timestamp         time.Time        `json:"timestamp"`
}

type ReportConfig struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	StreamIDs       []string `json:"stream_ids"`
	EmailReceivers  []string `json:"email_receivers"`
	CronExpression  string   `json:"cron_expression"`
	Format          string   `json:"format"`
	Enabled         bool     `json:"enabled"`
	LastSentTime    *time.Time `json:"last_sent_time,omitempty"`
}

type ReportData struct {
	ReportID      string          `json:"report_id"`
	ReportName    string          `json:"report_name"`
	StreamID      string          `json:"stream_id"`
	StreamName    string          `json:"stream_name"`
	StartDate     time.Time       `json:"start_date"`
	EndDate       time.Time       `json:"end_date"`
	QualityScore  QualityScore    `json:"quality_score"`
	KeyMetrics    ReportMetrics   `json:"key_metrics"`
	Alerts        []AlertSummary  `json:"alerts"`
	GeneratedAt   time.Time       `json:"generated_at"`
}

type ReportMetrics struct {
	AvgBitrate     float64 `json:"avg_bitrate"`
	MinBitrate     float64 `json:"min_bitrate"`
	MaxBitrate     float64 `json:"max_bitrate"`
	AvgPacketLoss  float64 `json:"avg_packet_loss"`
	MaxPacketLoss  float64 `json:"max_packet_loss"`
	AvgLatency     float64 `json:"avg_latency"`
	MaxLatency     float64 `json:"max_latency"`
	AvgJitter      float64 `json:"avg_jitter"`
	MaxJitter      float64 `json:"max_jitter"`
}

type AlertSummary struct {
	ID        string    `json:"id"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	NodeID    string    `json:"node_id"`
	NodeType  NodeType  `json:"node_type"`
	Timestamp time.Time `json:"timestamp"`
}
