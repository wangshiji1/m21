package diagnostic

import (
	"sort"
	"time"
	"live-monitor/config"
	"live-monitor/internal/models"
)

type DiagnosticEngine struct {
	thresholds map[string]float64
}

func NewDiagnosticEngine() *DiagnosticEngine {
	return &DiagnosticEngine{
		thresholds: map[string]float64{
			"bitrate_low":     500,
			"packet_loss_high": 5,
			"latency_high":    300,
			"jitter_high":     50,
		},
	}
}

func (de *DiagnosticEngine) Analyze(streamID string, metrics []models.MetricData, alerts []models.Alert) models.DiagnosticResult {
	result := models.DiagnosticResult{
		StreamID:  streamID,
		Timestamp: time.Now(),
	}

	nodeMetricMap := make(map[string]models.MetricData)
	for _, m := range metrics {
		nodeMetricMap[m.NodeID] = m
	}

	anomalies := de.detectAnomalies(nodeMetricMap)

	if len(anomalies) == 0 && len(alerts) == 0 {
		result.HasIssue = false
		result.Severity = "normal"
		result.Suggestions = []string{"链路运行正常，所有指标在正常范围内"}
		return result
	}

	result.HasIssue = true

	if len(alerts) > 0 {
		unresolvedAlerts := make([]models.Alert, 0)
		for _, a := range alerts {
			if !a.Resolved {
				unresolvedAlerts = append(unresolvedAlerts, a)
			}
		}

		sort.Slice(unresolvedAlerts, func(i, j int) bool {
			severityOrder := map[string]int{"critical": 0, "warning": 1, "info": 2}
			return severityOrder[unresolvedAlerts[i].Severity] < severityOrder[unresolvedAlerts[j].Severity]
		})

		if len(unresolvedAlerts) > 0 {
			topAlert := unresolvedAlerts[0]
			result.RootCauseMetric = topAlert.Metric
			result.RootCauseValue = topAlert.Value
			result.Threshold = topAlert.Threshold
			result.Severity = topAlert.Severity

			streams := config.GetStreams()
			for _, s := range streams {
				if s.ID == streamID {
					for _, n := range s.Nodes {
						if n.ID == topAlert.NodeID {
							nodeCopy := n
							result.RootCauseNode = &nodeCopy
							break
						}
					}
				}
			}

			result.AnalysisPath = de.buildAnalysisPath(topAlert)
			result.AffectedNodes = de.findAffectedNodes(topAlert, streams, streamID)
			result.Suggestions = de.generateSuggestions(topAlert)
		}
	} else if len(anomalies) > 0 {
		anomaly := anomalies[0]
		result.RootCauseMetric = anomaly.Metric
		result.RootCauseValue = anomaly.Value
		result.Severity = anomaly.Severity
		result.AnalysisPath = []string{"指标异常检测", anomaly.Metric + " 超出阈值"}
		result.Suggestions = de.generateMetricSuggestions(anomaly.Metric, anomaly.Value)
	}

	return result
}

type Anomaly struct {
	NodeID   string
	Metric   string
	Value    float64
	Severity string
}

func (de *DiagnosticEngine) detectAnomalies(nodeMetricMap map[string]models.MetricData) []Anomaly {
	var anomalies []Anomaly

	for nodeID, metric := range nodeMetricMap {
		if metric.Bitrate < de.thresholds["bitrate_low"] {
			severity := "warning"
			if metric.Bitrate < de.thresholds["bitrate_low"]*0.5 {
				severity = "critical"
			}
			anomalies = append(anomalies, Anomaly{
				NodeID:   nodeID,
				Metric:   "bitrate",
				Value:    metric.Bitrate,
				Severity: severity,
			})
		}

		if metric.PacketLoss > de.thresholds["packet_loss_high"] {
			severity := "warning"
			if metric.PacketLoss > de.thresholds["packet_loss_high"]*2 {
				severity = "critical"
			}
			anomalies = append(anomalies, Anomaly{
				NodeID:   nodeID,
				Metric:   "packet_loss",
				Value:    metric.PacketLoss,
				Severity: severity,
			})
		}

		if metric.Latency > de.thresholds["latency_high"] {
			severity := "warning"
			if metric.Latency > de.thresholds["latency_high"]*2 {
				severity = "critical"
			}
			anomalies = append(anomalies, Anomaly{
				NodeID:   nodeID,
				Metric:   "latency",
				Value:    metric.Latency,
				Severity: severity,
			})
		}

		if metric.Jitter > de.thresholds["jitter_high"] {
			anomalies = append(anomalies, Anomaly{
				NodeID:   nodeID,
				Metric:   "jitter",
				Value:    metric.Jitter,
				Severity: "warning",
			})
		}
	}

	return anomalies
}

