package collector

import (
	"log"
	"math"
	"math/rand"
	"sync"
	"time"
	"live-monitor/config"
	"live-monitor/internal/models"
	"live-monitor/pkg/utils"
)

type MetricSample struct {
	Timestamp time.Time
	Bitrate   float64
	Latency   float64
	PacketLoss float64
	Jitter    float64
}

type Collector struct {
	mu           sync.RWMutex
	metricsChan  chan<- models.MetricData
	alertChan    chan<- models.MetricData
	peakChan     chan<- models.MetricData
	latestData   map[string]models.MetricData
	historyData  map[string][]MetricSample
	smoothedData map[string]MetricSample
	isRunning    bool
	interval     time.Duration
	highFreqTicker *time.Ticker
	peakDetector *PeakDetector
}

type PeakDetector struct {
	threshold    float64
	windowSize   int
	history      map[string][]float64
	mu           sync.Mutex
}

func NewPeakDetector(threshold float64, windowSize int) *PeakDetector {
	return &PeakDetector{
		threshold:  threshold,
		windowSize: windowSize,
		history:    make(map[string][]float64),
	}
}

func (pd *PeakDetector) IsPeak(key string, value float64) bool {
	pd.mu.Lock()
	defer pd.mu.Unlock()

	history := pd.history[key]
	if len(history) < 2 {
		pd.history[key] = append(history, value)
		return false
	}

	avg := 0.0
	for _, v := range history {
		avg += v
	}
	avg /= float64(len(history))

	change := math.Abs(value - avg) / (avg + 1e-9)
	isPeak := change > pd.threshold

	pd.history[key] = append(history, value)
	if len(pd.history[key]) > pd.windowSize {
		pd.history[key] = pd.history[key][1:]
	}

	return isPeak
}

func NewCollector(metricsChan, alertChan, peakChan chan<- models.MetricData) *Collector {
	interval := time.Duration(config.AppConfig.Collector.IntervalSeconds) * time.Second
	return &Collector{
		metricsChan:  metricsChan,
		alertChan:    alertChan,
		peakChan:     peakChan,
		latestData:   make(map[string]models.MetricData),
		historyData:  make(map[string][]MetricSample),
		smoothedData: make(map[string]MetricSample),
		interval:     interval,
		peakDetector: NewPeakDetector(0.3, 10),
	}
}

func (c *Collector) Start() {
	if c.isRunning {
		return
	}
	c.isRunning = true
	log.Println("Collector started with peak detection and smoothing")

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.highFreqTicker = time.NewTicker(500 * time.Millisecond)
	go c.highFrequencySampling()

	for range ticker.C {
		if !c.isRunning {
			break
		}
		c.collectMetrics()
	}
}

func (c *Collector) highFrequencySampling() {
	log.Println("High-frequency sampling started (2Hz for peak detection)")
	for range c.highFreqTicker.C {
		if !c.isRunning {
			log.Println("High-frequency sampling stopped")
			return
		}
		c.samplePeaks()
	}
}

func (c *Collector) samplePeaks() {
	streams := config.GetStreams()
	for _, stream := range streams {
		for _, node := range stream.Nodes {
			if node.Type != models.NodeTypePusher {
				continue
			}
			key := stream.ID + "_" + node.ID
			sample := c.simulateMetric(stream.ID, node)

			c.mu.Lock()
			c.historyData[key] = append(c.historyData[key], MetricSample{
				Timestamp:  time.Now(),
				Bitrate:    sample.Bitrate,
				Latency:    sample.Latency,
				PacketLoss: sample.PacketLoss,
				Jitter:     sample.Jitter,
			})

			maxHistory := 60
			if len(c.historyData[key]) > maxHistory {
				c.historyData[key] = c.historyData[key][len(c.historyData[key])-maxHistory:]
			}
			c.mu.Unlock()

			if c.peakDetector.IsPeak(key+"_bitrate", sample.Bitrate) {
				log.Printf("PEAK DETECTED: %s bitrate=%.2f Kbps", key, sample.Bitrate)
				peakMetric := sample
				peakMetric.Timestamp = time.Now()
				if c.peakChan != nil {
					c.peakChan <- peakMetric
				}
			}
		}
	}
}

func (c *Collector) Stop() {
	c.isRunning = false
	if c.highFreqTicker != nil {
		c.highFreqTicker.Stop()
	}
	log.Println("Collector stopped")
}

func (c *Collector) collectMetrics() {
	streams := config.GetStreams()
	var wg sync.WaitGroup

	for _, stream := range streams {
		for _, node := range stream.Nodes {
			wg.Add(1)
			go func(s models.Stream, n models.Node) {
				defer wg.Done()
				metric := c.collectAndSmooth(s.ID, n)
				key := s.ID + "_" + n.ID

				c.mu.Lock()
				c.latestData[key] = metric
				c.mu.Unlock()

				c.metricsChan <- metric
				c.alertChan <- metric
			}(stream, node)
		}
	}
	wg.Wait()
}

