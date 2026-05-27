package scorer

import (
	"math"
	"sync"
	"time"
	"live-monitor/internal/models"
	"live-monitor/pkg/utils"
)

type MetricRule struct {
	Weight   float64
	MaxGood  float64
	MaxOk    float64
	Inverted bool
}

type QualityScorer struct {
	mu           sync.RWMutex
	metricRules  map[string]MetricRule
	nodeWeights  map[models.NodeType]float64
	latestScores map[string]models.QualityScore
}

func NewQualityScorer() *QualityScorer {
	return &QualityScorer{
		metricRules: map[string]MetricRule{
			"bitrate": {
				Weight:   0.30,
				MaxGood:  2000,
				MaxOk:    500,
				Inverted: false,
			},
			"packet_loss": {
				Weight:   0.35,
				MaxGood:  1,
				MaxOk:    5,
				Inverted: true,
			},
			"latency": {
				Weight:   0.25,
				MaxGood:  100,
				MaxOk:    300,
				Inverted: true,
			},
			"jitter": {
				Weight:   0.10,
				MaxGood:  20,
				MaxOk:    50,
				Inverted: true,
			},
		},
		nodeWeights: map[models.NodeType]float64{
			models.NodeTypePusher: 0.25,
			models.NodeTypeEdge:   0.30,
			models.NodeTypeOrigin: 0.25,
			models.NodeTypePlayer: 0.20,
		},
		latestScores: make(map[string]models.QualityScore),
	}
}

func (qs *QualityScorer) calculateMetricScore(metric string, value float64) (float64, string) {
	rule := qs.metricRules[metric]

	var score float64
	if rule.Inverted {
		if value <= rule.MaxGood {
			score = 100
		} else if value <= rule.MaxOk {
			ratio := (rule.MaxOk - value) / (rule.MaxOk - rule.MaxGood)
			score = 60 + ratio*40
		} else {
			score = math.Max(0, 60 - (value-rule.MaxOk)/(rule.MaxOk)*60)
		}
	} else {
		if value >= rule.MaxGood {
			score = 100
		} else if value >= rule.MaxOk {
			ratio := (value - rule.MaxOk) / (rule.MaxGood - rule.MaxOk)
			score = 60 + ratio*40
		} else {
			score = math.Max(0, 60 * value / rule.MaxOk)
		}
	}

	score = utils.RoundFloat(score, 1)

	var grade string
	switch {
	case score >= 90:
		grade = "优秀"
	case score >= 80:
		grade = "良好"
	case score >= 70:
		grade = "中等"
	case score >= 60:
		grade = "及格"
	default:
		grade = "较差"
	}

	return score, grade
}

func (qs *QualityScorer) getMetricIssues(metric string, value float64, score float64) []string {
	var issues []string

	if score < 60 {
		switch metric {
		case "bitrate":
			issues = append(issues, "码率过低，可能导致画面模糊")
		case "packet_loss":
			issues = append(issues, "丢包严重，可能出现卡顿、花屏")
		case "latency":
			issues = append(issues, "延迟过高，影响直播实时性")
		case "jitter":
			issues = append(issues, "抖动过大，画面可能不流畅")
		}
	} else if score < 80 {
		switch metric {
		case "bitrate":
			issues = append(issues, "码率偏低，建议检查编码器配置")
		case "packet_loss":
			issues = append(issues, "存在一定丢包，注意网络稳定性")
		case "latency":
			issues = append(issues, "延迟略高，可优化网络路径")
		case "jitter":
			issues = append(issues, "抖动偏高，建议开启缓冲")
		}
	}

	return issues
}

