package config

import (
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
	"golang.org/x/time/rate"
)

type (
	// Config with tags from cleanenv library
	ServerConfig struct {
		Host                    string        `env:"API_HOST" env-required:"true"`
		Port                    string        `env:"API_PORT" env-required:"true"`
		MaxHeaderBytes          int           `yaml:"max_header_bytes" env-default:"1048576"`
		ReadTimeout             time.Duration `yaml:"read_timeout" env-default:"4s"`
		WriteTimeout            time.Duration `yaml:"write_timeout" env-default:"10s"`
		TimeForGracefulShutdown time.Duration `yaml:"time_for_graceful_shutdown" env-default:"10s"`
	}

	// Logger config from config.yaml
	LoggerConfig struct {
		Level  string   `yaml:"level" env-default:"info" validate:"oneof=trace debug info warn error panic fatal"`
		Format string   `yaml:"format" env-default:"json" validate:"oneof=text json"`
		Output string   `yaml:"output" env-default:"stdout" validate:"oneof=stdout stderr"`
		Files  []string `yaml:"files"`
	}

	RateLimiterConfig struct {
		RequestsPerSecond rate.Limit    `yaml:"req_per_sec" env-default:"1" validate:"gte=1,lte=10"`
		BurstSize         int           `yaml:"burst_size" env-default:"5" validate:"gte=1,lte=10"`
		ClientTTL         time.Duration `yaml:"client_ttl" env-default:"3m" validate:"gte=1m,lte=5m"`
		CleanupInterval   time.Duration `yaml:"cleanup_interval" env-default:"1m" validate:"gte=10s,lte=3m"`
	}

	// APIInfo includes information about service by URL '/'
	APIInfo struct {
		ServiceName string `yaml:"service"`
		Version     string `yaml:"version"`
		Description string `yaml:"description"`
		APIDocsPath string `yaml:"api_docs_path"`
	}

	// Config is the structure for save service config
	Config struct {
		Logger       LoggerConfig      `yaml:"logger"`
		Server       ServerConfig      `yaml:"server"`
		RateLimiter  RateLimiterConfig `yaml:"rate_limiter"`
		Info         APIInfo           `yaml:"info"`
		APIKey       string            `env:"API_KEY" env-required:"true"`
		LuminaAPIKey string            `env:"LUMINA_API_KEY" env-required:"true"`
	}
)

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