func (de *DiagnosticEngine) buildAnalysisPath(alert models.Alert) []string {
	path := []string{"告警触发"}

	switch alert.NodeType {
	case models.NodeTypePusher:
		path = append(path, "定位到推流端异常")
		path = append(path, "检查推流端网络和编码器")
	case models.NodeTypeEdge:
		path = append(path, "定位到边缘节点异常")
		path = append(path, "检查边缘节点带宽和负载")
	case models.NodeTypeOrigin:
		path = append(path, "定位到源站异常")
		path = append(path, "检查源站性能和上行链路")
	case models.NodeTypePlayer:
		path = append(path, "定位到播放端异常")
		path = append(path, "检查播放端网络环境")
	}

	metricNames := map[string]string{
		"bitrate":     "码率异常",
		"packet_loss": "丢包率过高",
		"latency":     "延迟过大",
		"jitter":      "抖动过大",
	}
	path = append(path, metricNames[alert.Metric])
	path = append(path, "已生成修复建议")

	return path
}

func (de *DiagnosticEngine) findAffectedNodes(alert models.Alert, streams []models.Stream, streamID string) []string {
	var affected []string

	for _, s := range streams {
		if s.ID != streamID {
			continue
		}

		switch alert.NodeType {
		case models.NodeTypePusher:
			for _, n := range s.Nodes {
				if n.Type == models.NodeTypeEdge || n.Type == models.NodeTypePlayer {
					affected = append(affected, n.ID)
				}
			}
		case models.NodeTypeEdge:
			for _, n := range s.Nodes {
				if n.Type == models.NodeTypePlayer {
					affected = append(affected, n.ID)
				}
			}
		case models.NodeTypeOrigin:
			for _, n := range s.Nodes {
				if n.Type == models.NodeTypePlayer {
					affected = append(affected, n.ID)
				}
			}
		}
	}

	return affected
}

func (de *DiagnosticEngine) generateSuggestions(alert models.Alert) []string {
	var suggestions []string

	switch alert.Metric {
	case "bitrate":
		suggestions = append(suggestions, "检查推流端编码器输出设置")
		suggestions = append(suggestions, "确认推流上行带宽是否充足")
		suggestions = append(suggestions, "考虑降低编码分辨率或帧率")
		suggestions = append(suggestions, "检查是否有其他进程占用带宽")
	case "packet_loss":
		suggestions = append(suggestions, "检查网络链路是否存在拥塞")
		suggestions = append(suggestions, "联系运营商检查线路质量")
		suggestions = append(suggestions, "考虑启用 FEC 前向纠错")
		suggestions = append(suggestions, "检查网络设备是否存在故障")
	case "latency":
		suggestions = append(suggestions, "优化推流到源站的网络路径")
		suggestions = append(suggestions, "考虑使用更近的边缘节点")
		suggestions = append(suggestions, "检查 DNS 解析是否正常")
		suggestions = append(suggestions, "评估是否需要 CDN 加速")
	case "jitter":
		suggestions = append(suggestions, "启用播放端缓冲策略")
		suggestions = append(suggestions, "检查网络 QoS 设置")
		suggestions = append(suggestions, "考虑使用 TCP 传输替代 UDP")
	}

	switch alert.NodeType {
	case models.NodeTypePusher:
		suggestions = append(suggestions, "重启推流软件或设备")
		suggestions = append(suggestions, "检查推流端 CPU/内存占用")
	case models.NodeTypeEdge:
		suggestions = append(suggestions, "检查边缘节点负载情况")
		suggestions = append(suggestions, "考虑扩容边缘节点")
	case models.NodeTypeOrigin:
		suggestions = append(suggestions, "检查源站服务器性能")
		suggestions = append(suggestions, "优化源站出站带宽")
	case models.NodeTypePlayer:
		suggestions = append(suggestions, "建议播放端检查本地网络")
		suggestions = append(suggestions, "考虑切换到其他播放线路")
	}

	return suggestions
}

func (de *DiagnosticEngine) generateMetricSuggestions(metric string, value float64) []string {
	var suggestions []string

	switch metric {
	case "bitrate":
		suggestions = append(suggestions, "码率过低，可能导致画面质量下降")
		suggestions = append(suggestions, "建议检查编码器设置或网络带宽")
	case "packet_loss":
		suggestions = append(suggestions, "存在网络丢包，可能引起卡顿")
		suggestions = append(suggestions, "建议检查网络连接质量")
	case "latency":
		suggestions = append(suggestions, "延迟过高，影响实时体验")
		suggestions = append(suggestions, "建议优化网络路由")
	case "jitter":
		suggestions = append(suggestions, "抖动较大，可能导致画面不流畅")
		suggestions = append(suggestions, "建议增加缓冲或使用更稳定的网络")
	}

	return suggestions
}
