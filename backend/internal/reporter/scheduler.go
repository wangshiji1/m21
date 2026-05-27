package reporter

import (
	"log"
	"sync"
	"time"
	"live-monitor/internal/aggregator"
	"live-monitor/internal/alerter"
	"live-monitor/internal/models"
	"live-monitor/internal/scorer"
	"live-monitor/pkg/utils"

	"github.com/robfig/cron/v3"
)

type ReportScheduler struct {
	cron        *cron.Cron
	reporter    *Reporter
	scorer      *scorer.QualityScorer
	aggregator  *aggregator.Aggregator
	alerter     *alerter.Alerter
	configs     map[string]models.ReportConfig
	mu          sync.RWMutex
}

func NewReportScheduler(reporter *Reporter, scorer *scorer.QualityScorer, agg *aggregator.Aggregator, alerter *alerter.Alerter) *ReportScheduler {
	return &ReportScheduler{
		cron:       cron.New(cron.WithSeconds()),
		reporter:   reporter,
		scorer:     scorer,
		aggregator: agg,
		alerter:    alerter,
		configs:    make(map[string]models.ReportConfig),
	}
}

func (rs *ReportScheduler) Start() {
	rs.cron.Start()
	log.Println("Report scheduler started")
}

func (rs *ReportScheduler) Stop() {
	rs.cron.Stop()
	log.Println("Report scheduler stopped")
}

func (rs *ReportScheduler) AddReportConfig(config models.ReportConfig) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	config.ID = utils.GenerateID()
	rs.configs[config.ID] = config

	if config.Enabled {
		_, err := rs.cron.AddFunc(config.CronExpression, func() {
			rs.ExecuteReport(config.ID)
		})
		if err != nil {
			delete(rs.configs, config.ID)
			return err
		}
		log.Printf("Report schedule added: %s, cron: %s", config.Name, config.CronExpression)
	}

	return nil
}

func (rs *ReportScheduler) ExecuteReport(configID string) {
	rs.mu.RLock()
	config, ok := rs.configs[configID]
	rs.mu.RUnlock()

	if !ok {
		log.Printf("Report config %s not found", configID)
		return
	}

	log.Printf("Executing report: %s", config.Name)

	end := time.Now()
	start := end.Add(-24 * time.Hour)

	for _, streamID := range config.StreamIDs {
		reportData, err := rs.buildReportData(config, streamID, start, end)
		if err != nil {
			log.Printf("Build report data failed: %v", err)
			continue
		}

		var reportPath string
		switch config.Format {
		case "json":
			reportPath, err = rs.reporter.GenerateJSONReport(reportData)
		default:
			reportPath, err = rs.reporter.GenerateReport(reportData)
		}

		if err != nil {
			log.Printf("Generate report failed: %v", err)
			continue
		}

		log.Printf("Report generated: %s", reportPath)

		if len(config.EmailReceivers) > 0 {
			subject := "【直播监控报表】" + reportData.StreamName + " " + end.Format("2006-01-02")
			body := rs.reporter.GenerateReportEmailBody(reportData)
			err := rs.reporter.SendEmail(config.EmailReceivers, subject, body, []string{reportPath})
			if err != nil {
				log.Printf("Send email failed: %v", err)
			}
		}

		rs.mu.Lock()
		now := time.Now()
		config.LastSentTime = &now
		rs.configs[configID] = config
		rs.mu.Unlock()
	}
}

func (rs *ReportScheduler) buildReportData(config models.ReportConfig, streamID string, start, end time.Time) (models.ReportData, error) {
	aggs := rs.aggregator.GetAllAggregated(streamID)

	var avgBitrate, minBitrate, maxBitrate float64
	var avgPacketLoss, maxPacketLoss float64
	var avgLatency, maxLatency float64
	var avgJitter, maxJitter float64

	if len(aggs) > 0 {
		minBitrate = aggs[0].MinBitrate
		maxBitrate = aggs[0].MaxBitrate
		for _, agg := range aggs {
			avgBitrate += agg.AvgBitrate
			minBitrate = utils.Min(minBitrate, agg.MinBitrate)
			maxBitrate = utils.Max(maxBitrate, agg.MaxBitrate)

			avgPacketLoss += agg.AvgPacketLoss
			maxPacketLoss = utils.Max(maxPacketLoss, agg.MaxPacketLoss)

			avgLatency += agg.AvgLatency
			maxLatency = utils.Max(maxLatency, agg.MaxLatency)

			avgJitter += agg.AvgJitter
			maxJitter = utils.Max(maxJitter, agg.MaxJitter)
		}

		count := float64(len(aggs))
		avgBitrate /= count
		avgPacketLoss /= count
		avgLatency /= count
		avgJitter /= count
	}

	alerts := rs.alerter.GetAlerts(streamID, 100)
	alertSummaries := make([]models.AlertSummary, 0, len(alerts))
	for _, a := range alerts {
		alertSummaries = append(alertSummaries, models.AlertSummary{
			ID:        a.ID,
			Severity:  a.Severity,
			Message:   a.Message,
			NodeID:    a.NodeID,
			NodeType:  a.NodeType,
			Timestamp: a.Timestamp,
		})
	}

	qualityScore, _ := rs.scorer.GetLatestScore(streamID)

	return models.ReportData{
		ReportID:   config.ID,
		ReportName: config.Name,
		StreamID:   streamID,
		StreamName: "直播流 " + streamID,
		StartDate:  start,
		EndDate:    end,
		QualityScore: qualityScore,
		KeyMetrics: models.ReportMetrics{
			AvgBitrate:    utils.RoundFloat(avgBitrate, 2),
			MinBitrate:    utils.RoundFloat(minBitrate, 2),
			MaxBitrate:    utils.RoundFloat(maxBitrate, 2),
			AvgPacketLoss: utils.RoundFloat(avgPacketLoss, 2),
			MaxPacketLoss: utils.RoundFloat(maxPacketLoss, 2),
			AvgLatency:    utils.RoundFloat(avgLatency, 2),
			MaxLatency:    utils.RoundFloat(maxLatency, 2),
			AvgJitter:     utils.RoundFloat(avgJitter, 2),
			MaxJitter:     utils.RoundFloat(maxJitter, 2),
		},
		Alerts:      alertSummaries,
		GeneratedAt: time.Now(),
	}, nil
}

func (rs *ReportScheduler) GetAllConfigs() []models.ReportConfig {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	configs := make([]models.ReportConfig, 0, len(rs.configs))
	for _, c := range rs.configs {
		configs = append(configs, c)
	}
	return configs
}

func (rs *ReportScheduler) GetConfig(id string) (models.ReportConfig, bool) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()
	c, ok := rs.configs[id]
	return c, ok
}

func (rs *ReportScheduler) DeleteConfig(id string) bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if _, ok := rs.configs[id]; ok {
		delete(rs.configs, id)
		return true
	}
	return false
}

func (rs *ReportScheduler) UpdateConfig(config models.ReportConfig) bool {
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if _, ok := rs.configs[config.ID]; ok {
		rs.configs[config.ID] = config
		return true
	}
	return false
}
