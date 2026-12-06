package main

import (
	"bytes"
	"html/template"
	"log"
	"os"
	"path/filepath"
	"strings"

	"alates/internal/db"
	"alates/internal/models"
	"alates/internal/renderer"
)

type demoPageData struct {
	Title            string
	Settings         models.SiteSettings
	SEOSettings      models.SEOSettings
	HeaderMenu       []models.MenuItem
	FooterMenu       []models.MenuItem
	Categories       []models.Category
	HeaderAdHTML     template.HTML
	SidebarHTML      template.HTML
	PostBottomAdHTML template.HTML
	HasSidebar       bool
	HeadHooks        template.HTML
	BodyHTML         template.HTML
	IsLoggedIn       bool
	IsDemoPreview    bool
	DemoThemeName    string
	IsBlogArchive    bool
	ActiveCat        string
	Posts            []models.ContentItem
	SinglePost       *models.ContentItem
}

func main() {
	tmpDB := filepath.Join(os.TempDir(), "alates_export_demos.db")
	_ = os.Remove(tmpDB)
	defer os.Remove(tmpDB)

	store, err := db.Open(tmpDB)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	tmpl, err := template.ParseFiles("web/templates/public.html")
	if err != nil {
		log.Fatal(err)
	}

	baseSettings := models.SiteSettings{
		SiteTitle:    "Alates Demo",
		SiteTagline:  "Collaborative Content Ecosystem",
		LogoURL:      "/assets/alates-logo.png",
		FooterText:   "Alates CMS Showcase — alates.org",
		PostsPerPage: 10,
	}

	headerMenu := []models.MenuItem{
		{Label: "Home", URL: "#top"},
		{Label: "Services", URL: "#services"},
		{Label: "Team", URL: "#team"},
		{Label: "Contact", URL: "#contact"},
		{Label: "← Back to alates.org", URL: "/"},
	}
	footerMenu := []models.MenuItem{
		{Label: "Home", URL: "/"},
		{Label: "Themes", URL: "/#themes"},
		{Label: "GitHub", URL: "https://github.com/alatesorg/alates", Target: "_blank"},
	}

	sidebarWidgets := []models.Widget{
		{Type: "sidebar_menu", Title: "Quick Navigation", Active: true, Props: map[string]any{"menu_location": "sidebar"}},
		{Type: "ad_banner", Title: "Sponsored Ad", Active: true, Props: map[string]any{
			"mode": "promo", "headline": "Place Your Ad Here",
			"description": "Ready-to-use 300x250 ad slot. Customize via Appearance -> Widgets.",
			"buttonText": "Advertise With Us", "linkUrl": "#contact",
			"bgColor": "#1e293b", "textColor": "#ffffff", "showBadge": true, "badgeText": "Sponsored Ad",
		}},
		{Type: "text_html", Title: "About Publication", Active: true, Props: map[string]any{
			"html": "<p>Built with <strong>Alates CMS</strong> single-binary Go rendering and Sayap Visual Builder.</p>",
		}},
	}
	sidebarHTML := renderer.RenderWidgets("sidebar", sidebarWidgets, store)

	for _, t := range renderer.AvailableThemes("") {
		demoSettings, title, blocks := db.BuildThemeDemo(t.Slug, baseSettings)
		body := renderer.RenderBlocks(blocks, store, "demo", true)
		data := demoPageData{
			Title:         t.Name + " — " + title + " | Alates Demo",
			Settings:      demoSettings,
			HeaderMenu:    headerMenu,
			FooterMenu:    footerMenu,
			SidebarHTML:   sidebarHTML,
			HasSidebar:    demoSettings.ShowSidebar,
			BodyHTML:      body,
			IsDemoPreview: true,
			DemoThemeName: t.Name,
		}
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, "public.html", data); err != nil {
			log.Fatalf("render %s: %v", t.Slug, err)
		}
		htmlOut := buf.String()
		htmlOut = strings.ReplaceAll(htmlOut, `"/static/css/themes.css"`, `"/assets/themes.css"`)
		htmlOut = strings.ReplaceAll(htmlOut, `"/static/img/alates-logo.png"`, `"/assets/alates-logo.png"`)
		htmlOut = strings.ReplaceAll(htmlOut, `"/static/img/demos/`, `"/assets/demos/`)

		outDir := filepath.Join("site", "demos", t.Slug)
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(outDir, "index.html"), []byte(htmlOut), 0o644); err != nil {
			log.Fatal(err)
		}
	}
	log.Println("Exported all static theme demos to site/demos/")
}
