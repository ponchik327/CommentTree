package config

import (
	"time"

	cleanenvport "github.com/wb-go/wbf/config/cleanenv-port"
)

// Config конфигурация приложения.
type Config struct {
	HTTP struct {
		Port            int           `yaml:"port" env:"HTTP_PORT" env-default:"8080" validate:"min=1,max=65535"`
		ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env:"HTTP_SHUTDOWN_TIMEOUT" env-default:"10s"`
		ReadTimeout     time.Duration `yaml:"read_timeout" env:"HTTP_READ_TIMEOUT" env-default:"5s"`
		WriteTimeout    time.Duration `yaml:"write_timeout" env:"HTTP_write_TIMEOUT" env-default:"10s"`
		IdleTimeout     time.Duration `yaml:"idle_timeout" env:"HTTP_idle_TIMEOUT" env-default:"1m"`
	} `yaml:"http"`
	DB struct {
		DSN string `yaml:"dsn" env:"DB_DSN" validate:"required"`
	} `yaml:"db"`
	Comments struct {
		PageLimit int `yaml:"page_limit" env:"COMMENTS_PAGE_LIMIT" env-default:"10" validate:"min=1"`
		PathWidth int `yaml:"path_width" env:"COMMENTS_PATH_WIDTH" env-default:"5"  validate:"min=1,max=10"`
	} `yaml:"comments"`
}

func NewAppConfig(configPath *string) (Config, error) {
	var cfg Config

	if err := cleanenvport.LoadPath(*configPath, &cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
