package config

// Acceptable logger levels
const (
	TraceLevel = "trace"
	DebugLevel = "debug"
	InfoLevel  = "info"
	WarnLevel  = "warn"
	ErrorLevel = "error"
	PanicLevel = "panic"
	FatalLevel = "fatal"
)

// Acceptable logger formats
const (
	TextFormat = "text"
	JsonFormat = "json"
)

// Path to config.yaml
const (
	ConfigPath = "CONFIG_PATH"
)

// Host and port for http server
const (
	Host = "API_HOST"
	Port = "API_PORT"
)
