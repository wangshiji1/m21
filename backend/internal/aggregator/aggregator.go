package aggregator

import (
	"sync"
	"time"
	"live-monitor/internal/models"
	"live-monitor/pkg/utils"
)

type Aggregator struct {
	mu              sync.RWMutex
	rawData         map[string][]models.MetricData
	aggregatedData  map[string]models.AggregatedMetric
	windowSize      time.Duration
}

func NewAggregator(windowSize time.Duration) *Aggregator {
	return &Aggregator{
		rawData:        make(map[string][]models.MetricData),
		aggregatedData: make(map[string]models.AggregatedMetric),
		windowSize:     windowSize,
	}
}

func (a *Aggregator) AddMetric(metric models.MetricData) {
	a.mu.Lock()
	defer a.mu.Unlock()

	key := metric.StreamID + "_" + metric.NodeID
	a.rawData[key] = append(a.rawData[key], metric)

	cutoff := time.Now().Add(-a.windowSize)
	filtered := make([]models.MetricData, 0)
	for _, m := range a.rawData[key] {
		if m.Timestamp.After(cutoff) {
			filtered = append(filtered, m)
		}
	}
	a.rawData[key] = filtered

	if len(filtered) > 0 {
		aggregated := a.aggregate(filtered)
		a.aggregatedData[key] = aggregated
	}
}

func (a *Aggregator) aggregate(metrics []models.MetricData) models.AggregatedMetric {
	if len(metrics) == 0 {
		return models.AggregatedMetric{}
	}

	var (
		sumBitrate, sumPacketLoss, sumLatency, sumJitter float64
		maxBitrate, maxPacketLoss, maxLatency            float64
		minBitrate                                       = metrics[0].Bitrate
	)

	for _, m := range metrics {
		sumBitrate += m.Bitrate
		sumPacketLoss += m.PacketLoss
		sumLatency += m.Latency
		sumJitter += m.Jitter

		maxBitrate = utils.Max(maxBitrate, m.Bitrate)
		maxPacketLoss = utils.Max(maxPacketLoss, m.PacketLoss)
		maxLatency = utils.Max(maxLatency, m.Latency)
		minBitrate = utils.Min(minBitrate, m.Bitrate)
	}

	count := float64(len(metrics))
	first := metrics[0].Timestamp
	last := metrics[len(metrics)-1].Timestamp

	return models.AggregatedMetric{
		StreamID:       metrics[0].StreamID,
		NodeID:         metrics[0].NodeID,
		NodeType:       metrics[0].NodeType,
		TimeWindow:     utils.GetTimeWindow(first, last),
		AvgBitrate:     utils.RoundFloat(sumBitrate/count, 2),
		MaxBitrate:     utils.RoundFloat(maxBitrate, 2),
		MinBitrate:     utils.RoundFloat(minBitrate, 2),
		AvgPacketLoss:  utils.RoundFloat(sumPacketLoss/count, 2),
		MaxPacketLoss:  utils.RoundFloat(maxPacketLoss, 2),
		AvgLatency:     utils.RoundFloat(sumLatency/count, 2),
		MaxLatency:     utils.RoundFloat(maxLatency, 2),
		AvgJitter:      utils.RoundFloat(sumJitter/count, 2),
		StartTimestamp: first,
		EndTimestamp:   last,
	}
}

func (a *Aggregator) GetAggregated(streamID, nodeID string) (models.AggregatedMetric, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	agg, ok := a.aggregatedData[streamID+"_"+nodeID]
	return agg, ok
}

func (a *Aggregator) GetAllAggregated(streamID string) []models.AggregatedMetric {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var result []models.AggregatedMetric
	for key, agg := range a.aggregatedData {
		if agg.StreamID == streamID {
			_ = key
			result = append(result, agg)
		}
	}
	return result
}

func (a *Aggregator) GetRawMetrics(streamID, nodeID string, limit int) []models.MetricData {
	a.mu.RLock()
	defer a.mu.RUnlock()

	key := streamID + "_" + nodeID
	data := a.rawData[key]

	if limit <= 0 || limit >= len(data) {
		return data
	}
	return data[len(data)-limit:]
}
