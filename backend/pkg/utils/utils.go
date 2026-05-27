package utils

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	"time"
)

func GenerateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func RoundFloat(val float64, precision int) float64 {
	ratio := math.Pow(10, float64(precision))
	return math.Round(val*ratio) / ratio
}

func GetTimeWindow(start, end time.Time) string {
	duration := end.Sub(start)
	if duration <= time.Minute {
		return "1m"
	} else if duration <= 5*time.Minute {
		return "5m"
	} else if duration <= 15*time.Minute {
		return "15m"
	} else if duration <= time.Hour {
		return "1h"
	}
	return "1d"
}

func Min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func Max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
