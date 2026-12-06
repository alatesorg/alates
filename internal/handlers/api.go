package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"alates/internal/auth"
	"alates/internal/models"
	"alates/internal/renderer"
)

func (s *Server) handleAPIMe(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	stats, _ := s.Store.GetStats()
	settings, _ := s.Store.GetSettings()
	writeJSON(w, http.StatusOK, map[string]any{
		"user":     u,
		"stats":    stats,
		"settings": settings,
	})
}

// --- Contents (Posts & Pages) ---

func (s *Server) handleAPIListContents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, err := s.Store.ListContents(q.Get("type"), q.Get("status"), q.Get("category"), 0)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []models.ContentItem{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAPIGetContent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	item, err := s.Store.GetContentByID(id)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if item == nil {
		writeJSONError(w, http.StatusNotFound, "Content not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleAPICreateContent(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var item models.ContentItem
	if err := decodeJSON(r, &item); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	item.ID = 0
	item.AuthorID = u.ID
	saved, err := s.Store.SaveContent(&item)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleAPIUpdateContent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	existing, err := s.Store.GetContentByID(id)
	if err != nil || existing == nil {
		writeJSONError(w, http.StatusNotFound, "Content not found")
		return
	}
	var item models.ContentItem
	if err := decodeJSON(r, &item); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	item.ID = id
	if item.Type == "" {
		item.Type = existing.Type
	}
	item.AuthorID = existing.AuthorID
	saved, err := s.Store.SaveContent(&item)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleAPIDeleteContent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := s.Store.DeleteContent(id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// --- Categories ---

func (s *Server) handleAPIListCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := s.Store.ListCategories()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cats)
}

func (s *Server) handleAPICreateCategory(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string `json:"name"`
		Slug        string `json:"slug"`
		Description string `json:"description"`
	}
	if err := decodeJSON(r, &body); err != nil || strings.TrimSpace(body.Name) == "" {
		writeJSONError(w, http.StatusBadRequest, "Category name is required")
		return
	}
	cat, err := s.Store.CreateCategory(body.Name, body.Slug, body.Description)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, cat)
}

