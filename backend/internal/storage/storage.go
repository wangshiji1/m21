package storage

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
	"live-monitor/config"
	"live-monitor/internal/models"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"
	"golang.org/x/time/rate"
)

type CacheEntry struct {
	data      []map[string]interface{}
	timestamp time.Time
}

type Storage struct {
	client   influxdb2.Client
	writeAPI api.WriteAPI
	queryAPI api.QueryAPI
	bucket   string
	org      string
	cache    map[string]CacheEntry
	cacheMu  sync.RWMutex
	limiter  *rate.Limiter
	queryTimeout time.Duration
}

func NewStorage() *Storage {
	cfg := config.AppConfig.InfluxDB
	client := influxdb2.NewClient(cfg.Addr, cfg.Token)

	return &Storage{
		client:   client,
		writeAPI: client.WriteAPI(cfg.Org, cfg.Bucket),
		queryAPI: client.QueryAPI(cfg.Org),
		bucket:   cfg.Bucket,
		org:      cfg.Org,
		cache:    make(map[string]CacheEntry),
		limiter:  rate.NewLimiter(rate.Every(100*time.Millisecond), 5),
		queryTimeout: 30 * time.Second,
	}
}

func (s *Storage) Start() {
	errorsCh := s.writeAPI.Errors()
	go func() {
		for err := range errorsCh {
			log.Printf("InfluxDB write error: %v", err)
		}
	}()

	go s.cleanupCache()

	log.Println("Storage started with rate limiting and caching")
}

func (s *Storage) Stop() {
	s.writeAPI.Flush()
	s.client.Close()
	log.Println("Storage stopped")
}

func (s *Storage) cleanupCache() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		s.cacheMu.Lock()
		for key, entry := range s.cache {
			if time.Since(entry.timestamp) > 5*time.Minute {
				delete(s.cache, key)
			}
		}
		s.cacheMu.Unlock()
	}
}

func (s *Storage) getCache(key string) ([]map[string]interface{}, bool) {
	s.cacheMu.RLock()
	defer s.cacheMu.RUnlock()
	entry, ok := s.cache[key]
	if !ok {
		return nil, false
	}
	if time.Since(entry.timestamp) > 5*time.Minute {
		return nil, false
	}
	return entry.data, true
}

func (s *Storage) setCache(key string, data []map[string]interface{}) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	s.cache[key] = CacheEntry{
		data:      data,
		timestamp: time.Now(),
	}
	if len(s.cache) > 1000 {
		for k := range s.cache {
			delete(s.cache, k)
			break
		}
	}
}

func (s *Storage) getOptimalAggregation(start, end time.Time) string {
	duration := end.Sub(start)
	switch {
	case duration <= 15*time.Minute:
		return "1m"
	case duration <= 1*time.Hour:
		return "5m"
	case duration <= 6*time.Hour:
		return "15m"
	case duration <= 24*time.Hour:
		return "1h"
	case duration <= 7*24*time.Hour:
		return "6h"
	default:
		return "1d"
	}
}

func (s *Storage) WriteMetric(metric models.MetricData) {
	p := influxdb2.NewPoint(
		"live_metrics",
		map[string]string{
			"stream_id": metric.StreamID,
			"node_id":   metric.NodeID,
			"node_type": string(metric.NodeType),
		},
		map[string]interface{}{
			"bitrate":      metric.Bitrate,
			"packet_loss":  metric.PacketLoss,
			"latency":      metric.Latency,
			"jitter":       metric.Jitter,
			"cpu_usage":    metric.CPUUsage,
			"memory_usage": metric.MemoryUsage,
			"network_in":   metric.NetworkIn,
			"network_out":  metric.NetworkOut,
		},
		metric.Timestamp,
	)
	s.writeAPI.WritePoint(p)
}

func (s *Storage) WriteAlert(alert models.Alert) {
	p := influxdb2.NewPoint(
		"alerts",
		map[string]string{
			"stream_id":  alert.StreamID,
			"node_id":    alert.NodeID,
			"node_type":  string(alert.NodeType),
			"severity":   alert.Severity,
			"metric":     alert.Metric,
		},
		map[string]interface{}{
			"value":     alert.Value,
			"threshold": alert.Threshold,
			"message":   alert.Message,
			"resolved":  alert.Resolved,
		},
		alert.Timestamp,
	)
	s.writeAPI.WritePoint(p)
}

