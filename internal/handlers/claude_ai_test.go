package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"alates/internal/auth"
	"alates/internal/config"
	"alates/internal/db"
	"alates/internal/handlers"
	"alates/internal/models"
	"alates/internal/plugins"
)

func TestClaudeAIDesignerAndBridgeFlow(t *testing.T) {
	// Mock Anthropic /v1/messages API server
	mockClaude := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "sk-ant-test-key" {
			t.Fatalf("expected x-api-key header, got %q", r.Header.Get("x-api-key"))
		}
		if r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Fatalf("expected anthropic-version 2023-06-01")
		}
		designJSON := `{
			"title": "Kopi Nusantara Studio",
			"excerpt": "Specialty Indonesian single-origin coffee bar.",
			"seo_title": "Kopi Nusantara Studio",
			"seo_description": "Artisan coffee crafted daily.",
			"blocks": [
				{"id":"h1","type":"hero","props":{"badge":"ROASTERY","title":"Single Origin Coffee","subtitle":"Fresh beans daily.","buttonText":"Order Now","buttonUrl":"#contact","align":"left","bgColor":"#1c1917","textColor":"#ffffff"}},
				{"id":"c1","type":"cards","props":{"heading":"Menu Pilihan","items":[{"icon":"01","title":"V60 Gayo","desc":"Citrus and floral notes."}]}}
			]
		}`
		resp := map[string]any{
			"content": []map[string]string{
				{"type": "text", "text": "```json\n" + designJSON + "\n```"},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockClaude.Close()

	tmp := t.TempDir()
	cfg := &config.Config{
		Addr:      ":0",
		DBPath:    filepath.Join(tmp, "claude_test.db"),
		UploadDir: filepath.Join(tmp, "uploads"),
	}
	store, err := db.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	if err := store.SetOption("claude_endpoint_override", mockClaude.URL); err != nil {
		t.Fatalf("set endpoint override: %v", err)
	}
	secret, err := store.EnsureSecret()
	if err != nil {
		t.Fatalf("secret: %v", err)
	}
	srv, err := handlers.NewServer(cfg, store, auth.NewManager(secret), plugins.NewRegistry())
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	h := srv.Routes()
	cookies := installAndLoginTestAdmin(t, h)

	// 1. Save Claude API key cleanly and verify key is redacted in GET
	cfgReq := httptest.NewRequest(http.MethodPost, "/api/ai/claude/config", strings.NewReader(`{"api_key":"sk-ant-test-key","model":"claude-sonnet-4-20250514"}`))
	cfgReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		cfgReq.AddCookie(c)
	}
	cfgRec := httptest.NewRecorder()
	h.ServeHTTP(cfgRec, cfgReq)
	if cfgRec.Code != http.StatusOK {
		t.Fatalf("save claude config status=%d body=%s", cfgRec.Code, cfgRec.Body.String())
	}
	if strings.Contains(cfgRec.Body.String(), "sk-ant-test-key") {
		t.Fatalf("API key must never be returned in config response")
	}
	if !strings.Contains(cfgRec.Body.String(), `"configured":true`) {
		t.Fatalf("expected configured:true, got %s", cfgRec.Body.String())
	}

	// 2. Generate and publish a Sayap page via mocked Claude API
	genReq := httptest.NewRequest(http.MethodPost, "/api/ai/claude/design", strings.NewReader(`{"prompt":"Create a specialty coffee website","target_type":"page","status":"published","save":true}`))
	genReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		genReq.AddCookie(c)
	}
	genRec := httptest.NewRecorder()
	h.ServeHTTP(genRec, genReq)
	if genRec.Code != http.StatusOK {
		t.Fatalf("claude design status=%d body=%s", genRec.Code, genRec.Body.String())
	}
	var genOut struct {
		Saved bool               `json:"saved"`
		Item  models.ContentItem `json:"item"`
	}
	if err := json.Unmarshal(genRec.Body.Bytes(), &genOut); err != nil {
		t.Fatalf("decode generate output: %v", err)
	}
	if !genOut.Saved || genOut.Item.ID == 0 || genOut.Item.Slug != "kopi-nusantara-studio" {
		t.Fatalf("unexpected generated item: %+v", genOut)
	}

	// 3. Verify generated Sayap page renders publicly
	pubReq := httptest.NewRequest(http.MethodGet, "/kopi-nusantara-studio", nil)
	pubRec := httptest.NewRecorder()
	h.ServeHTTP(pubRec, pubReq)
	if pubRec.Code != http.StatusOK || !strings.Contains(pubRec.Body.String(), "Single Origin Coffee") {
		t.Fatalf("generated page render check failed: status=%d", pubRec.Code)
	}

	// 4. Verify free Claude.ai Chat JSON Bridge applies pasted JSON directly
	bridgePayload := `{"raw_json":"{\"title\":\"Studio Arsitektur\",\"blocks\":[{\"type\":\"heading\",\"props\":{\"text\":\"Desain Modern\",\"level\":\"h2\"}}]}","target_type":"page","status":"published"}`
	brReq := httptest.NewRequest(http.MethodPost, "/api/ai/claude/apply-json", strings.NewReader(bridgePayload))
	brReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		brReq.AddCookie(c)
	}
	brRec := httptest.NewRecorder()
	h.ServeHTTP(brRec, brReq)
	if brRec.Code != http.StatusOK || !strings.Contains(brRec.Body.String(), "studio-arsitektur") {
		t.Fatalf("bridge apply-json failed: status=%d body=%s", brRec.Code, brRec.Body.String())
	}
}
