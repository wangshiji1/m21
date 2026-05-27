package api

import (
	"log"
	"net/http"
	"sync"
	"time"
	"live-monitor/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WebSocketHub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan interface{}
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.Mutex
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan interface{}, 256),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
}

func (h *WebSocketHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Println("WebSocket client connected")

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				client.Close()
			}
			h.mu.Unlock()
			log.Println("WebSocket client disconnected")

		case message := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				err := client.WriteJSON(message)
				if err != nil {
					log.Printf("WebSocket error: %v", err)
					client.Close()
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *WebSocketHub) Broadcast(data interface{}) {
	select {
	case h.broadcast <- data:
	default:
	}
}

func (h *WebSocketHub) HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	h.register <- conn

	defer func() {
		h.unregister <- conn
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func NewWSMessage(msgType string, data interface{}) WSMessage {
	return WSMessage{
		Type: msgType,
		Data: data,
	}
}

func (h *WebSocketHub) BroadcastMetrics(metrics map[string][]models.MetricData) {
	h.Broadcast(NewWSMessage("metrics", metrics))
}

func (h *WebSocketHub) BroadcastAlert(alert models.Alert) {
	h.Broadcast(NewWSMessage("alert", alert))
}

func (h *WebSocketHub) BroadcastTopology(topology models.Topology) {
	h.Broadcast(NewWSMessage("topology", topology))
}

type MetricsBroadcaster struct {
	hub       *WebSocketHub
	getLatest func() map[string][]models.MetricData
	interval  time.Duration
}

func NewMetricsBroadcaster(hub *WebSocketHub, getLatest func() map[string][]models.MetricData, interval time.Duration) *MetricsBroadcaster {
	return &MetricsBroadcaster{
		hub:       hub,
		getLatest: getLatest,
		interval:  interval,
	}
}

func (mb *MetricsBroadcaster) Start() {
	ticker := time.NewTicker(mb.interval)
	go func() {
		for range ticker.C {
			metrics := mb.getLatest()
			if len(metrics) > 0 {
				mb.hub.BroadcastMetrics(metrics)
			}
		}
	}()
}
