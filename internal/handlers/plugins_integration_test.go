package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"alates/internal/models"
	"alates/internal/plugins"
)

func installAndLoginTestAdmin(t *testing.T, h http.Handler) []*http.Cookie {
	t.Helper()
	form := url.Values{
		"site_title":   {"Alates Test Site"},
		"site_tagline": {"Testing Free Plugins"},
		"username":     {"admin"},
		"email":        {"admin@example.com"},
		"password":     {"secret123"},
		"install_demo": {"1"},
	}
	req := httptest.NewRequest(http.MethodPost, "/install", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("install failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie after install")
	}
	return cookies
}

func TestFreePluginsListRSSSecurityAndMaintenance(t *testing.T) {
	h := setupTestServer(t)
	cookies := installAndLoginTestAdmin(t, h)

	// 1. /api/plugins lists all 11 built-in free plugins & security headers are set
	req := httptest.NewRequest(http.MethodGet, "/api/plugins", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/plugins status=%d", rec.Code)
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options: nosniff, got %q", rec.Header().Get("X-Content-Type-Options"))
	}
	if rec.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
		t.Fatalf("expected X-Frame-Options: SAMEORIGIN, got %q", rec.Header().Get("X-Frame-Options"))
	}

	var list []models.PluginInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode plugins JSON: %v", err)
	}
	if len(list) != 12 {
		t.Fatalf("expected 12 built-in plugins, got %d", len(list))
	}
	found := map[string]bool{}
	for _, p := range list {
		found[p.Slug] = p.Active
	}
	for _, slug := range []string{
		"sayap", "seo-sitemap", "reading-time", "contact-form", "custom-css",
		"social-share", "table-of-contents", "code-highlight", "rss-feed", "security-headers", "claude-ai",
	} {
		if !found[slug] {
			t.Fatalf("expected default-active plugin %q", slug)
		}
	}
	if _, ok := found["maintenance-mode"]; !ok {
		t.Fatalf("expected maintenance-mode plugin to be registered")
	}
	if found["maintenance-mode"] {
		t.Fatalf("expected maintenance-mode to default to inactive")
	}

	// 2. /feed and /rss.xml return valid RSS 2.0 XML
	for _, path := range []string{"/feed", "/rss.xml"} {
		fReq := httptest.NewRequest(http.MethodGet, path, nil)
		fRec := httptest.NewRecorder()
		h.ServeHTTP(fRec, fReq)
		if fRec.Code != http.StatusOK {
			t.Fatalf("%s status=%d", path, fRec.Code)
		}
		if !strings.Contains(fRec.Header().Get("Content-Type"), "application/rss+xml") {
			t.Fatalf("%s unexpected Content-Type: %s", path, fRec.Header().Get("Content-Type"))
		}
		body := fRec.Body.String()
		if !strings.Contains(body, `<rss version="2.0"`) || !strings.Contains(body, "<channel>") {
			t.Fatalf("%s missing RSS channel structure: %s", path, body)
		}
	}

	// 3. Maintenance mode returns 503 for public visitor, 200 for signed-in admin
	togglePayload := `{"slug":"maintenance-mode","active":true}`
	tReq := httptest.NewRequest(http.MethodPost, "/api/plugins/toggle", strings.NewReader(togglePayload))
	tReq.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		tReq.AddCookie(c)
	}
	tRec := httptest.NewRecorder()
	h.ServeHTTP(tRec, tReq)
	if tRec.Code != http.StatusOK {
		t.Fatalf("toggle maintenance-mode status=%d body=%s", tRec.Code, tRec.Body.String())
	}

	pubReq := httptest.NewRequest(http.MethodGet, "/", nil)
	pubRec := httptest.NewRecorder()
	h.ServeHTTP(pubRec, pubReq)
	if pubRec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 during maintenance mode for public visitor, got %d", pubRec.Code)
	}

	admReq := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range cookies {
		admReq.AddCookie(c)
	}
	admRec := httptest.NewRecorder()
	h.ServeHTTP(admRec, admReq)
	if admRec.Code != http.StatusOK {
		t.Fatalf("expected 200 during maintenance mode for logged-in admin, got %d", admRec.Code)
	}
}

func TestSocialShareAndTableOfContentsFilters(t *testing.T) {
	reg := plugins.NewRegistry()
	states := map[string]bool{
		"social-share":      true,
		"table-of-contents": true,
		"code-highlight":    true,
		"rss-feed":          true,
	}
	ctx := plugins.RenderContext{
		Settings: models.SiteSettings{ShowReadingTime: true},
	}

	head := reg.RunHeadHooks(states, ctx)
	if !strings.Contains(head, "gp-code-highlight") {
		t.Fatalf("expected code-highlight style in head hooks")
	}
	if !strings.Contains(head, `rel="alternate" type="application/rss+xml"`) {
		t.Fatalf("expected RSS discovery link in head hooks")
	}

	sample := `<h2>Architecture Overview</h2><p>Fast Go core.</p><h3>Plugin Pipeline</h3><p>Composable hooks.</p>`
	out := reg.RunContentFilters(states, ctx, sample)
	if !strings.Contains(out, `<nav class="gp-toc"`) {
		t.Fatalf("expected ToC nav to be injected: %s", out)
	}
	if !strings.Contains(out, `id="toc-architecture-overview-1"`) || !strings.Contains(out, `id="toc-plugin-pipeline-2"`) {
		t.Fatalf("expected ToC anchor IDs on headings: %s", out)
	}
	if !strings.Contains(out, `class="gp-share-bar"`) {
		t.Fatalf("expected social share bar to be injected: %s", out)
	}
}