func (c *Collector) collectAndSmooth(streamID string, node models.Node) models.MetricData {
	raw := c.simulateMetric(streamID, node)
	key := streamID + "_" + node.ID

	c.mu.RLock()
	history := c.historyData[key]
	c.mu.RUnlock()

	if len(history) >= 5 {
		smoothed := c.smoothWithHistory(raw, history)
		return smoothed
	}

	return raw
}

func (c *Collector) smoothWithHistory(raw models.MetricData, history []MetricSample) models.MetricData {
	windowSize := 5
	if len(history) < windowSize {
		windowSize = len(history)
	}

	recent := history[len(history)-windowSize:]

	var sumBitrate, sumLatency, sumPacketLoss, sumJitter float64
	for _, s := range recent {
		sumBitrate += s.Bitrate
		sumLatency += s.Latency
		sumPacketLoss += s.PacketLoss
		sumJitter += s.Jitter
	}
	count := float64(windowSize)

	alpha := 0.3
	smoothed := models.MetricData{
		StreamID:    raw.StreamID,
		NodeID:      raw.NodeID,
		NodeType:    raw.NodeType,
		Timestamp:   raw.Timestamp,
		Bitrate:     utils.RoundFloat(alpha*raw.Bitrate + (1-alpha)*(sumBitrate/count), 2),
		PacketLoss:  utils.RoundFloat(alpha*raw.PacketLoss + (1-alpha)*(sumPacketLoss/count), 2),
		Latency:     utils.RoundFloat(alpha*raw.Latency + (1-alpha)*(sumLatency/count), 2),
		Jitter:      utils.RoundFloat(alpha*raw.Jitter + (1-alpha)*(sumJitter/count), 2),
		CPUUsage:    raw.CPUUsage,
		MemoryUsage: raw.MemoryUsage,
		NetworkIn:   raw.NetworkIn,
		NetworkOut:  raw.NetworkOut,
	}

	return smoothed
}

func (c *Collector) simulateMetric(streamID string, node models.Node) models.MetricData {
	baseBitrate := 2000.0
	baseLatency := 50.0
	basePacketLoss := 0.1
	baseJitter := 5.0

	switch node.Type {
	case models.NodeTypePusher:
		baseLatency = 30.0
		basePacketLoss = 0.05
	case models.NodeTypeEdge:
		baseBitrate = 1800.0
		baseLatency = 80.0
		basePacketLoss = 0.2
	case models.NodeTypeOrigin:
		baseBitrate = 2500.0
		baseLatency = 20.0
		basePacketLoss = 0.02
	case models.NodeTypePlayer:
		baseBitrate = 1500.0
		baseLatency = 150.0
		basePacketLoss = 0.5
		baseJitter = 10.0
	}

	anomalyChance := rand.Float64()
	if anomalyChance < 0.03 {
		baseBitrate *= 0.2
	} else if anomalyChance < 0.05 {
		baseBitrate *= 1.5
	} else if anomalyChance < 0.08 {
		basePacketLoss *= 10
		baseLatency *= 3
	}

	metric := models.MetricData{
		StreamID:    streamID,
		NodeID:      node.ID,
		NodeType:    node.Type,
		Timestamp:   time.Now(),
		Bitrate:     utils.RoundFloat(baseBitrate*(0.8+rand.Float64()*0.4), 2),
		PacketLoss:  utils.RoundFloat(basePacketLoss*(0.5+rand.Float64()), 2),
		Latency:     utils.RoundFloat(baseLatency*(0.7+rand.Float64()*0.6), 2),
		Jitter:      utils.RoundFloat(baseJitter*(0.5+rand.Float64()), 2),
		CPUUsage:    utils.RoundFloat(30+rand.Float64()*50, 2),
		MemoryUsage: utils.RoundFloat(40+rand.Float64()*40, 2),
		NetworkIn:   utils.RoundFloat(100+rand.Float64()*1000, 2),
		NetworkOut:  utils.RoundFloat(100+rand.Float64()*1000, 2),
	}

	return metric
}

func (c *Collector) GetLatestMetrics(streamID string) []models.MetricData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var result []models.MetricData
	for key, metric := range c.latestData {
		if metric.StreamID == streamID {
			_ = key
			result = append(result, metric)
		}
	}
	return result
}

func (c *Collector) GetAllLatestMetrics() map[string][]models.MetricData {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string][]models.MetricData)
	for _, metric := range c.latestData {
		result[metric.StreamID] = append(result[metric.StreamID], metric)
	}
	return result
}

func (c *Collector) GetLatestMetric(streamID, nodeID string) (models.MetricData, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	metric, ok := c.latestData[streamID+"_"+nodeID]
	return metric, ok
}

func (c *Collector) GetHighFrequencySamples(streamID, nodeID string) []MetricSample {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.historyData[streamID+"_"+nodeID]
}
