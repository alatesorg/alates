package handlers

import (
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"
)

type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	AtomNS  string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title         string    `xml:"title"`
	Link          string    `xml:"link"`
	Description   string    `xml:"description"`
	Language      string    `xml:"language,omitempty"`
	LastBuildDate string    `xml:"lastBuildDate,omitempty"`
	AtomLink      rssAtom   `xml:"atom:link"`
	Items         []rssItem `xml:"item"`
}

type rssAtom struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
	Category    string `xml:"category,omitempty"`
}

func (s *Server) requestBaseURL(r *http.Request, canonical string) string {
	if base := strings.TrimRight(strings.TrimSpace(canonical), "/"); base != "" {
		return base
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if host == "" {
		host = "localhost:8080"
	}
	return scheme + "://" + host
}

func (s *Server) handleRSSFeed(w http.ResponseWriter, r *http.Request) {
	states, _ := s.Store.GetActivePlugins()
	if !states["rss-feed"] {
		http.NotFound(w, r)
		return
	}

	settings, _ := s.Store.GetSettings()
	seo, _ := s.Store.GetSEOSettings()
	posts, _ := s.Store.ListContents("post", "published", "", 30)

	base := s.requestBaseURL(r, seo.CanonicalBaseURL)
	desc := strings.TrimSpace(seo.DefaultDescription)
	if desc == "" {
		desc = settings.SiteTagline
	}
	if desc == "" {
		desc = settings.SiteTitle + " — Latest Articles"
	}

	items := make([]rssItem, 0, len(posts))
	lastBuild := time.Now().UTC()
	for i, p := range posts {
		if i == 0 && !p.UpdatedAt.IsZero() {
			lastBuild = p.UpdatedAt.UTC()
		}
		pubTime := p.CreatedAt
		if pubTime.IsZero() {
			pubTime = p.UpdatedAt
		}
		if pubTime.IsZero() {
			pubTime = time.Now().UTC()
		}
		link := fmt.Sprintf("%s/post/%s", base, p.Slug)
		summary := strings.TrimSpace(p.Excerpt)
		if summary == "" {
			summary = p.Title
		}
		items = append(items, rssItem{
			Title:       p.Title,
			Link:        link,
			GUID:        link,
			PubDate:     pubTime.UTC().Format(time.RFC1123Z),
			Description: summary,
			Category:    p.CategoryName,
		})
	}

	doc := rssDocument{
		Version: "2.0",
		AtomNS:  "http://www.w3.org/2005/Atom",
		Channel: rssChannel{
			Title:         settings.SiteTitle,
			Link:          base + "/",
			Description:   desc,
			Language:      "en",
			LastBuildDate: lastBuild.Format(time.RFC1123Z),
			AtomLink: rssAtom{
				Href: base + "/feed",
				Rel:  "self",
				Type: "application/rss+xml",
			},
			Items: items,
		},
	}

	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(xml.Header))
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(doc)
}

func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if states, err := s.Store.GetActivePlugins(); err == nil && states["security-headers"] {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "SAMEORIGIN")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withMaintenanceCheck(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		installed, _ := s.Store.IsInstalled()
		if installed && s.currentUser(r) == nil {
			if states, err := s.Store.GetActivePlugins(); err == nil && states["maintenance-mode"] {
				settings, _ := s.Store.GetSettings()
				title := html.EscapeString(settings.SiteTitle)
				if title == "" {
					title = "Site Maintenance"
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Retry-After", "3600")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = fmt.Fprintf(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>%s — Scheduled Maintenance</title><style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#f8fafc;color:#0f172a;font-family:system-ui,-apple-system,sans-serif;padding:24px}.card{max-width:480px;background:#fff;border:1px solid #e2e8f0;border-radius:14px;padding:36px 32px;text-align:center;box-shadow:0 12px 30px rgba(15,23,42,.06)}h1{margin:0 0 10px;font-size:1.5rem}p{margin:0 0 20px;color:#475569;line-height:1.6}a{color:#2563eb;text-decoration:none;font-size:.9rem;font-weight:600}</style></head><body><main class="card"><h1>%s is under maintenance</h1><p>We are performing quick updates and will be back shortly. Thank you for your patience.</p><a href="/al-login">Administrator Sign In</a></main></body></html>`, title, title)
				return
			}
		}
		next(w, r)
	}
}
