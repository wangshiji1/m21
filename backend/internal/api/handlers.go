package api

import (
	"net/http"
	"strconv"
	"time"
	"live-monitor/config"
	"live-monitor/internal/aggregator"
	"live-monitor/internal/alerter"
	"live-monitor/internal/collector"
	"live-monitor/internal/diagnostic"
	"live-monitor/internal/models"
	"live-monitor/internal/reporter"
	"live-monitor/internal/scorer"
	"live-monitor/internal/storage"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	collector  *collector.Collector
	aggregator *aggregator.Aggregator
	alerter    *alerter.Alerter
	storage    *storage.Storage
	wsHub      *WebSocketHub
	scorer     *scorer.QualityScorer
	diagnostic *diagnostic.DiagnosticEngine
	reporter   *reporter.ReportScheduler
}

func NewHandler(c *collector.Collector, a *aggregator.Aggregator, al *alerter.Alerter, s *storage.Storage, ws *WebSocketHub, sc *scorer.QualityScorer, d *diagnostic.DiagnosticEngine, r *reporter.ReportScheduler) *Handler {
	return &Handler{
		collector:  c,
		aggregator: a,
		alerter:    al,
		storage:    s,
		wsHub:      ws,
		scorer:     sc,
		diagnostic: d,
		reporter:   r,
	}
}

func SetupRouter(h *Handler) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		api.GET("/streams", h.GetStreams)
		api.GET("/streams/:id", h.GetStream)
		api.GET("/streams/:id/topology", h.GetTopology)
		api.GET("/streams/:id/metrics", h.GetStreamMetrics)
		api.GET("/streams/:id/metrics/latest", h.GetLatestMetrics)
		api.GET("/streams/:id/aggregated", h.GetAggregatedMetrics)
		api.GET("/streams/:id/alerts", h.GetAlerts)
		api.GET("/metrics/history", h.GetHistoryMetrics)

		api.GET("/alerts", h.GetAllAlerts)
		api.PUT("/alerts/:id/resolve", h.ResolveAlert)

		api.GET("/alert-rules", h.GetAlertRules)
		api.PUT("/alert-rules/:id", h.UpdateAlertRule)

		api.GET("/streams/:id/quality-score", h.GetQualityScore)
		api.GET("/quality-scores", h.GetAllQualityScores)

		api.GET("/streams/:id/diagnostic", h.GetDiagnostic)

		api.GET("/reports", h.GetReportConfigs)
		api.POST("/reports", h.CreateReportConfig)
		api.GET("/reports/:id", h.GetReportConfig)
		api.PUT("/reports/:id", h.UpdateReportConfig)
		api.DELETE("/reports/:id", h.DeleteReportConfig)
		api.POST("/reports/:id/execute", h.ExecuteReport)

		api.GET("/ws", h.wsHub.HandleWebSocket)
	}

	return r
}

func (h *Handler) GetStreams(c *gin.Context) {
	streams := config.GetStreams()
	c.JSON(http.StatusOK, gin.H{"streams": streams})
}

func (h *Handler) GetStream(c *gin.Context) {
	streamID := c.Param("id")
	streams := config.GetStreams()
	for _, s := range streams {
		if s.ID == streamID {
			c.JSON(http.StatusOK, gin.H{"stream": s})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "stream not found"})
}

func (h *Handler) GetTopology(c *gin.Context) {
	streamID := c.Param("id")
	streams := config.GetStreams()

	for _, s := range streams {
		if s.ID == streamID {
			links := buildLinks(s)
			c.JSON(http.StatusOK, gin.H{"topology": models.Topology{Stream: s, Links: links}})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "stream not found"})
}

func buildLinks(stream models.Stream) []models.Link {
	var links []models.Link

	var pusher, origin *models.Node
	var edges []models.Node
	var players []models.Node

	for i := range stream.Nodes {
		n := &stream.Nodes[i]
		switch n.Type {
		case models.NodeTypePusher:
			pusher = n
		case models.NodeTypeEdge:
			edges = append(edges, *n)
		case models.NodeTypeOrigin:
			origin = n
		case models.NodeTypePlayer:
			players = append(players, *n)
		}
	}

	if pusher != nil {
		for _, edge := range edges {
			links = append(links, models.Link{Source: pusher.ID, Target: edge.ID, Status: "normal"})
		}
	}

	for _, edge := range edges {
		if origin != nil {
			links = append(links, models.Link{Source: edge.ID, Target: origin.ID, Status: "normal"})
		}
	}

	if origin != nil {
		for _, player := range players {
			links = append(links, models.Link{Source: origin.ID, Target: player.ID, Status: "normal"})
		}
	}

	return links
}

func (h *Handler) GetStreamMetrics(c *gin.Context) {
	streamID := c.Param("id")
	metrics := h.collector.GetLatestMetrics(streamID)
	c.JSON(http.StatusOK, gin.H{"metrics": metrics})
}

func (h *Handler) GetLatestMetrics(c *gin.Context) {
	streamID := c.Param("id")
	nodeID := c.Query("node_id")

	if nodeID != "" {
		metric, ok := h.collector.GetLatestMetric(streamID, nodeID)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "metric not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"metric": metric})
		return
	}

	metrics := h.collector.GetLatestMetrics(streamID)
	c.JSON(http.StatusOK, gin.H{"metrics": metrics})
}

func (h *Handler) GetAggregatedMetrics(c *gin.Context) {
	streamID := c.Param("id")
	nodeID := c.Query("node_id")

	if nodeID != "" {
		agg, ok := h.aggregator.GetAggregated(streamID, nodeID)
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "aggregated metric not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"aggregated": agg})
		return
	}

	aggs := h.aggregator.GetAllAggregated(streamID)
	c.JSON(http.StatusOK, gin.H{"aggregated": aggs})
}

