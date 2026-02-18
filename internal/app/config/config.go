package config

import (
	"fmt"
	"log"

	"github.com/jessevdk/go-flags"
)

// Config Конфигурация приложения
type Config struct {
	// HttpServer настройки Http-сервера
	HttpServer *HttpServerConfig
}

type HttpServerConfig struct {
	// Host Хост для Http-сервера
	Host string `long:"http-host" description:"Listen http host" env:"HTTP_HOST" default:"0.0.0.0"`
	// Port Порт для Http-сервера
	Port int `long:"http-port" description:"Listen http port" env:"HTTP_PORT" default:"80"`
}

// NewConfig ...
func NewConfig() (*Config, error) {
	var cfg Config
	parser := flags.NewParser(&cfg, flags.Default|flags.IgnoreUnknown)
	_, err := parser.Parse()
	if err != nil {
		parser.WriteHelp(log.Writer())
		return nil, fmt.Errorf("config parse failed: %w", err)
	}

	return &cfg, nil
}
