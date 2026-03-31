package logutil

import (
	"lumina-platform/internal/config"

	"github.com/sirupsen/logrus"
)

// Set logger level
func SetLevel(logger *logrus.Logger, conf *config.LoggerConfig) {
	switch conf.Level {
	case config.TraceLevel:
		logger.SetLevel(logrus.TraceLevel)
	case config.DebugLevel:
		logger.SetLevel(logrus.DebugLevel)
	case config.InfoLevel:
		logger.SetLevel(logrus.InfoLevel)
	case config.WarnLevel:
		logger.SetLevel(logrus.WarnLevel)
	case config.ErrorLevel:
		logger.SetLevel(logrus.ErrorLevel)
	case config.PanicLevel:
		logger.SetLevel(logrus.PanicLevel)
	case config.FatalLevel:
		logger.SetLevel(logrus.FatalLevel)
	default:
		logger.SetLevel(logrus.InfoLevel)
	}
}

// Set logger format
func SetFormatter(logger *logrus.Logger, conf *config.LoggerConfig) {
	if conf.Format == config.TextFormat {
		logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyMsg: "message",
			},
		})
	} else {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyMsg: "message",
			},
		})
	}
}
