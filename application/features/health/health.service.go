package health

import (
	"runtime"
	"time"

	"fms-workspace-api/application/configs"
)

type Service struct {
	config    *configs.Config
	startedAt time.Time
}

func NewService(config *configs.Config) *Service {
	return &Service{
		config:    config,
		startedAt: time.Now(),
	}
}

func (s *Service) Check() map[string]any {
	return map[string]any{
		"application": s.config.AppName,
		"version":     s.config.AppVersion,
		"environment": s.config.AppEnv,
		"status":      "healthy",
		"uptime":      time.Since(s.startedAt).Round(time.Second).String(),
		"go_version":  runtime.Version(),
		"started_at":  s.startedAt.UTC().Format(time.RFC3339),
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	}
}
