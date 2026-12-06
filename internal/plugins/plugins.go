package plugins

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"alates/internal/models"
)

// HeadHook injects HTML tags into the public <head>.
type HeadHook func(ctx RenderContext) string

// ContentFilter transforms rendered HTML content (WordPress `the_content` filter equivalent).
type ContentFilter func(ctx RenderContext, renderedHTML string) string

// RenderContext carries page/post/settings data into plugin hooks.
type RenderContext struct {
	Settings    models.SiteSettings
	SEOSettings models.SEOSettings
	Content     *models.ContentItem
	PageURL     string
	FullURL     string
}

// Plugin defines a modular Alates extension.
type Plugin struct {
	Info          models.PluginInfo
	OnHead        HeadHook
	FilterContent ContentFilter
}

// Registry manages registered plugins and evaluates active hooks.
type Registry struct {
	ordered []*Plugin
	bySlug  map[string]*Plugin
}

// NewRegistry creates a Registry preloaded with Alates's built-in open-source plugins.
func NewRegistry() *Registry {
	r := &Registry{
		bySlug: make(map[string]*Plugin),
	}
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "sayap",
			Name:        "Alates Sayap Page Builder",
			Version:     "2.0.0",
			Author:      "Alates Core",
			Description: "Visual drag-and-drop website builder with TinyMCE WYSIWYG, Content/Style/Advanced tabs, Navigator, Undo/Redo History, Templates Library & 20+ widgets.",
		},
	})

	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "seo-sitemap",
			Name:        "Alates SEO Pro & Sitemap XML",
			Version:     "2.0.0",
			Author:      "Alates Core",
			Description: "Yoast/RankMath-style SEO suite: Meta Tags, OpenGraph, Twitter Cards, Canonical URLs, Schema.org JSON-LD, /robots.txt, and /sitemap.xml.",
		},
		OnHead: func(ctx RenderContext) string {
			title := ctx.Settings.SiteTitle
			desc := ctx.SEOSettings.DefaultDescription
			if desc == "" {
				desc = ctx.Settings.SiteTagline
			}
			ogType := "website"
			ogImage := ctx.SEOSettings.DefaultOGImage
			if ctx.Content != nil {
				if ctx.Content.SEOTitle != "" {
					title = ctx.Content.SEOTitle
				} else if ctx.Content.Title != "" {
					title = ctx.Content.Title + " — " + ctx.Settings.SiteTitle
				}
				if ctx.Content.SEODesc != "" {
					desc = ctx.Content.SEODesc
				} else if ctx.Content.Excerpt != "" {
					desc = ctx.Content.Excerpt
				}
				if ctx.Content.FeaturedImage != "" {
					ogImage = ctx.Content.FeaturedImage
				}
				if ctx.Content.Type == "post" {
					ogType = "article"
				}
			}
			canonical := ctx.FullURL
			if ctx.SEOSettings.CanonicalBaseURL != "" && ctx.PageURL != "" {
				canonical = strings.TrimRight(ctx.SEOSettings.CanonicalBaseURL, "/") + ctx.PageURL
			}

			var sb strings.Builder
			if ctx.SEOSettings.GoogleVerification != "" {
				sb.WriteString(fmt.Sprintf(`<meta name="google-site-verification" content="%s">`+"\n", html.EscapeString(ctx.SEOSettings.GoogleVerification)))
			}
			if ctx.Content != nil && ctx.Content.Status == "draft" && ctx.SEOSettings.NoIndexDrafts {
				sb.WriteString(`<meta name="robots" content="noindex,nofollow">` + "\n")
			}
			if canonical != "" {
				sb.WriteString(fmt.Sprintf(`<link rel="canonical" href="%s">`+"\n", html.EscapeString(canonical)))
			}
			sb.WriteString(fmt.Sprintf(`<meta name="description" content="%s">`+"\n", html.EscapeString(desc)))
			sb.WriteString(fmt.Sprintf(`<meta property="og:title" content="%s">`+"\n", html.EscapeString(title)))
			sb.WriteString(fmt.Sprintf(`<meta property="og:description" content="%s">`+"\n", html.EscapeString(desc)))
			sb.WriteString(fmt.Sprintf(`<meta property="og:type" content="%s">`+"\n", ogType))
			if canonical != "" {
				sb.WriteString(fmt.Sprintf(`<meta property="og:url" content="%s">`+"\n", html.EscapeString(canonical)))
			}
			if ogImage != "" {
				sb.WriteString(fmt.Sprintf(`<meta property="og:image" content="%s">`+"\n", html.EscapeString(ogImage)))
			}
			sb.WriteString(`<meta name="twitter:card" content="summary_large_image">` + "\n")
			if ctx.SEOSettings.TwitterHandle != "" {
				sb.WriteString(fmt.Sprintf(`<meta name="twitter:site" content="%s">`+"\n", html.EscapeString(ctx.SEOSettings.TwitterHandle)))
			}
			sb.WriteString(fmt.Sprintf(`<meta name="twitter:title" content="%s">`+"\n", html.EscapeString(title)))
			sb.WriteString(fmt.Sprintf(`<meta name="twitter:description" content="%s">`+"\n", html.EscapeString(desc)))

			if ctx.SEOSettings.EnableSchemaOrg {
				schema := map[string]any{
					"@context":    "https://schema.org",
					"@type":       "WebSite",
					"name":        ctx.Settings.SiteTitle,
					"description": desc,
				}
				if canonical != "" {
					schema["url"] = canonical
				}
				if ctx.Content != nil && ctx.Content.Type == "post" {
					schema = map[string]any{
						"@context":      "https://schema.org",
						"@type":         "Article",
						"headline":      title,
						"description":   desc,
						"datePublished": ctx.Content.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
						"dateModified":  ctx.Content.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
						"author": map[string]any{
							"@type": "Person",
							"name":  ctx.Content.AuthorName,
						},
					}
					if ogImage != "" {
						schema["image"] = ogImage
					}
				}
				if b, err := json.Marshal(schema); err == nil {
					sb.WriteString(`<script type="application/ld+json">` + string(b) + `</script>` + "\n")
				}
			}
			return sb.String()
		},
	})

	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "reading-time",
			Name:        "Reading Time Estimator",
			Version:     "1.0.0",
			Author:      "Alates Core",
			Description: "Calculates and displays estimated reading time at the top of published blog posts.",
		},
		FilterContent: func(ctx RenderContext, renderedHTML string) string {
			if ctx.Content == nil || ctx.Content.Type != "post" || !ctx.Settings.ShowReadingTime {
				return renderedHTML
			}
			words := len(strings.Fields(stripTags(renderedHTML)))
			mins := (words + 199) / 200
			if mins < 1 {
				mins = 1
			}
			badge := fmt.Sprintf(`<div class="gp-reading-time">⏱️ %d min read</div>`, mins)
			return badge + renderedHTML
		},
	})

	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "contact-form",
			Name:        "Contact Form & Shortcodes",
			Version:     "1.0.0",
			Author:      "Alates Core",
			Description: "Enables the drag-and-drop Contact Form block and [contact_form] shortcode with inbox storage.",
		},
	})

	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "custom-css",
			Name:        "Customizer CSS Injector",
			Version:     "1.0.0",
			Author:      "Alates Core",
			Description: "Safely injects your Appearance Customizer CSS rules directly into the active theme.",
		},
		OnHead: func(ctx RenderContext) string {
			css := strings.TrimSpace(ctx.Settings.CustomCSS)
			if css == "" {
				return ""
			}
			// Prevent breaking out of <style>
			css = strings.ReplaceAll(css, "</style", "")
			return "<style id=\"gp-custom-css\">\n" + css + "\n</style>\n"
		},
	})

	return r
}

