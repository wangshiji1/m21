package config

import (
	"fmt"
	"log"
	"live-monitor/internal/models"

	"github.com/spf13/viper"
)

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	InfluxDB  InfluxDBConfig  `mapstructure:"influxdb"`
	Collector CollectorConfig `mapstructure:"collector"`
	Alert     AlertConfig     `mapstructure:"alert"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type InfluxDBConfig struct {
	Addr   string `mapstructure:"addr"`
	Token  string `mapstructure:"token"`
	Org    string `mapstructure:"org"`
	Bucket string `mapstructure:"bucket"`
}

type StreamConfig struct {
	ID        string        `mapstructure:"id"`
	Name      string        `mapstructure:"name"`
	PushURL   string        `mapstructure:"push_url"`
	EdgeNodes []models.Node `mapstructure:"edge_nodes"`
	Origin    models.Node   `mapstructure:"origin"`
	Players   []models.Node `mapstructure:"players"`
}

type CollectorConfig struct {
	IntervalSeconds int            `mapstructure:"interval_seconds"`
	Streams         []StreamConfig `mapstructure:"streams"`
}

type AlertConfig struct {
	Enabled bool                `mapstructure:"enabled"`
	Rules   []models.AlertRule  `mapstructure:"rules"`
}

var AppConfig *Config

func LoadConfig(path string) error {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return fmt.Errorf("read config failed: %w", err)
	}

	AppConfig = &Config{}
	if err := viper.Unmarshal(AppConfig); err != nil {
		return fmt.Errorf("unmarshal config failed: %w", err)
	}

	log.Println("Config loaded successfully")
	return nil
}

func GetStreams() []models.Stream {
	var streams []models.Stream
	for _, sc := range AppConfig.Collector.Streams {
		nodes := []models.Node{
			{
				ID:     "pusher_" + sc.ID,
				Name:   "推流端",
				Type:   models.NodeTypePusher,
				URL:    sc.PushURL,
				Status: "online",
			},
		}
		nodes = append(nodes, sc.EdgeNodes...)
		nodes = append(nodes, sc.Origin)
		nodes = append(nodes, sc.Players...)

		for i := range nodes {
			if nodes[i].Status == "" {
				nodes[i].Status = "online"
			}
		}

		streams = append(streams, models.Stream{
			ID:      sc.ID,
			Name:    sc.Name,
			PushURL: sc.PushURL,
			Status:  "live",
			Nodes:   nodes,
		})
	}
	return streams
}
