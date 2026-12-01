package config

import "time"

// DefaultIdleTimeout is the initial inactivity duration before mouse spinning starts.
const DefaultIdleTimeout = 10 * time.Second

// MaxIdleTimeout is the maximum selectable inactivity duration.
const MaxIdleTimeout = 5 * time.Minute

// TimeoutOption represents a selectable idle timeout preset in the system tray menu.
type TimeoutOption struct {
	Label    string
	Short    string
	Duration time.Duration
}

// IdleTimeoutOptions lists the available inactivity presets from 10 seconds up to 5 minutes.
var IdleTimeoutOptions = []TimeoutOption{
	{Label: "10 seconds (Default)", Short: "10s", Duration: 10 * time.Second},
	{Label: "15 seconds", Short: "15s", Duration: 15 * time.Second},
	{Label: "30 seconds", Short: "30s", Duration: 30 * time.Second},
	{Label: "45 seconds", Short: "45s", Duration: 45 * time.Second},
	{Label: "1 minute", Short: "1m", Duration: 1 * time.Minute},
	{Label: "2 minutes", Short: "2m", Duration: 2 * time.Minute},
	{Label: "3 minutes", Short: "3m", Duration: 3 * time.Minute},
	{Label: "5 minutes", Short: "5m", Duration: 5 * time.Minute},
}

// clampTimeout ensures any duration stays within [1s, MaxIdleTimeout].
func ClampTimeout(d time.Duration) time.Duration {
	if d <= 0 {
		return DefaultIdleTimeout
	}
	if d > MaxIdleTimeout {
		return MaxIdleTimeout
	}
	return d
}

// FormatShort returns a compact human-readable label (e.g., "10s", "2m") for tooltips/status.
func FormatShort(d time.Duration) string {
	for _, opt := range IdleTimeoutOptions {
		if opt.Duration == d {
			return opt.Short
		}
	}
	return d.String()
}
