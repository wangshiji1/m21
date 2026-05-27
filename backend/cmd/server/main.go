package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
	"live-monitor/config"
	"live-monitor/internal/aggregator"
	"live-monitor/internal/alerter"
	"live-monitor/internal/api"
	"live-monitor/internal/collector"
	"live-monitor/internal/diagnostic"
	"live-monitor/internal/models"
	"live-monitor/internal/reporter"
	"live-monitor/internal/scorer"
	"live-monitor/internal/storage"
)

func main() {
	configPath := "config/config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	if err := config.LoadConfig(configPath); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	metricsChan := make(chan models.MetricData, 1000)
	alertChan := make(chan models.MetricData, 100)
	peakChan := make(chan models.MetricData, 100)
	defer close(metricsChan)
	defer close(alertChan)
	defer close(peakChan)

	col := collector.NewCollector(metricsChan, alertChan, peakChan)
	agg := aggregator.NewAggregator(5 * time.Minute)
	alert := alerter.NewAlerter(alertChan)
	store := storage.NewStorage()
	scorer := scorer.NewQualityScorer()
	diagnostic := diagnostic.NewDiagnosticEngine()

	emailConfig := reporter.EmailConfig{
		Host:     getEnv("SMTP_HOST", ""),
		Port:     getEnvAsInt("SMTP_PORT", 587),
		Username: getEnv("SMTP_USER", ""),
		Password: getEnv("SMTP_PASSWORD", ""),
		From:     getEnv("SMTP_FROM", "noreply@live-monitor.com"),
	}
	rep := reporter.NewReporter(emailConfig)
	scheduler := reporter.NewReportScheduler(rep, scorer, agg, alert)

	go func() {
		for peak := range peakChan {
			log.Printf("PEAK: stream=%s node=%s bitrate=%.2f", peak.StreamID, peak.NodeID, peak.Bitrate)
			store.WriteMetric(peak)
		}
	}()

	go func() {
		for metric := range metricsChan {
			agg.AddMetric(metric)
			store.WriteMetric(metric)
		}
	}()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		for range ticker.C {
			streams := config.GetStreams()
			for _, s := range streams {
				metrics := col.GetLatestMetrics(s.ID)
				if len(metrics) > 0 {
					scorer.CalculateStreamScore(s.ID, metrics)
				}
			}
		}
	}()

	wsHub := api.NewWebSocketHub()
	handler := api.NewHandler(col, agg, alert, store, wsHub, scorer, diagnostic, scheduler)

	go wsHub.Run()

	broadcaster := api.NewMetricsBroadcaster(wsHub, col.GetAllLatestMetrics, 2*time.Second)
	broadcaster.Start()

	scheduler.Start()
	col.Start()
	alert.Start()
	store.Start()

	r := api.SetupRouter(handler)

	go func() {
		port := config.AppConfig.Server.Port
		log.Printf("Server starting on port %d...", port)
		if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
	col.Stop()
	alert.Stop()
	store.Stop()
	scheduler.Stop()
	log.Println("Shutdown complete")
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := fmt.Sscanf(value, "%d", &defaultValue); err == nil {
			_ = intValue
		}
	}
	return defaultValue
}