func (h *Handler) GetAlerts(c *gin.Context) {
	streamID := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	alerts := h.alerter.GetAlerts(streamID, limit)
	c.JSON(http.StatusOK, gin.H{"alerts": alerts})
}

func (h *Handler) GetAllAlerts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	alerts := h.alerter.GetAlerts("", limit)
	c.JSON(http.StatusOK, gin.H{"alerts": alerts})
}

func (h *Handler) ResolveAlert(c *gin.Context) {
	alertID := c.Param("id")
	if h.alerter.ResolveAlert(alertID) {
		c.JSON(http.StatusOK, gin.H{"message": "alert resolved"})
		return
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "alert not found"})
}

func (h *Handler) GetAlertRules(c *gin.Context) {
	rules := h.alerter.GetRules()
	c.JSON(http.StatusOK, gin.H{"rules": rules})
}

func (h *Handler) UpdateAlertRule(c *gin.Context) {
	ruleID := c.Param("id")
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if h.alerter.UpdateRule(ruleID, body.Enabled) {
		c.JSON(http.StatusOK, gin.H{"message": "rule updated"})
		return
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "rule not found"})
}

func (h *Handler) GetHistoryMetrics(c *gin.Context) {
	streamID := c.Query("stream_id")
	nodeID := c.Query("node_id")
	startStr := c.Query("start")
	endStr := c.Query("end")
	aggregation := c.DefaultQuery("aggregation", "auto")
	autoDownsample := c.DefaultQuery("auto_downsample", "true") == "true"

	if streamID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "stream_id is required"})
		return
	}

	var start, end time.Time
	var err error

	if startStr != "" {
		start, err = time.Parse(time.RFC3339, startStr)
		if err != nil {
			start = time.Now().Add(-1 * time.Hour)
		}
	} else {
		start = time.Now().Add(-1 * time.Hour)
	}

	if endStr != "" {
		end, err = time.Parse(time.RFC3339, endStr)
		if err != nil {
			end = time.Now()
		}
	} else {
		end = time.Now()
	}

	duration := end.Sub(start)
	if duration > 30*24*time.Hour {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "time range too large (max 30 days)",
			"max_days": 30,
			"requested_days": duration.Hours() / 24,
		})
		return
	}

	raw := c.Query("raw")
	if raw == "true" {
		if duration > 6*time.Hour {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "raw data query limited to 6 hours, use aggregated query for longer time ranges",
				"max_hours_raw": 6,
			})
			return
		}
		metrics, err := h.storage.QueryMetrics(streamID, nodeID, start, end)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"metrics": metrics,
			"start": start,
			"end": end,
			"count": len(metrics),
		})
		return
	}

	var data []map[string]interface{}
	var usedAggregation string

	if autoDownsample {
		data, usedAggregation, err = h.storage.QueryWithDownsampling(streamID, nodeID, start, end)
	} else {
		data, err = h.storage.QueryAggregatedMetrics(streamID, nodeID, aggregation, start, end)
		usedAggregation = aggregation
	}

	if err != nil {
		if err.Error() == "query rate limit exceeded, please try again later" {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"start": start,
		"end": end,
		"aggregation": usedAggregation,
		"count": len(data),
		"duration_seconds": duration.Seconds(),
	})
}

func (h *Handler) GetQualityScore(c *gin.Context) {
	streamID := c.Param("id")
	metrics := h.collector.GetLatestMetrics(streamID)

	if len(metrics) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "no metrics found for stream"})
		return
	}

	score := h.scorer.CalculateStreamScore(streamID, metrics)
	c.JSON(http.StatusOK, gin.H{"score": score})
}

func (h *Handler) GetAllQualityScores(c *gin.Context) {
	scores := h.scorer.GetAllScores()
	c.JSON(http.StatusOK, gin.H{"scores": scores})
}

func (h *Handler) GetDiagnostic(c *gin.Context) {
	streamID := c.Param("id")
	metrics := h.collector.GetLatestMetrics(streamID)
	alerts := h.alerter.GetAlerts(streamID, 50)

	result := h.diagnostic.Analyze(streamID, metrics, alerts)
	c.JSON(http.StatusOK, gin.H{"diagnostic": result})
}

func (h *Handler) GetReportConfigs(c *gin.Context) {
	configs := h.reporter.GetAllConfigs()
	c.JSON(http.StatusOK, gin.H{"configs": configs})
}

func (h *Handler) CreateReportConfig(c *gin.Context) {
	var config models.ReportConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.reporter.AddReportConfig(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"config": config, "message": "report config created"})
}

func (h *Handler) GetReportConfig(c *gin.Context) {
	id := c.Param("id")
	config, ok := h.reporter.GetConfig(id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "report config not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"config": config})
}

func (h *Handler) UpdateReportConfig(c *gin.Context) {
	id := c.Param("id")
	var config models.ReportConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.ID = id

	if h.reporter.UpdateConfig(config) {
		c.JSON(http.StatusOK, gin.H{"message": "report config updated"})
		return
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "report config not found"})
}

func (h *Handler) DeleteReportConfig(c *gin.Context) {
	id := c.Param("id")
	if h.reporter.DeleteConfig(id) {
		c.JSON(http.StatusOK, gin.H{"message": "report config deleted"})
		return
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "report config not found"})
}

func (h *Handler) ExecuteReport(c *gin.Context) {
	id := c.Param("id")
	go h.reporter.ExecuteReport(id)
	c.JSON(http.StatusAccepted, gin.H{"message": "report execution started"})
}
