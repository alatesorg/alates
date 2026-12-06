package handlers

import (
	"encoding/json"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"alates/internal/auth"
	"alates/internal/config"
	"alates/internal/db"
	"alates/internal/models"
	"alates/internal/plugins"
	"alates/web"
)

// Server wires together DB store, auth, plugin registry, templates, and HTTP routes.
type Server struct {
	Cfg     *config.Config
	Store   *db.Store
	Auth    *auth.Manager
	Plugins *plugins.Registry
	Tmpl    *template.Template
}

// NewServer initializes templates, upload directory, and returns a ready Server.
func NewServer(cfg *config.Config, store *db.Store, authMgr *auth.Manager, reg *plugins.Registry) (*Server, error) {
	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		return nil, err
	}
	tmpl, err := template.New("").Funcs(template.FuncMap{
		"safeHTML": func(s string) template.HTML { return template.HTML(s) },
		"safeCSS":  func(s string) template.CSS { return template.CSS(s) },
	}).ParseFS(web.FS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{
		Cfg:     cfg,
		Store:   store,
		Auth:    authMgr,
		Plugins: reg,
		Tmpl:    tmpl,
	}, nil
}

// Routes registers all public, admin, static, and REST API endpoints.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// Embedded static assets
	staticSub, _ := fs.Sub(web.FS, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))

	// Uploaded media files
	mux.HandleFunc("GET /uploads/{file}", s.handleServeUpload)

	// Setup wizard & authentication
	mux.HandleFunc("GET /install", s.handleInstallPage)
	mux.HandleFunc("POST /install", s.handleInstallSubmit)
	mux.HandleFunc("GET /al-login", s.handleLoginPage)
	mux.HandleFunc("POST /al-login", s.handleLoginSubmit)
	mux.HandleFunc("POST /al-logout", s.handleLogout)

	// Admin Dashboard (SPA shell) & Theme Demo Live Preview
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/al-admin", http.StatusFound)
	})
	mux.HandleFunc("GET /rp-admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/al-admin", http.StatusFound)
	})
	mux.HandleFunc("GET /rp-login", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/al-login", http.StatusFound)
	})
	mux.HandleFunc("GET /al-admin", s.requireAdminPage(s.handleAdminPage))
	mux.HandleFunc("GET /al-admin/", s.requireAdminPage(s.handleAdminPage))
	mux.HandleFunc("GET /theme-demo/{slug}", s.requireAdminPage(s.handleThemeDemoPreview))

	// Public Headless REST API (WordPress /wp-json equivalent)
	mux.HandleFunc("GET /api/v1/site", s.handlePublicAPISite)
	mux.HandleFunc("GET /api/v1/posts", s.handlePublicAPIPosts)
	mux.HandleFunc("GET /api/v1/pages", s.handlePublicAPIPages)
	mux.HandleFunc("POST /api/contact", s.handleContactSubmit)
	mux.HandleFunc("POST /api/telemetry/ping", s.handleTelemetryPing)
	mux.HandleFunc("GET /api/telemetry/stats", s.handleTelemetryStats)
	mux.HandleFunc("GET /api/telemetry/badge", s.handleTelemetryBadge)

	// Authenticated Admin REST API
	mux.HandleFunc("GET /api/me", s.requireAdminAPI(s.handleAPIMe))
	mux.HandleFunc("GET /api/contents", s.requireAdminAPI(s.handleAPIListContents))
	mux.HandleFunc("POST /api/contents", s.requireAdminAPI(s.handleAPICreateContent))
	mux.HandleFunc("GET /api/contents/{id}", s.requireAdminAPI(s.handleAPIGetContent))
	mux.HandleFunc("PUT /api/contents/{id}", s.requireAdminAPI(s.handleAPIUpdateContent))
	mux.HandleFunc("DELETE /api/contents/{id}", s.requireAdminAPI(s.handleAPIDeleteContent))

	mux.HandleFunc("GET /api/categories", s.requireAdminAPI(s.handleAPIListCategories))
	mux.HandleFunc("POST /api/categories", s.requireAdminAPI(s.handleAPICreateCategory))
	mux.HandleFunc("DELETE /api/categories/{id}", s.requireAdminAPI(s.handleAPIDeleteCategory))

	mux.HandleFunc("GET /api/media", s.requireAdminAPI(s.handleAPIListMedia))
	mux.HandleFunc("POST /api/media", s.requireAdminAPI(s.handleAPIUploadMedia))
	mux.HandleFunc("DELETE /api/media/{id}", s.requireAdminAPI(s.handleAPIDeleteMedia))

	mux.HandleFunc("GET /api/menus", s.requireAdminAPI(s.handleAPIGetMenus))
	mux.HandleFunc("PUT /api/menus/{location}", s.requireAdminAPI(s.handleAPISaveMenu))

	mux.HandleFunc("GET /api/widgets", s.requireAdminAPI(s.handleAPIGetWidgets))
	mux.HandleFunc("PUT /api/widgets/{area}", s.requireAdminAPI(s.handleAPISaveWidgets))

	mux.HandleFunc("GET /api/themes", s.requireAdminAPI(s.handleAPIListThemes))
	mux.HandleFunc("POST /api/themes/activate", s.requireAdminAPI(s.handleAPIActivateTheme))
	mux.HandleFunc("POST /api/themes/demo", s.requireAdminAPI(s.handleAPIApplyThemeDemo))

	mux.HandleFunc("GET /api/seo", s.requireAdminAPI(s.handleAPIGetSEO))
	mux.HandleFunc("PUT /api/seo", s.requireAdminAPI(s.handleAPISaveSEO))

	mux.HandleFunc("GET /api/plugins", s.requireAdminAPI(s.handleAPIListPlugins))
	mux.HandleFunc("POST /api/plugins/toggle", s.requireAdminAPI(s.handleAPITogglePlugin))

	mux.HandleFunc("GET /api/settings", s.requireAdminAPI(s.handleAPIGetSettings))
	mux.HandleFunc("PUT /api/settings", s.requireAdminAPI(s.handleAPISaveSettings))

	mux.HandleFunc("GET /api/users", s.requireAdminAPI(s.handleAPIListUsers))
	mux.HandleFunc("POST /api/users", s.requireAdminAPI(s.handleAPICreateUser))
	mux.HandleFunc("DELETE /api/users/{id}", s.requireAdminAPI(s.handleAPIDeleteUser))

	mux.HandleFunc("GET /api/contact", s.requireAdminAPI(s.handleAPIListContacts))

	// Claude AI Designer REST API & MCP Tool Server
	mux.HandleFunc("GET /api/ai/claude/config", s.requireAdminAPI(s.handleAPIClaudeConfigGet))
	mux.HandleFunc("POST /api/ai/claude/config", s.requireAdminAPI(s.handleAPIClaudeConfigSave))
	mux.HandleFunc("POST /api/ai/claude/design", s.requireAdminAPI(s.handleAPIClaudeDesign))
	mux.HandleFunc("POST /api/ai/claude/apply-json", s.requireAdminAPI(s.handleAPIClaudeApplyJSON))
	mux.HandleFunc("POST /mcp", s.handleMCP)

	// SEO / Crawlers / Feeds
	mux.HandleFunc("GET /sitemap.xml", s.handleSitemap)
	mux.HandleFunc("GET /robots.txt", s.handleRobots)
	mux.HandleFunc("GET /feed", s.handleRSSFeed)
	mux.HandleFunc("GET /rss.xml", s.handleRSSFeed)

	// Public Frontend (respects Maintenance Mode when active)
	mux.HandleFunc("GET /blog", s.withMaintenanceCheck(s.handleBlogArchive))
	mux.HandleFunc("GET /category/{slug}", s.withMaintenanceCheck(s.handleCategoryArchive))
	mux.HandleFunc("GET /post/{slug}", s.withMaintenanceCheck(s.handleSinglePost))
	mux.HandleFunc("GET /{slug}", s.withMaintenanceCheck(s.handleSinglePage))
	mux.HandleFunc("GET /", s.withMaintenanceCheck(s.handleHome))

	return s.withSecurityHeaders(mux)
}

func (s *Server) currentUser(r *http.Request) *models.User {
	c, err := r.Cookie(auth.SessionCookieName)
	if err != nil || c.Value == "" {
		return nil
	}
	uid, err := s.Auth.ParseToken(c.Value)
	if err != nil {
		return nil
	}
	u, err := s.Store.GetUserByID(uid)
	if err != nil {
		return nil
	}
	return u
}

func (s *Server) requireAdminPage(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		installed, _ := s.Store.IsInstalled()
		if !installed {
			http.Redirect(w, r, "/install", http.StatusFound)
			return
		}
		u := s.currentUser(r)
		if u == nil {
			http.Redirect(w, r, "/al-login", http.StatusFound)
			return
		}
		next(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}
}

func (s *Server) requireAdminAPI(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u := s.currentUser(r)
		if u == nil {
			writeJSONError(w, http.StatusUnauthorized, "Authentication required")
			return
		}
		next(w, r.WithContext(auth.WithUser(r.Context(), u)))
	}
}

func (s *Server) handleServeUpload(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.PathValue("file"))
	if name == "." || name == "/" || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(s.Cfg.UploadDir, name)
	http.ServeFile(w, r, full)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4<<20)).Decode(dst)
}