// Register adds a plugin to the registry.
func (r *Registry) Register(p *Plugin) {
	if _, exists := r.bySlug[p.Info.Slug]; exists {
		return
	}
	r.ordered = append(r.ordered, p)
	r.bySlug[p.Info.Slug] = p
}

// List returns all plugins with their current activation state.
func (r *Registry) List(states map[string]bool) []models.PluginInfo {
	out := make([]models.PluginInfo, 0, len(r.ordered))
	for _, p := range r.ordered {
		info := p.Info
		info.Active = states[info.Slug]
		out = append(out, info)
	}
	return out
}

// HasActive checks if a plugin slug is active.
func (r *Registry) HasActive(states map[string]bool, slug string) bool {
	_, ok := r.bySlug[slug]
	return ok && states[slug]
}

// RunHeadHooks gathers HTML fragments from all active plugins' OnHead hooks.
func (r *Registry) RunHeadHooks(states map[string]bool, ctx RenderContext) string {
	var sb strings.Builder
	for _, p := range r.ordered {
		if states[p.Info.Slug] && p.OnHead != nil {
			sb.WriteString(p.OnHead(ctx))
		}
	}
	return sb.String()
}

// RunContentFilters runs all active plugins' FilterContent hooks in sequence.
func (r *Registry) RunContentFilters(states map[string]bool, ctx RenderContext, htmlOut string) string {
	for _, p := range r.ordered {
		if states[p.Info.Slug] && p.FilterContent != nil {
			htmlOut = p.FilterContent(ctx, htmlOut)
		}
	}
	return htmlOut
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
			b.WriteByte(' ')
		default:
			if !inTag {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}