func (s *Server) handleAPIDeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := s.Store.DeleteCategory(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// --- Media Library ---

func (s *Server) handleAPIListMedia(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListMedia()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []models.MediaItem{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleAPIUploadMedia(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, 16<<20) // 16 MB max upload
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeJSONError(w, http.StatusBadRequest, "File too large (max 16MB)")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Missing file field")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{
		".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true, ".pdf": true,
	}
	if !allowed[ext] {
		writeJSONError(w, http.StatusBadRequest, "Unsupported file type")
		return
	}

	safeName := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), sanitizeFilename(strings.TrimSuffix(header.Filename, ext)), ext)
	dstPath := filepath.Join(s.Cfg.UploadDir, safeName)
	dst, err := os.Create(dstPath)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	size, err := io.Copy(dst, file)
	_ = dst.Close()
	if err != nil {
		_ = os.Remove(dstPath)
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	saved, err := s.Store.CreateMedia(&models.MediaItem{
		Filename:   safeName,
		OrigName:   header.Filename,
		URL:        "/uploads/" + safeName,
		MimeType:   mimeType,
		SizeBytes:  size,
		AltText:    strings.TrimSuffix(header.Filename, ext),
		UploadedBy: u.ID,
	})
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleAPIDeleteMedia(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	item, err := s.Store.GetMediaByID(id)
	if err != nil || item == nil {
		writeJSONError(w, http.StatusNotFound, "Media not found")
		return
	}
	_ = os.Remove(filepath.Join(s.Cfg.UploadDir, item.Filename))
	if err := s.Store.DeleteMedia(id); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func sanitizeFilename(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "media"
	}
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

// --- Menus ---

func (s *Server) handleAPIGetMenus(w http.ResponseWriter, r *http.Request) {
	header, _ := s.Store.ListMenu("header")
	sidebar, _ := s.Store.ListMenu("sidebar")
	footer, _ := s.Store.ListMenu("footer")
	if header == nil {
		header = []models.MenuItem{}
	}
	if sidebar == nil {
		sidebar = []models.MenuItem{}
	}
	if footer == nil {
		footer = []models.MenuItem{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"header":  header,
		"sidebar": sidebar,
		"footer":  footer,
	})
}

func (s *Server) handleAPISaveMenu(w http.ResponseWriter, r *http.Request) {
	loc := r.PathValue("location")
	if loc != "header" && loc != "footer" && loc != "sidebar" {
		writeJSONError(w, http.StatusBadRequest, "Location must be header, sidebar, or footer")
		return
	}
	var items []models.MenuItem
	if err := decodeJSON(r, &items); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := s.Store.ReplaceMenu(loc, items); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	saved, _ := s.Store.ListMenu(loc)
	writeJSON(w, http.StatusOK, saved)
}

// --- Widgets ---

func (s *Server) handleAPIGetWidgets(w http.ResponseWriter, r *http.Request) {
	sidebar, _ := s.Store.ListWidgets("sidebar", false)
	headerAd, _ := s.Store.ListWidgets("header_ad", false)
	postBottomAd, _ := s.Store.ListWidgets("post_bottom_ad", false)
	if sidebar == nil {
		sidebar = []models.Widget{}
	}
	if headerAd == nil {
		headerAd = []models.Widget{}
	}
	if postBottomAd == nil {
		postBottomAd = []models.Widget{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"sidebar":        sidebar,
		"header_ad":      headerAd,
		"post_bottom_ad": postBottomAd,
	})
}

func (s *Server) handleAPISaveWidgets(w http.ResponseWriter, r *http.Request) {
	area := r.PathValue("area")
	if area != "sidebar" && area != "header_ad" && area != "post_bottom_ad" {
		writeJSONError(w, http.StatusBadRequest, "Invalid widget area")
		return
	}
	var items []models.Widget
	if err := decodeJSON(r, &items); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	for i := range items {
		items[i].Area = area
	}
	if err := s.Store.ReplaceAreaWidgets(area, items); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	saved, _ := s.Store.ListWidgets(area, false)
	if saved == nil {
		saved = []models.Widget{}
	}
	writeJSON(w, http.StatusOK, saved)
}

// --- Themes & Plugins & Settings ---

func (s *Server) handleAPIListThemes(w http.ResponseWriter, r *http.Request) {
	settings, _ := s.Store.GetSettings()
	writeJSON(w, http.StatusOK, renderer.AvailableThemes(settings.ActiveTheme))
}

func (s *Server) handleAPIActivateTheme(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug string `json:"slug"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	settings, _ := s.Store.GetSettings()
	settings.ActiveTheme = body.Slug
	for _, t := range renderer.AvailableThemes(body.Slug) {
		if t.Slug == body.Slug && t.PrimaryColor != "" {
			settings.PrimaryColor = t.PrimaryColor
			settings.AccentColor = t.Accent
			break
		}
	}
	if err := s.Store.SaveSettings(settings); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, renderer.AvailableThemes(settings.ActiveTheme))
}

func (s *Server) handleAPIApplyThemeDemo(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	var body struct {
		Slug string `json:"slug"`
	}
	if err := decodeJSON(r, &body); err != nil || body.Slug == "" {
		writeJSONError(w, http.StatusBadRequest, "Theme slug required")
		return
	}
	page, err := s.Store.ApplyThemeDemo(body.Slug, u.ID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"themes": renderer.AvailableThemes(body.Slug),
		"page":   page,
	})
}

func (s *Server) handleAPIGetSEO(w http.ResponseWriter, r *http.Request) {
	seo, err := s.Store.GetSEOSettings()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, seo)
}

func (s *Server) handleAPISaveSEO(w http.ResponseWriter, r *http.Request) {
	var seo models.SEOSettings
	if err := decodeJSON(r, &seo); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := s.Store.SaveSEOSettings(seo); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, seo)
}

func (s *Server) handleAPIListPlugins(w http.ResponseWriter, r *http.Request) {
	states, _ := s.Store.GetActivePlugins()
	writeJSON(w, http.StatusOK, s.Plugins.List(states))
}

func (s *Server) handleAPITogglePlugin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug   string `json:"slug"`
		Active bool   `json:"active"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	states, _ := s.Store.GetActivePlugins()
	states[body.Slug] = body.Active
	if err := s.Store.SaveActivePlugins(states); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Plugins.List(states))
}

func (s *Server) handleAPIGetSettings(w http.ResponseWriter, r *http.Request) {
	settings, err := s.Store.GetSettings()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

func (s *Server) handleAPISaveSettings(w http.ResponseWriter, r *http.Request) {
	var settings models.SiteSettings
	if err := decodeJSON(r, &settings); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if err := s.Store.SaveSettings(settings); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, settings)
}

// --- Users ---

func (s *Server) handleAPIListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.Store.ListUsers()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) handleAPICreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username    string `json:"username"`
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
		Role        string `json:"role"`
		Password    string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	u, err := s.Store.CreateUser(body.Username, body.Email, body.DisplayName, body.Role, body.Password)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) handleAPIDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	if err := s.Store.DeleteUser(id); err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// --- Contact Form & Public Headless API ---

