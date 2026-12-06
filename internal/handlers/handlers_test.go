package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func setupTestServer(t *testing.T) http.Handler {
	t.Helper()
	tmp := t.TempDir()
	cfg := &config.Config{
		Addr:      ":0",
		DBPath:    filepath.Join(tmp, "test.db"),
		UploadDir: filepath.Join(tmp, "uploads"),
	}
	store, err := db.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	secret, err := store.EnsureSecret()
	if err != nil {
		t.Fatalf("secret: %v", err)
	}
	srv, err := handlers.NewServer(cfg, store, auth.NewManager(secret), plugins.NewRegistry())
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	return srv.Routes()
}

func TestInstallLoginAndPageBuilderFlow(t *testing.T) {
	h := setupTestServer(t)

	// 1. Fresh install redirects / to /install
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/install" {
		t.Fatalf("expected redirect to /install, got %d (%s)", rec.Code, rec.Header().Get("Location"))
	}

	// 2. Submit 5-minute install form
	form := url.Values{
		"site_title":   {"Test Alates"},
		"site_tagline": {"Fast Go CMS"},
		"username":     {"admin"},
		"email":        {"admin@example.com"},
		"password":     {"secret123"},
		"install_demo": {"1"},
	}
	req = httptest.NewRequest(http.MethodPost, "/install", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/al-admin" {
		t.Fatalf("expected install redirect to /al-admin, got %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("expected session cookie after install")
	}
	sessionCookie := cookies[0]

	// 3. Homepage renders starter drag-and-drop content
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Build Beautiful Websites with Drag") {
		t.Fatalf("expected starter homepage HTML, got %d", rec.Code)
	}

	// 4. Create a new drag-and-drop page via Admin API
	payload := models.ContentItem{
		Type:   "page",
		Status: "published",
		Title:  "Services",
		Slug:   "services",
		Blocks: []models.Block{
			{
				ID:   "blk_1",
				Type: "heading",
				Props: map[string]any{
					"text":  "Our Services",
					"level": "h1",
					"align": "center",
				},
			},
			{
				ID:   "blk_2",
				Type: "paragraph",
				Props: map[string]any{
					"html": "<p>We build fast Go websites.</p><script>alert(1)</script>",
				},
			},
		},
	}
	bodyBytes, _ := json.Marshal(payload)
	req = httptest.NewRequest(http.MethodPost, "/api/contents", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating page, got %d: %s", rec.Code, rec.Body.String())
	}

	// 5. Public /services page renders and strips <script>
	req = httptest.NewRequest(http.MethodGet, "/services", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /services, got %d", rec.Code)
	}
	htmlOut := rec.Body.String()
	if !strings.Contains(htmlOut, "Our Services") || strings.Contains(htmlOut, "<script>alert(1)</script>") {
		t.Fatalf("unexpected rendered page output")
	}

	// 6. Sitemap XML & Headless API
	req = httptest.NewRequest(http.MethodGet, "/sitemap.xml", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/services") {
		t.Fatalf("expected sitemap containing /services, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/posts", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "hello-world") {
		t.Fatalf("expected public API posts containing hello-world, got %d", rec.Code)
	}

	// 7. Sidebar menu & Ad widgets API + rendering
	sidebarMenuPayload, _ := json.Marshal([]models.MenuItem{
		{Label: "Special Offer", URL: "/services", Target: "_self"},
	})
	req = httptest.NewRequest(http.MethodPut, "/api/menus/sidebar", bytes.NewReader(sidebarMenuPayload))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving sidebar menu, got %d", rec.Code)
	}

	adWidgetPayload, _ := json.Marshal([]models.Widget{
		{
			Type:   "ad_banner",
			Title:  "Header Leaderboard",
			Active: true,
			Props: map[string]any{
				"mode":       "promo",
				"headline":   "50% Off Cloud Hosting",
				"buttonText": "Claim Offer",
				"linkUrl":    "https://example.com/promo",
				"badgeText":  "Sponsored",
			},
		},
	})
	req = httptest.NewRequest(http.MethodPut, "/api/widgets/header_ad", bytes.NewReader(adWidgetPayload))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving header_ad widgets, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/blog", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /blog, got %d", rec.Code)
	}
	blogHTML := rec.Body.String()
	if !strings.Contains(blogHTML, "Special Offer") || !strings.Contains(blogHTML, "50% Off Cloud Hosting") || !strings.Contains(blogHTML, "Place Your Ad Here") {
		t.Fatalf("expected English sidebar menu, sidebar ad, and header ad widget in /blog HTML")
	}
	if strings.Contains(blogHTML, "Pasang Iklan") || strings.Contains(blogHTML, "Hubungi Kami") {
		t.Fatalf("unexpected Indonesian text remaining in /blog HTML")
	}

	// 8. 5 Premium Themes listing + Demo Import + SEO Pro settings
	req = httptest.NewRequest(http.MethodGet, "/api/themes", nil)
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/themes, got %d", rec.Code)
	}
	themesJSON := rec.Body.String()
	for _, slug := range []string{"conference_pro", "berita_news", "perusahaan_corp", "pendidikan_edu", "bisnis_agency"} {
		if !strings.Contains(themesJSON, slug) {
			t.Fatalf("expected premium theme %s in /api/themes", slug)
		}
	}

	seoPayload, _ := json.Marshal(models.SEOSettings{
		DefaultDescription: "Platform CMS Go tercepat.",
		TwitterHandle:      "@alatescms",
		GoogleVerification: "verify-xyz-123",
		CanonicalBaseURL:   "https://alates.example.com",
		EnableSchemaOrg:    true,
		NoIndexDrafts:      true,
	})
	req = httptest.NewRequest(http.MethodPut, "/api/seo", bytes.NewReader(seoPayload))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 saving SEO settings, got %d", rec.Code)
	}

	demoPayload := strings.NewReader(`{"slug":"conference_pro"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/themes/demo", demoPayload)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 applying conference_pro demo, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	homeHTML := rec.Body.String()
	if !strings.Contains(homeHTML, "theme-conference_pro") ||
		!strings.Contains(homeHTML, "Global Cloud &amp; Systems Architecture Summit") ||
		!strings.Contains(homeHTML, "Keynote Speakers") ||
		!strings.Contains(homeHTML, "Two-Day Conference Timetable") ||
		!strings.Contains(homeHTML, "verify-xyz-123") ||
		!strings.Contains(homeHTML, "application/ld+json") {
		t.Fatalf("expected conference_pro demo and SEO Pro meta tags on /")
	}

	// 8b. Live Demo Preview before activation (/theme-demo/{slug}) renders rich dummy data without changing active theme
	req = httptest.NewRequest(http.MethodGet, "/theme-demo/berita_news", nil)
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /theme-demo/berita_news, got %d", rec.Code)
	}
	demoHTML := rec.Body.String()
	if !strings.Contains(demoHTML, "theme-berita_news") ||
		!strings.Contains(demoHTML, "Theme Preview:") ||
		!strings.Contains(demoHTML, "Global Markets Advance as Sovereign Infrastructure") ||
		!strings.Contains(demoHTML, "Chipmakers Unveil Low-Power Edge Inference Silicon") ||
		!strings.Contains(demoHTML, "gp-mag-feature") {
		t.Fatalf("expected rich English live demo content on /theme-demo/berita_news")
	}
	if strings.Contains(demoHTML, "Pasang Iklan") || strings.Contains(demoHTML, "Hubungi Kami") {
		t.Fatalf("unexpected Indonesian text in /theme-demo/berita_news")
	}

	// 8c. Conseil BizPro (bisnis_agency) rich ThemeForest-grade demo preview
	req = httptest.NewRequest(http.MethodGet, "/theme-demo/bisnis_agency", nil)
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /theme-demo/bisnis_agency, got %d", rec.Code)
	}
	bizHTML := rec.Body.String()
	for _, want := range []string{"Conseil BizPro", "Clear Financial &amp; Operational Strategy", "Retainer &amp; Advisory Engagements", "Managing Partners", "NORTHSTAR", "/static/img/demos/hero-conseil.jpg", "/static/img/demos/portrait-1.jpg", "gp-pricing-grid", "gp-team-grid"} {
		if !strings.Contains(bizHTML, want) {
			t.Fatalf("expected %q in Conseil BizPro live demo", want)
		}
	}
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), "theme-conference_pro") {
		t.Fatalf("expected active theme on / to remain conference_pro after demo preview")
	}

	// 9. Sayap plugin included in install + Sayap widgets & Style/Advanced rendering
	req = httptest.NewRequest(http.MethodGet, "/api/plugins", nil)
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"slug":"sayap","name":"Alates Sayap Page Builder"`) || !strings.Contains(rec.Body.String(), `"active":true`) {
		t.Fatalf("expected active sayap plugin in /api/plugins, got %d: %s", rec.Code, rec.Body.String())
	}

	elPage, _ := json.Marshal(models.ContentItem{
		Type:   "page",
		Status: "published",
		Title:  "Sayap Showcase",
		Slug:   "sayap-showcase",
		Blocks: []models.Block{
			{
				ID:     "el_c1",
				Type:   "counter",
				Props:  map[string]any{"icon": "🚀", "number": "999", "suffix": "+", "title": "Sayap Users", "align": "center"},
				Styles: map[string]string{"bgColor": "#f8fafc", "borderRadius": "12", "paddingTop": "20", "animation": "slide", "cssClass": "el-featured"},
			},
			{
				ID:   "el_acc",
				Type: "accordion",
				Props: map[string]any{
					"heading": "Sayap FAQ",
					"items":   []map[string]any{{"title": "Is it included?", "content": "<p>Yes, <strong>pre-installed</strong> with TinyMCE!</p>"}},
				},
			},
			{
				ID:    "el_prog",
				Type:  "progress",
				Props: map[string]any{"title": "Speed", "percent": 98, "barColor": "#92003B"},
			},
			{
				ID:    "el_icon",
				Type:  "icon_box",
				Props: map[string]any{"icon": "✨", "title": "Pixel Perfect", "description": "<p><em>3-tab</em> style controls</p>"},
			},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/contents", bytes.NewReader(elPage))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating sayap page, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/sayap-showcase", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /sayap-showcase, got %d", rec.Code)
	}
	elHTML := rec.Body.String()
	for _, want := range []string{"Sayap Users", "gp-anim-slide", "el-featured", "border-radius:12px", "Sayap FAQ", "<strong>pre-installed</strong>", "Speed", "Pixel Perfect", "<em>3-tab</em>"} {
		if !strings.Contains(elHTML, want) {
			t.Fatalf("expected %q in rendered Sayap page", want)
		}
	}

	// 10. Self-hosted TinyMCE asset embedded in binary
	req = httptest.NewRequest(http.MethodGet, "/static/vendor/tinymce/tinymce.min.js", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.Len() < 10000 {
		t.Fatalf("expected embedded tinymce.min.js (200 OK), got %d (len=%d)", rec.Code, rec.Body.Len())
	}

	// 11. Anonymous Usage Telemetry ping, stats & Shields badge
	pingBody := `{"instance_id":"alates-test-123456","version":"1.0.0","os":"linux","arch":"amd64","active_theme":"bisnis_agency","posts_count":5,"pages_count":3}`
	req = httptest.NewRequest(http.MethodPost, "/api/telemetry/ping", strings.NewReader(pingBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on telemetry ping, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/telemetry/stats", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"total_installations":1`) || !strings.Contains(rec.Body.String(), `"bisnis_agency"`) {
		t.Fatalf("expected aggregated telemetry stats, got %d: %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/telemetry/badge", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"message":"1"`) {
		t.Fatalf("expected shields badge json, got %d: %s", rec.Code, rec.Body.String())
	}
}
