package handlers

import (
	"fmt"
	"html"
	"html/template"
	"net/http"
	"strings"

	"alates/internal/auth"
	"alates/internal/db"
	"alates/internal/models"
	"alates/internal/plugins"
	"alates/internal/renderer"
)

func (s *Server) handleInstallPage(w http.ResponseWriter, r *http.Request) {
	installed, _ := s.Store.IsInstalled()
	if installed {
		http.Redirect(w, r, "/al-login", http.StatusFound)
		return
	}
	_ = s.Tmpl.ExecuteTemplate(w, "install.html", map[string]any{
		"Error": "",
	})
}

func (s *Server) handleInstallSubmit(w http.ResponseWriter, r *http.Request) {
	installed, _ := s.Store.IsInstalled()
	if installed {
		http.Redirect(w, r, "/al-login", http.StatusFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		_ = s.Tmpl.ExecuteTemplate(w, "install.html", map[string]any{"Error": "Invalid form submission"})
		return
	}
	siteTitle := strings.TrimSpace(r.FormValue("site_title"))
	tagline := strings.TrimSpace(r.FormValue("site_tagline"))
	username := strings.TrimSpace(r.FormValue("username"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	installDemo := r.FormValue("install_demo") == "1"

	if siteTitle == "" || username == "" || email == "" || len(password) < 6 {
		_ = s.Tmpl.ExecuteTemplate(w, "install.html", map[string]any{
			"Error": "Please fill all required fields (password minimum 6 characters).",
		})
		return
	}

	user, err := s.Store.InstallSite(siteTitle, tagline, username, email, password, installDemo)
	if err != nil {
		_ = s.Tmpl.ExecuteTemplate(w, "install.html", map[string]any{"Error": err.Error()})
		return
	}
	s.Auth.SetSessionCookie(w, user.ID)
	http.Redirect(w, r, "/al-admin", http.StatusFound)
}

func (s *Server) handleLoginPage(w http.ResponseWriter, r *http.Request) {
	installed, _ := s.Store.IsInstalled()
	if !installed {
		http.Redirect(w, r, "/install", http.StatusFound)
		return
	}
	if s.currentUser(r) != nil {
		http.Redirect(w, r, "/al-admin", http.StatusFound)
		return
	}
	settings, _ := s.Store.GetSettings()
	_ = s.Tmpl.ExecuteTemplate(w, "login.html", map[string]any{
		"SiteTitle": settings.SiteTitle,
		"Error":     "",
	})
}

func (s *Server) handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	settings, _ := s.Store.GetSettings()
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	user, err := s.Store.GetUserByUsername(username)
	if err != nil || user == nil || !auth.VerifyPassword(user.PasswordHash, password) {
		_ = s.Tmpl.ExecuteTemplate(w, "login.html", map[string]any{
			"SiteTitle": settings.SiteTitle,
			"Error":     "Invalid username or password.",
		})
		return
	}
	s.Auth.SetSessionCookie(w, user.ID)
	http.Redirect(w, r, "/al-admin", http.StatusFound)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	auth.ClearSessionCookie(w)
	http.Redirect(w, r, "/al-login", http.StatusFound)
}

func (s *Server) handleAdminPage(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.UserFromContext(r.Context())
	settings, _ := s.Store.GetSettings()
	_ = s.Tmpl.ExecuteTemplate(w, "admin.html", map[string]any{
		"User":     u,
		"Settings": settings,
	})
}

// --- Public Site Rendering ---

type publicPageData struct {
	Settings         models.SiteSettings
	SEOSettings      models.SEOSettings
	Title            string
	HeaderMenu       []models.MenuItem
	FooterMenu       []models.MenuItem
	HeadHooks        template.HTML
	BodyHTML         template.HTML
	HeaderAdHTML     template.HTML
	SidebarHTML      template.HTML
	PostBottomAdHTML template.HTML
	HasSidebar       bool
	Posts            []models.ContentItem
	Categories       []models.Category
	ActiveCat        string
	IsBlogArchive    bool
	SinglePost       *models.ContentItem
	IsLoggedIn       bool
	IsDemoPreview    bool
	DemoThemeName    string
}

func (s *Server) buildPublicBase(r *http.Request) (publicPageData, map[string]bool) {
	settings, _ := s.Store.GetSettings()
	seoSettings, _ := s.Store.GetSEOSettings()
	pluginStates, _ := s.Store.GetActivePlugins()
	headerMenu, _ := s.Store.ListMenu("header")
	footerMenu, _ := s.Store.ListMenu("footer")
	cats, _ := s.Store.ListCategories()

	headerWidgets, _ := s.Store.ListWidgets("header_ad", true)
	sidebarWidgets, _ := s.Store.ListWidgets("sidebar", true)
	postBottomWidgets, _ := s.Store.ListWidgets("post_bottom_ad", true)

	sidebarHTML := renderer.RenderWidgets("sidebar", sidebarWidgets, s.Store)
	return publicPageData{
		Settings:         settings,
		SEOSettings:      seoSettings,
		HeaderMenu:       headerMenu,
		FooterMenu:       footerMenu,
		Categories:       cats,
		HeaderAdHTML:     renderer.RenderWidgets("header_ad", headerWidgets, s.Store),
		SidebarHTML:      sidebarHTML,
		PostBottomAdHTML: renderer.RenderWidgets("post_bottom_ad", postBottomWidgets, s.Store),
		HasSidebar:       settings.ShowSidebar && strings.TrimSpace(string(sidebarHTML)) != "",
		IsLoggedIn:       s.currentUser(r) != nil,
	}, pluginStates
}

func fullRequestURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host + r.URL.Path
}

func (s *Server) handleThemeDemoPreview(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	data, pluginStates := s.buildPublicBase(r)
	demoSettings, title, blocks := db.BuildThemeDemo(slug, data.Settings)
	data.Settings = demoSettings

	themeName := slug
	for _, t := range renderer.AvailableThemes(slug) {
		if t.Slug == slug {
			themeName = t.Name
			break
		}
	}

	sidebarWidgets, _ := s.Store.ListWidgets("sidebar", true)
	if len(sidebarWidgets) == 0 && demoSettings.ShowSidebar {
		sidebarWidgets = []models.Widget{
			{Type: "sidebar_menu", Title: "Quick Navigation", Active: true, Props: map[string]any{"menu_location": "sidebar"}},
			{Type: "ad_banner", Title: "Sponsored Ad", Active: true, Props: map[string]any{
				"mode": "promo", "headline": "Place Your Ad Here",
				"description": "Ready-to-use 300x250 ad slot. Customize via Appearance → Widgets.",
				"buttonText": "Advertise With Us", "linkUrl": "#contact",
				"bgColor": "#1e293b", "textColor": "#ffffff", "showBadge": true, "badgeText": "Sponsored Ad",
			}},
			{Type: "categories", Title: "Categories", Active: true, Props: map[string]any{}},
		}
	}
	sidebarHTML := renderer.RenderWidgets("sidebar", sidebarWidgets, s.Store)
	data.SidebarHTML = sidebarHTML
	data.HasSidebar = demoSettings.ShowSidebar && strings.TrimSpace(string(sidebarHTML)) != ""
	data.IsLoggedIn = false
	data.IsDemoPreview = true
	data.DemoThemeName = themeName
	data.Title = "Live Demo: " + themeName + " — " + title
	data.BodyHTML = renderer.RenderBlocks(blocks, s.Store, "demo", pluginStates["contact-form"])
	_ = s.Tmpl.ExecuteTemplate(w, "public.html", data)
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	installed, _ := s.Store.IsInstalled()
	if !installed {
		http.Redirect(w, r, "/install", http.StatusFound)
		return
	}
	data, pluginStates := s.buildPublicBase(r)
	if data.Settings.HomepageMode == "posts" {
		s.renderBlogArchive(w, r, "")
		return
	}

	homePage, err := s.Store.GetHomepage()
	if err != nil || homePage == nil {
		// Fallback to blog archive if no static homepage is published yet
		s.renderBlogArchive(w, r, "")
		return
	}

	rawHTML := string(renderer.RenderBlocks(homePage.Blocks, s.Store, homePage.Slug, pluginStates["contact-form"]))
	ctx := plugins.RenderContext{Settings: data.Settings, SEOSettings: data.SEOSettings, Content: homePage, PageURL: "/", FullURL: fullRequestURL(r)}
	filtered := s.Plugins.RunContentFilters(pluginStates, ctx, rawHTML)

	data.Title = data.Settings.SiteTitle
	if data.Settings.SiteTagline != "" {
		data.Title += " — " + data.Settings.SiteTagline
	}
	data.HeadHooks = template.HTML(s.Plugins.RunHeadHooks(pluginStates, ctx))
	data.BodyHTML = template.HTML(filtered)
	_ = s.Tmpl.ExecuteTemplate(w, "public.html", data)
}

func (s *Server) handleBlogArchive(w http.ResponseWriter, r *http.Request) {
	installed, _ := s.Store.IsInstalled()
	if !installed {
		http.Redirect(w, r, "/install", http.StatusFound)
		return
	}
	s.renderBlogArchive(w, r, "")
}

func (s *Server) handleCategoryArchive(w http.ResponseWriter, r *http.Request) {
	installed, _ := s.Store.IsInstalled()
	if !installed {
		http.Redirect(w, r, "/install", http.StatusFound)
		return
	}
	s.renderBlogArchive(w, r, r.PathValue("slug"))
}

func (s *Server) renderBlogArchive(w http.ResponseWriter, r *http.Request, catSlug string) {
	data, pluginStates := s.buildPublicBase(r)
	posts, _ := s.Store.ListContents("post", "published", catSlug, data.Settings.PostsPerPage)
	ctx := plugins.RenderContext{Settings: data.Settings, SEOSettings: data.SEOSettings, PageURL: r.URL.Path, FullURL: fullRequestURL(r)}

	data.Title = "Blog — " + data.Settings.SiteTitle
	if catSlug != "" {
		data.Title = strings.Title(catSlug) + " — " + data.Settings.SiteTitle
	}
	data.IsBlogArchive = true
	data.ActiveCat = catSlug
	data.Posts = posts
	data.HeadHooks = template.HTML(s.Plugins.RunHeadHooks(pluginStates, ctx))
	_ = s.Tmpl.ExecuteTemplate(w, "public.html", data)
}

func (s *Server) handleSinglePost(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	post, err := s.Store.GetPublishedBySlug("post", slug)
	if err != nil || post == nil {
		http.NotFound(w, r)
		return
	}
	data, pluginStates := s.buildPublicBase(r)
	rawHTML := string(renderer.RenderBlocks(post.Blocks, s.Store, post.Slug, pluginStates["contact-form"]))
	ctx := plugins.RenderContext{Settings: data.Settings, SEOSettings: data.SEOSettings, Content: post, PageURL: r.URL.Path, FullURL: fullRequestURL(r)}
	filtered := s.Plugins.RunContentFilters(pluginStates, ctx, rawHTML)

	data.Title = post.Title + " — " + data.Settings.SiteTitle
	data.SinglePost = post
	data.HeadHooks = template.HTML(s.Plugins.RunHeadHooks(pluginStates, ctx))
	data.BodyHTML = template.HTML(filtered)
	_ = s.Tmpl.ExecuteTemplate(w, "public.html", data)
}

func (s *Server) handleSinglePage(w http.ResponseWriter, r *http.Request) {
	installed, _ := s.Store.IsInstalled()
	if !installed {
		http.Redirect(w, r, "/install", http.StatusFound)
		return
	}
	slug := r.PathValue("slug")
	page, err := s.Store.GetPublishedBySlug("page", slug)
	if err != nil || page == nil {
		http.NotFound(w, r)
		return
	}
	data, pluginStates := s.buildPublicBase(r)
	rawHTML := string(renderer.RenderBlocks(page.Blocks, s.Store, page.Slug, pluginStates["contact-form"]))
	ctx := plugins.RenderContext{Settings: data.Settings, SEOSettings: data.SEOSettings, Content: page, PageURL: r.URL.Path, FullURL: fullRequestURL(r)}
	filtered := s.Plugins.RunContentFilters(pluginStates, ctx, rawHTML)

	data.Title = page.Title + " — " + data.Settings.SiteTitle
	data.HeadHooks = template.HTML(s.Plugins.RunHeadHooks(pluginStates, ctx))
	data.BodyHTML = template.HTML(filtered)
	_ = s.Tmpl.ExecuteTemplate(w, "public.html", data)
}

func (s *Server) handleSitemap(w http.ResponseWriter, r *http.Request) {
	states, _ := s.Store.GetActivePlugins()
	if !states["seo-sitemap"] {
		http.NotFound(w, r)
		return
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	base := scheme + "://" + r.Host
	pages, _ := s.Store.ListContents("page", "published", "", 200)
	posts, _ := s.Store.ListContents("post", "published", "", 200)

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	sb.WriteString(fmt.Sprintf("  <url><loc>%s/</loc></url>\n", html.EscapeString(base)))
	sb.WriteString(fmt.Sprintf("  <url><loc>%s/blog</loc></url>\n", html.EscapeString(base)))
	for _, p := range pages {
		if p.IsHomepage {
			continue
		}
		sb.WriteString(fmt.Sprintf("  <url><loc>%s/%s</loc><lastmod>%s</lastmod></url>\n",
			html.EscapeString(base), html.EscapeString(p.Slug), p.UpdatedAt.Format("2006-01-02")))
	}
	for _, p := range posts {
		sb.WriteString(fmt.Sprintf("  <url><loc>%s/post/%s</loc><lastmod>%s</lastmod></url>\n",
			html.EscapeString(base), html.EscapeString(p.Slug), p.UpdatedAt.Format("2006-01-02")))
	}
	sb.WriteString(`</urlset>`)
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(sb.String()))
}

func (s *Server) handleRobots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	_, _ = fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /al-admin\nSitemap: %s://%s/sitemap.xml\n", scheme, r.Host)
}
