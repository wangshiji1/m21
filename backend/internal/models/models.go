package models

import "time"

type NodeType string

const (
	NodeTypePusher NodeType = "pusher"
	NodeTypeEdge   NodeType = "edge"
	NodeTypeOrigin NodeType = "origin"
	NodeTypePlayer NodeType = "player"
)

type Node struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Type     NodeType `json:"type"`
	IP       string   `json:"ip,omitempty"`
	URL      string   `json:"url,omitempty"`
	Status   string   `json:"status"`
	Location string   `json:"location,omitempty"`
}

type Stream struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	PushURL string `json:"push_url"`
	Status  string `json:"status"`
	Nodes   []Node `json:"nodes"`
}

type MetricData struct {
	StreamID    string    `json:"stream_id"`
	NodeID      string    `json:"node_id"`
	NodeType    NodeType  `json:"node_type"`
	Timestamp   time.Time `json:"timestamp"`
	Bitrate     float64   `json:"bitrate"`
	PacketLoss  float64   `json:"packet_loss"`
	Latency     float64   `json:"latency"`
	Jitter      float64   `json:"jitter"`
	CPUUsage    float64   `json:"cpu_usage,omitempty"`
	MemoryUsage float64   `json:"memory_usage,omitempty"`
	NetworkIn   float64   `json:"network_in,omitempty"`
	NetworkOut  float64   `json:"network_out,omitempty"`
}

type AlertRule struct {
	ID        string  `json:"id"`
	Metric    string  `json:"metric"`
	Threshold float64 `json:"threshold"`
	Operator  string  `json:"operator"`
	Severity  string  `json:"severity"`
	Enabled   bool    `json:"enabled"`
}

type Alert struct {
	ID        string    `json:"id"`
	StreamID  string    `json:"stream_id"`
	NodeID    string    `json:"node_id"`
	NodeType  NodeType  `json:"node_type"`
	Metric    string    `json:"metric"`
	Value     float64   `json:"value"`
	Threshold float64   `json:"threshold"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
	Resolved  bool      `json:"resolved"`
}

type Topology struct {
	Stream Stream `json:"stream"`
	Links  []Link `json:"links"`
}

type Link struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Status string `json:"status"`
}

type AggregatedMetric struct {
	StreamID       string    `json:"stream_id"`
	NodeID         string    `json:"node_id"`
	NodeType       NodeType  `json:"node_type"`
	TimeWindow     string    `json:"time_window"`
	AvgBitrate     float64   `json:"avg_bitrate"`
	MaxBitrate     float64   `json:"max_bitrate"`
	MinBitrate     float64   `json:"min_bitrate"`
	AvgPacketLoss  float64   `json:"avg_packet_loss"`
	MaxPacketLoss  float64   `json:"max_packet_loss"`
	AvgLatency     float64   `json:"avg_latency"`
	MaxLatency     float64   `json:"max_latency"`
	AvgJitter      float64   `json:"avg_jitter"`
	StartTimestamp time.Time `json:"start_timestamp"`
	EndTimestamp   time.Time `json:"end_timestamp"`
}
