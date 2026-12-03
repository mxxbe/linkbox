package services

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/monitoring"
)

type Services struct {
	Probe monitoring.ProbeSettings
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Probe: monitoring.ProbeSettings{
			Timeout:   env.Value("PROBE_TIMEOUT", 10*time.Second, parseProbeTimeout),
			UserAgent: env.String("PROBE_USER_AGENT", "Linkbox/1.0 (uptime monitor)"),
		},
	}
}

func parseProbeTimeout(text string) (time.Duration, error) {
	timeout, err := time.ParseDuration(text)
	if err != nil {
		return 0, err
	}

	if timeout < 100*time.Millisecond || timeout > time.Minute {
		return 0, fmt.Errorf("must be between 100ms and 1m")
	}

	return timeout, nil
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
