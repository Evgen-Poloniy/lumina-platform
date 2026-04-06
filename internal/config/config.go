package config

import (
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

// Config with tags from cleanenv library
type ServerConfig struct {
	Host                    string        `env:"API_HOST" env-required:"true"`
	Port                    string        `env:"API_PORT" env-required:"true"`
	MaxHeaderBytes          int           `yaml:"max_header_bytes" env-default:"1048576"`
	ReadTimeout             time.Duration `yaml:"read_timeout" env-default:"4s"`
	WriteTimeout            time.Duration `yaml:"write_timeout" env-default:"10s"`
	TimeForGracefulShutdown time.Duration `yaml:"time_for_graceful_shutdown" env-default:"10s"`
}

// Logger config from config.yaml
type LoggerConfig struct {
	Level  string   `yaml:"level" env-default:"info" validate:"oneof=trace debug info warn error panic fatal"`
	Format string   `yaml:"format" env-default:"json" validate:"oneof=text json"`
	Output string   `yaml:"output" env-default:"stdout" validate:"oneof=stdout stderr"`
	Files  []string `yaml:"files"`
}

type APIInfo struct {
	ServiceName string `yaml:"service"`
	Version     string `yaml:"version"`
	Description string `yaml:"description"`
	APIDocsPath string `yaml:"api_docs_path"`
}

// Config is the structure for save service config
type Config struct {
	Logger LoggerConfig `yaml:"logger"`
	Server ServerConfig `yaml:"server"`
	Info   APIInfo      `yaml:"info"`
}

// Load config from config/config.yaml
func LoadConfig(path string) (Config, error) {
	var config Config
	if err := cleanenv.ReadConfig(path, &config); err != nil {
		return Config{}, err
	}

	validate := validator.New()
	if err := validate.Struct(config); err != nil {
		return Config{}, err
	}

	return config, nil
}
