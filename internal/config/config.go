package config

import (
	"flag"
	"time"
)

type Config struct {
	DBPath   string
	Port     string
	DeviceID string
	Latency  time.Duration
}

func Parse() *Config {
	var dbPath string
	var port string
	var deviceID string
	var latency int

	flag.StringVar(&dbPath, "db", "./controlid.db", "Database file path")
	flag.StringVar(&port, "port", "8080", "Server port")
	flag.StringVar(&deviceID, "device", "device001", "Device identifier")
	flag.IntVar(&latency, "latency", 0, "Artificial latency in seconds (0 to disable)")
	flag.Parse()

	return &Config{
		DBPath:   dbPath,
		Port:     port,
		DeviceID: deviceID,
		Latency:  time.Duration(latency) * time.Second,
	}
}
