package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"runtime"
	"strings"
	"time"

	"alates/internal/db"
	"alates/internal/models"
)

const AppVersion = "1.0.0"

// Start periodically sends a single non-identifying usage ping in the background when enabled.
func Start(ctx context.Context, store *db.Store, endpoint string) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" || store == nil {
		return
	}
	go func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
		SendOnce(ctx, store, endpoint)

		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				SendOnce(ctx, store, endpoint)
			}
		}
	}()
}

// SendOnce transmits one anonymous installation ping if telemetry is enabled in SiteSettings.
func SendOnce(ctx context.Context, store *db.Store, endpoint string) {
	settings, err := store.GetSettings()
	if err != nil || settings.TelemetryDisabled {
		return
	}
	id, err := store.EnsureInstanceID()
	if err != nil || id == "" {
		return
	}
	stats, _ := store.GetStats()
	payload := models.TelemetryPing{
		InstanceID:  id,
		Version:     AppVersion,
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		ActiveTheme: settings.ActiveTheme,
		PostsCount:  stats.PostsCount,
		PagesCount:  stats.PagesCount,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return
	}
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "AlatesCMS/"+AppVersion)
	resp, err := http.DefaultClient.Do(req)
	if err == nil && resp != nil {
		_ = resp.Body.Close()
	}
}
