package config

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/ilyakaznacheev/cleanenv"
)

type (
	// Config with tags from cleanenv library
	HttpServerConfig struct {
		Host                    string        `env:"API_HOST" env-required:"true"`
		Port                    string        `env:"API_PORT" env-required:"true"`
		MaxHeaderBytes          int           `yaml:"max_header_bytes" env-default:"1048576"`
		ReadTimeout             time.Duration `yaml:"read_timeout" env-default:"4s"`
		WriteTimeout            time.Duration `yaml:"write_timeout" env-default:"10s"`
		TimeForGracefulShutdown time.Duration `yaml:"time_for_graceful_shutdown" env-default:"10s"`
		CertFile                string        `yaml:"cert_file"`
		KeyFile                 string        `yaml:"key_file"`
		IsUsedHttps             bool          `yaml:"is_used_https"`
	}

	// LoggerConfig is the config for logger
	LoggerConfig struct {
		Level  string   `yaml:"level" env-default:"info" validate:"oneof=trace debug info warn error panic fatal"`
		Format string   `yaml:"format" env-default:"json" validate:"oneof=text json"`
		Output string   `yaml:"output" env-default:"stdout" validate:"oneof=stdout stderr"`
		Files  []string `yaml:"files"`
	}

	// RateLimiterConfig is the config for request rate limiter
	RateLimiterConfig struct {
		RequestsPerSecond int  `yaml:"req_per_sec" env-default:"1" validate:"gte=1,lte=10"`
		UseXForwardedFor  bool `yaml:"use_x_forwarded_for"`
	}

	// APIInfo includes information about service by URL '/'
	APIInfo struct {
		ServiceName string `yaml:"service"`
		Version     string `yaml:"version"`
		Description string `yaml:"description"`
		APIDocsPath string `yaml:"api_docs_path"`
	}

	// CORSConfig is the config for CORS policy
	CORSConfig struct {
		AllowedOrigin    string        `yaml:"allowed_origin"`
		AllowCredentials bool          `yaml:"allow_credentials"`
		AllowedHeaders   []string      `yaml:"allowed_headers"`
		AllowedMethods   []string      `yaml:"allowed_methods"`
		MaxAge           time.Duration `yaml:"max_age" validate:"required,gte=1m,lte=24h"`
	}

	// AuthConfig is the structure for save authentication config
	AuthConfig struct {
		IdpBaseUrl   string `yaml:"idp_base_url" env-required:"true"`
		Realm        string `yaml:"realm" env-required:"true"`
		Protocol     string `yaml:"protocol" env-required:"true"`
		ClientID     string `yaml:"client_id" env-required:"true"`
		ClientSecret string `env:"CLIENT_SECRET" env-required:"true"`
		RedirectUrl  string `yaml:"redirect_url" env-required:"true"`
		JwtSecret    string `env:"jwt_secret" env-required:"true"`
		APIKey       string `env:"API_KEY" env-required:"true"`
		APIKeyHash   []byte
		LuminaAPIKey string `env:"LUMINA_API_KEY" env-required:"true"`
	}

	// AuthzConfig is the structure for save authorization config
	AuthzConfig struct {
		ConfigPath string `yaml:"config_path" env-required:"true"`
		PolicyPath string `yaml:"policy_path" env-required:"true"`
	}

	// CacheConfig is the structure for save cache config
	CacheConfig struct {
		Host         string        `env:"CACHE_HOST" env-required:"true"`
		Port         string        `env:"CACHE_PORT" env-required:"true"`
		Password     string        `env:"CACHE_PASSWORD" env-required:"true"`
		DialTimeout  time.Duration `yaml:"dial_timeout" env-default:"1s" validate:"gte=10ms,lte=5s"`
		ReadTimeout  time.Duration `yaml:"read_timeout" env-default:"1s" validate:"gte=10ms,lte=5s"`
		WriteTimeout time.Duration `yaml:"write_timeout" env-default:"1s" validate:"gte=10ms,lte=5s"`
	}

	// Config is the structure for save service config
	Config struct {
		Logger         LoggerConfig      `yaml:"logger"`
		HttpServer     HttpServerConfig  `yaml:"http_server"`
		RateLimiter    RateLimiterConfig `yaml:"rate_limiter"`
		Info           APIInfo           `yaml:"info"`
		CORS           CORSConfig        `yaml:"cors"`
		Auth           AuthConfig        `yaml:"auth"`
		Authz          AuthzConfig       `yaml:"authz"`
		Cache          CacheConfig       `yaml:"cache"`
		TrustedProxies []string          `yaml:"trusted_proxies"`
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

	if config.HttpServer.IsUsedHttps {
		if config.HttpServer.CertFile == "" || config.HttpServer.KeyFile == "" {
			return Config{}, errors.New("TLS certificates must be specified in production mode")
		}
	} else {
		log.Println("warning: server configures on unsecure protocol HTTP instead of HTTPS")
	}

	idpUrl, err := url.Parse(config.Auth.IdpBaseUrl)
	if err != nil {
		return Config{}, fmt.Errorf("failed to determine protocol: %w", err)
	}

	if idpUrl.Scheme == "http" {
		log.Println("warning: identity provider configures on unsecure protocol HTTP instead of HTTPS")
	}

	apiUrl, err := url.Parse(config.Auth.RedirectUrl)
	if err != nil {
		return Config{}, fmt.Errorf("failed to determine protocol: %w", err)
	}

	if apiUrl.Scheme == "http" {
		log.Println("warning: service configures on unsecure protocol HTTP instead of HTTPS")
	}

	if err := normalizeCORSConfig(&config.CORS); err != nil {
		return Config{}, err
	}

	return config, nil
}

func normalizeCORSConfig(config *CORSConfig) error {
	if config.AllowedOrigin == "" {
		config.AllowedOrigin = "*"
	}

	if config.AllowedOrigin == "*" && config.AllowCredentials {
		return errors.New("invalid CORS config: wildcard origin cannot be used with credentials")
	}

	if len(config.AllowedHeaders) == 0 {
		config.AllowedHeaders = []string{"*"}
	}

	if len(config.AllowedMethods) == 0 {
		config.AllowedMethods = []string{
			"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD",
		}
	}

	return nil
}