func (s *Storage) QueryMetrics(streamID, nodeID string, start, end time.Time) ([]models.MetricData, error) {
	if !s.limiter.Allow() {
		return nil, fmt.Errorf("query rate limit exceeded, please try again later")
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.queryTimeout)
	defer cancel()

	fluxQuery := fmt.Sprintf(`
		from(bucket: "%s")
			|> range(start: %d, stop: %d)
			|> filter(fn: (r) => r._measurement == "live_metrics")
			|> filter(fn: (r) => r.stream_id == "%s")
			%s
			|> pivot(rowKey:["_time"], columnKey: ["_field"], valueColumn: "_value")
			|> keep(columns: ["_time", "stream_id", "node_id", "node_type", "bitrate", "packet_loss", "latency", "jitter"])
			|> limit(n: 10000)
			|> sort(columns: ["_time"])
	`, s.bucket, start.Unix(), end.Unix(), streamID, s.nodeFilter(nodeID))

	result, err := s.queryAPI.Query(ctx, fluxQuery)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer result.Close()

	var metrics []models.MetricData
	for result.Next() {
		record := result.Record()
		metric := models.MetricData{
			StreamID:   record.ValueByKey("stream_id").(string),
			NodeID:     record.ValueByKey("node_id").(string),
			NodeType:   models.NodeType(record.ValueByKey("node_type").(string)),
			Timestamp:  record.Time(),
			Bitrate:    getFloat(record.ValueByKey("bitrate")),
			PacketLoss: getFloat(record.ValueByKey("packet_loss")),
			Latency:    getFloat(record.ValueByKey("latency")),
			Jitter:     getFloat(record.ValueByKey("jitter")),
		}
		metrics = append(metrics, metric)
	}

	if result.Err() != nil {
		return nil, result.Err()
	}

	return metrics, nil
}

func (s *Storage) QueryAggregatedMetrics(streamID, nodeID, aggregation string, start, end time.Time) ([]map[string]interface{}, error) {
	if !s.limiter.Allow() {
		return nil, fmt.Errorf("query rate limit exceeded, please try again later")
	}

	duration := end.Sub(start)
	if duration > 30*24*time.Hour {
		return nil, fmt.Errorf("time range too large (max 30 days), please narrow your search")
	}

	cacheKey := fmt.Sprintf("%s_%s_%s_%d_%d", streamID, nodeID, aggregation, start.Unix(), end.Unix())
	if cached, ok := s.getCache(cacheKey); ok {
		return cached, nil
	}

	optimalAgg := aggregation
	if optimalAgg == "" || optimalAgg == "auto" {
		optimalAgg = s.getOptimalAggregation(start, end)
	}

	maxPoints := 500
	if duration > 24*time.Hour {
		maxPoints = 300
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.queryTimeout)
	defer cancel()

	fluxQuery := fmt.Sprintf(`
		from(bucket: "%s")
			|> range(start: %d, stop: %d)
			|> filter(fn: (r) => r._measurement == "live_metrics")
			|> filter(fn: (r) => r.stream_id == "%s")
			%s
			|> aggregateWindow(every: %s, fn: mean, createEmpty: false)
			|> pivot(rowKey:["_time"], columnKey: ["_field"], valueColumn: "_value")
			|> keep(columns: ["_time", "bitrate", "packet_loss", "latency", "jitter"])
			|> limit(n: %d)
			|> sort(columns: ["_time"])
	`, s.bucket, start.Unix(), end.Unix(), streamID, s.nodeFilter(nodeID), optimalAgg, maxPoints)

	result, err := s.queryAPI.Query(ctx, fluxQuery)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer result.Close()

	var data []map[string]interface{}
	for result.Next() {
		record := result.Record()
		row := make(map[string]interface{})
		row["time"] = record.Time()
		row["bitrate"] = getFloat(record.ValueByKey("bitrate"))
		row["packet_loss"] = getFloat(record.ValueByKey("packet_loss"))
		row["latency"] = getFloat(record.ValueByKey("latency"))
		row["jitter"] = getFloat(record.ValueByKey("jitter"))
		data = append(data, row)
	}

	if result.Err() != nil {
		return nil, result.Err()
	}

	s.setCache(cacheKey, data)

	return data, nil
}

func (s *Storage) QueryWithDownsampling(streamID, nodeID string, start, end time.Time) ([]map[string]interface{}, string, error) {
	optimalAgg := s.getOptimalAggregation(start, end)
	data, err := s.QueryAggregatedMetrics(streamID, nodeID, optimalAgg, start, end)
	return data, optimalAgg, err
}

func (s *Storage) nodeFilter(nodeID string) string {
	if nodeID == "" || nodeID == "all" {
		return ""
	}
	return fmt.Sprintf(`|> filter(fn: (r) => r.node_id == "%s")`, nodeID)
}

func getFloat(v interface{}) float64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case int64:
		return float64(val)
	case int:
		return float64(val)
	default:
		return 0
	}
}