func (qs *QualityScorer) CalculateNodeScore(metric models.MetricData) models.NodeScore {
	metricScores := make(map[string]float64)
	var issues []string

	bitrateScore, _ := qs.calculateMetricScore("bitrate", metric.Bitrate)
	metricScores["bitrate"] = bitrateScore
	issues = append(issues, qs.getMetricIssues("bitrate", metric.Bitrate, bitrateScore)...)

	packetLossScore, _ := qs.calculateMetricScore("packet_loss", metric.PacketLoss)
	metricScores["packet_loss"] = packetLossScore
	issues = append(issues, qs.getMetricIssues("packet_loss", metric.PacketLoss, packetLossScore)...)

	latencyScore, _ := qs.calculateMetricScore("latency", metric.Latency)
	metricScores["latency"] = latencyScore
	issues = append(issues, qs.getMetricIssues("latency", metric.Latency, latencyScore)...)

	jitterScore, _ := qs.calculateMetricScore("jitter", metric.Jitter)
	metricScores["jitter"] = jitterScore
	issues = append(issues, qs.getMetricIssues("jitter", metric.Jitter, jitterScore)...)

	totalScore := 0.0
	for metric, score := range metricScores {
		rule := qs.metricRules[metric]
		totalScore += score * rule.Weight
	}

	totalScore = utils.RoundFloat(totalScore, 1)

	var grade string
	switch {
	case totalScore >= 90:
		grade = "优秀"
	case totalScore >= 80:
		grade = "良好"
	case totalScore >= 70:
		grade = "中等"
	case totalScore >= 60:
		grade = "及格"
	default:
		grade = "较差"
	}

	return models.NodeScore{
		NodeID:      metric.NodeID,
		NodeType:    metric.NodeType,
		Score:       totalScore,
		Grade:       grade,
		MetricScore: metricScores,
		Issues:      issues,
	}
}

func (qs *QualityScorer) CalculateStreamScore(streamID string, metrics []models.MetricData) models.QualityScore {
	nodeScores := make(map[string]models.NodeScore)
	var totalScore float64
	var totalWeight float64
	var allIssues []string

	for _, metric := range metrics {
		nodeScore := qs.CalculateNodeScore(metric)
		nodeScores[metric.NodeID] = nodeScore

		weight := qs.nodeWeights[metric.NodeType]
		totalScore += nodeScore.Score * weight
		totalWeight += weight

		allIssues = append(allIssues, nodeScore.Issues...)
	}

	var overallScore float64
	if totalWeight > 0 {
		overallScore = utils.RoundFloat(totalScore/totalWeight, 1)
	}

	var grade string
	switch {
	case overallScore >= 90:
		grade = "优秀"
	case overallScore >= 80:
		grade = "良好"
	case overallScore >= 70:
		grade = "中等"
	case overallScore >= 60:
		grade = "及格"
	default:
		grade = "较差"
	}

	var recommendations []string
	if overallScore < 80 {
		recommendations = append(recommendations, "建议检查整体链路网络状况")
	}
	if overallScore < 70 {
		recommendations = append(recommendations, "考虑升级带宽或优化编码参数")
	}
	recommendations = append(recommendations, allIssues...)

	seen := make(map[string]bool)
	uniqueRecs := make([]string, 0)
	for _, r := range recommendations {
		if !seen[r] {
			seen[r] = true
			uniqueRecs = append(uniqueRecs, r)
		}
	}

	score := models.QualityScore{
		StreamID:       streamID,
		OverallScore:   overallScore,
		Grade:          grade,
		NodeScores:     nodeScores,
		Timestamp:      time.Now(),
		Recommendations: uniqueRecs,
	}

	qs.mu.Lock()
	qs.latestScores[streamID] = score
	qs.mu.Unlock()

	return score
}

func (qs *QualityScorer) GetLatestScore(streamID string) (models.QualityScore, bool) {
	qs.mu.RLock()
	defer qs.mu.RUnlock()
	score, ok := qs.latestScores[streamID]
	return score, ok
}

func (qs *QualityScorer) GetAllScores() map[string]models.QualityScore {
	qs.mu.RLock()
	defer qs.mu.RUnlock()
	result := make(map[string]models.QualityScore)
	for k, v := range qs.latestScores {
		result[k] = v
	}
	return result
}