func (s *Server) handleContactSubmit(w http.ResponseWriter, r *http.Request) {
	states, _ := s.Store.GetActivePlugins()
	if !states["contact-form"] {
		writeJSONError(w, http.StatusForbidden, "Contact form plugin is disabled")
		return
	}
	var body models.ContactSubmission
	if err := decodeJSON(r, &body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid submission")
		return
	}
	if strings.TrimSpace(body.Name) == "" || strings.TrimSpace(body.Email) == "" || strings.TrimSpace(body.Message) == "" {
		writeJSONError(w, http.StatusBadRequest, "All fields are required")
		return
	}
	if err := s.Store.SaveContactSubmission(&body); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"message": "Thank you! Your message has been received."})
}

func (s *Server) handleAPIListContacts(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.ListContactSubmissions()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list == nil {
		list = []models.ContactSubmission{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handlePublicAPISite(w http.ResponseWriter, r *http.Request) {
	settings, _ := s.Store.GetSettings()
	header, _ := s.Store.ListMenu("header")
	footer, _ := s.Store.ListMenu("footer")
	writeJSON(w, http.StatusOK, map[string]any{
		"name":        settings.SiteTitle,
		"description": settings.SiteTagline,
		"theme":       settings.ActiveTheme,
		"menus": map[string]any{
			"header": header,
			"footer": footer,
		},
	})
}

func (s *Server) handlePublicAPIPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := s.Store.ListContents("post", "published", r.URL.Query().Get("category"), 50)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if posts == nil {
		posts = []models.ContentItem{}
	}
	writeJSON(w, http.StatusOK, posts)
}

func (s *Server) handlePublicAPIPages(w http.ResponseWriter, r *http.Request) {
	pages, err := s.Store.ListContents("page", "published", "", 50)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if pages == nil {
		pages = []models.ContentItem{}
	}
	writeJSON(w, http.StatusOK, pages)
}

func (s *Server) handleTelemetryPing(w http.ResponseWriter, r *http.Request) {
	var p models.TelemetryPing
	if err := decodeJSON(r, &p); err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	p.InstanceID = strings.TrimSpace(p.InstanceID)
	if len(p.InstanceID) < 8 || len(p.InstanceID) > 64 {
		writeJSONError(w, http.StatusBadRequest, "Invalid instance_id")
		return
	}
	if err := s.Store.RecordTelemetryPing(p); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTelemetryStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	stats, err := s.Store.GetTelemetryStats()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleTelemetryBadge(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	stats, _ := s.Store.GetTelemetryStats()
	writeJSON(w, http.StatusOK, map[string]any{
		"schemaVersion": 1,
		"label":         "active sites",
		"message":       fmt.Sprintf("%d", stats.TotalInstallations),
		"color":         "ea580c",
	})
}
