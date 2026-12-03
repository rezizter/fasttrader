package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Host          string `json:"host"`
	ServerPort    int    `json:"server_port"`
	ListenAddress string `json:"listen_address"`
	DBDSN         string `json:"db_dsn"`
	PolygonKey    string `json:"polygon_key"`
	Currency      string `json:"currency"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
