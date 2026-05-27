package alerter

import (
	"fmt"
	"log"
	"sync"
	"time"
	"live-monitor/config"
	"live-monitor/internal/models"
	"live-monitor/pkg/utils"
)

type Alerter struct {
	mu           sync.RWMutex
	alerts       []models.Alert
	metricsChan  <-chan models.MetricData
	rules        []models.AlertRule
	isRunning    bool
}

func NewAlerter(metricsChan <-chan models.MetricData) *Alerter {
	rules := config.AppConfig.Alert.Rules
	for i := range rules {
		rules[i].ID = utils.GenerateID()
		rules[i].Enabled = true
	}

	return &Alerter{
		alerts:      make([]models.Alert, 0),
		metricsChan: metricsChan,
		rules:       rules,
	}
}

func (a *Alerter) Start() {
	if a.isRunning {
		return
	}
	a.isRunning = true
	log.Println("Alerter started")

	go func() {
		for metric := range a.metricsChan {
			if !a.isRunning {
				break
			}
			a.checkRules(metric)
		}
	}()
}

func (a *Alerter) Stop() {
	a.isRunning = false
	log.Println("Alerter stopped")
}

func (a *Alerter) checkRules(metric models.MetricData) {
	for _, rule := range a.rules {
		if !rule.Enabled {
			continue
		}

		var value float64
		switch rule.Metric {
		case "bitrate":
			value = metric.Bitrate
		case "packet_loss":
			value = metric.PacketLoss
		case "latency":
			value = metric.Latency
		case "jitter":
			value = metric.Jitter
		default:
			continue
		}

		if a.evaluateRule(value, rule) {
			alert := models.Alert{
				ID:        utils.GenerateID(),
				StreamID:  metric.StreamID,
				NodeID:    metric.NodeID,
				NodeType:  metric.NodeType,
				Metric:    rule.Metric,
				Value:     value,
				Threshold: rule.Threshold,
				Severity:  rule.Severity,
				Message:   a.generateMessage(metric, rule, value),
				Timestamp: time.Now(),
				Resolved:  false,
			}
			a.AddAlert(alert)
		}
	}
}

func (a *Alerter) evaluateRule(value float64, rule models.AlertRule) bool {
	switch rule.Operator {
	case ">":
		return value > rule.Threshold
	case "<":
		return value < rule.Threshold
	case ">=":
		return value >= rule.Threshold
	case "<=":
		return value <= rule.Threshold
	case "==":
		return value == rule.Threshold
	default:
		return false
	}
}

func (a *Alerter) generateMessage(metric models.MetricData, rule models.AlertRule, value float64) string {
	metricNames := map[string]string{
		"bitrate":     "码率",
		"packet_loss": "丢包率",
		"latency":     "延迟",
		"jitter":      "抖动",
	}
	nodeTypeNames := map[models.NodeType]string{
		models.NodeTypePusher: "推流端",
		models.NodeTypeEdge:   "边缘节点",
		models.NodeTypeOrigin: "源站",
		models.NodeTypePlayer: "播放端",
	}

	return fmt.Sprintf("%s[%s] %s异常: 当前值%.2f, 阈值%.2f",
		nodeTypeNames[metric.NodeType],
		metric.NodeID,
		metricNames[rule.Metric],
		value,
		rule.Threshold,
	)
}

func (a *Alerter) AddAlert(alert models.Alert) {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, existing := range a.alerts {
		if existing.StreamID == alert.StreamID &&
			existing.NodeID == alert.NodeID &&
			existing.Metric == alert.Metric &&
			!existing.Resolved {
			if alert.Timestamp.Sub(existing.Timestamp) < 30*time.Second {
				return
			}
		}
	}

	log.Printf("ALERT [%s]: %s", alert.Severity, alert.Message)
	a.alerts = append(a.alerts, alert)

	if len(a.alerts) > 1000 {
		a.alerts = a.alerts[len(a.alerts)-1000:]
	}
}

func (a *Alerter) GetAlerts(streamID string, limit int) []models.Alert {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var result []models.Alert
	for i := len(a.alerts) - 1; i >= 0; i-- {
		alert := a.alerts[i]
		if streamID == "" || alert.StreamID == streamID {
			result = append(result, alert)
			if limit > 0 && len(result) >= limit {
				break
			}
		}
	}
	return result
}

func (a *Alerter) ResolveAlert(alertID string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	for i := range a.alerts {
		if a.alerts[i].ID == alertID {
			a.alerts[i].Resolved = true
			return true
		}
	}
	return false
}

func (a *Alerter) GetRules() []models.AlertRule {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.rules
}

func (a *Alerter) UpdateRule(ruleID string, enabled bool) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	for i := range a.rules {
		if a.rules[i].ID == ruleID {
			a.rules[i].Enabled = enabled
			return true
		}
	}
	return false
}
