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
			badge := fmt.Sprintf(`<div class="gp-reading-time"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true" style="vertical-align:-2px;margin-right:4px"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>%d min read</div>`, mins)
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

	// 6. Social Share
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "social-share",
			Name:        "Social Share",
			Description: "Lightweight X, LinkedIn, WhatsApp, and Copy Link share buttons for articles with zero tracking scripts.",
			Author:      "Alates Core",
			Version:     "1.0.0",
		},
		FilterContent: func(ctx RenderContext, htmlOut string) string {
			return appendSocialShareBar(htmlOut)
		},
	})

	// 7. Table of Contents
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "table-of-contents",
			Name:        "Table of Contents",
			Description: "Automatically extracts H2 and H3 headings into an anchored jump-link navigation box for long posts.",
			Author:      "Alates Core",
			Version:     "1.0.0",
		},
		FilterContent: func(ctx RenderContext, htmlOut string) string {
			return injectTableOfContents(htmlOut)
		},
	})

	// 8. Code Highlight
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "code-highlight",
			Name:        "Code Highlight",
			Description: "Clean dark-mode styling and monospace formatting for preformatted code snippets without external CDNs.",
			Author:      "Alates Core",
			Version:     "1.0.0",
		},
		OnHead: func(ctx RenderContext) string {
			return "<style id=\"gp-code-highlight\">pre{background:#0f172a;color:#e2e8f0;padding:18px 20px;border-radius:10px;overflow-x:auto;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:.9rem;line-height:1.6;margin:1.4em 0}pre code{background:transparent;color:inherit;padding:0;font-size:inherit}:not(pre)>code{background:#f1f5f9;color:#0f172a;padding:2px 6px;border-radius:5px;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:.88em}</style>\n"
		},
	})

	// 9. RSS 2.0 Feed
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "rss-feed",
			Name:        "RSS 2.0 Feed",
			Description: "Publishes standards-compliant RSS 2.0 XML at /feed and /rss.xml with automatic feed discovery headers.",
			Author:      "Alates Core",
			Version:     "1.0.0",
		},
		OnHead: func(ctx RenderContext) string {
			return "<link rel=\"alternate\" type=\"application/rss+xml\" title=\"RSS Feed\" href=\"/feed\">\n"
		},
	})

	// 10. Security Hardening
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "security-headers",
			Name:        "Security Hardening",
			Description: "Sends X-Content-Type-Options, X-Frame-Options, Referrer-Policy, and Permissions-Policy headers on every response.",
			Author:      "Alates Core",
			Version:     "1.0.0",
		},
	})

	// 11. Maintenance Mode
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "maintenance-mode",
			Name:        "Maintenance Mode",
			Description: "Shows an HTTP 503 maintenance screen to public visitors while signed-in administrators continue editing.",
			Author:      "Alates Core",
			Version:     "1.0.0",
		},
	})

	// 12. Claude AI Designer
	r.Register(&Plugin{
		Info: models.PluginInfo{
			Slug:        "claude-ai",
			Name:        "Claude AI Designer",
			Description: "Connect Anthropic Claude AI (API Key or free Claude.ai JSON Bridge) to generate full Sayap page layouts, copy, and articles from plain-language prompts.",
			Author:      "Alates Core",
			Version:     "1.0.0",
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

func appendSocialShareBar(htmlOut string) string {
	trimmed := strings.TrimSpace(htmlOut)
	if trimmed == "" || strings.Contains(htmlOut, "gp-share-bar") {
		return htmlOut
	}
	bar := `
<div class="gp-share-bar" role="region" aria-label="Share this article">
  <span class="gp-share-label">Share:</span>
  <a class="gp-share-btn" data-share="x" target="_blank" rel="noopener noreferrer" href="#">X</a>
  <a class="gp-share-btn" data-share="linkedin" target="_blank" rel="noopener noreferrer" href="#">LinkedIn</a>
  <a class="gp-share-btn" data-share="whatsapp" target="_blank" rel="noopener noreferrer" href="#">WhatsApp</a>
  <button type="button" class="gp-share-btn" data-share="copy">Copy Link</button>
</div>
<script>(function(){var b=document.querySelector('.gp-share-bar');if(!b)return;var u=encodeURIComponent(window.location.href),t=encodeURIComponent(document.title);var x=b.querySelector('[data-share="x"]');if(x)x.href='https://twitter.com/intent/tweet?url='+u+'&text='+t;var l=b.querySelector('[data-share="linkedin"]');if(l)l.href='https://www.linkedin.com/sharing/share-offsite/?url='+u;var w=b.querySelector('[data-share="whatsapp"]');if(w)w.href='https://wa.me/?text='+t+'%20'+u;var c=b.querySelector('[data-share="copy"]');if(c)c.addEventListener('click',function(){if(navigator.clipboard){navigator.clipboard.writeText(window.location.href);}var old=c.textContent;c.textContent='Copied';setTimeout(function(){c.textContent=old;},1800);});})();</script>`
	return htmlOut + bar
}

type tocItem struct {
	Level string
	ID    string
	Title string
}

func injectTableOfContents(htmlOut string) string {
	if strings.TrimSpace(htmlOut) == "" || strings.Contains(htmlOut, "gp-toc") {
		return htmlOut
	}
	lower := strings.ToLower(htmlOut)
	var out strings.Builder
	var items []tocItem
	cursor := 0
	counter := 0

	for cursor < len(htmlOut) {
		idx := strings.Index(lower[cursor:], "<h")
		if idx < 0 {
			out.WriteString(htmlOut[cursor:])
			break
		}
		start := cursor + idx
		out.WriteString(htmlOut[cursor:start])

		if start+3 >= len(htmlOut) || (lower[start+2] != '2' && lower[start+2] != '3') || (lower[start+3] != '>' && lower[start+3] != ' ') {
			out.WriteString(htmlOut[start : start+2])
			cursor = start + 2
			continue
		}

		level := "h" + string(lower[start+2])
		openEnd := strings.IndexByte(htmlOut[start:], '>')
		if openEnd < 0 {
			out.WriteString(htmlOut[start:])
			break
		}
		openTagEnd := start + openEnd
		closeTag := "</" + level + ">"
		closeRel := strings.Index(lower[openTagEnd+1:], closeTag)
		if closeRel < 0 {
			out.WriteString(htmlOut[start:])
			break
		}
		closeStart := openTagEnd + 1 + closeRel
		closeEnd := closeStart + len(closeTag)

		openTag := htmlOut[start:openTagEnd]
		inner := htmlOut[openTagEnd+1 : closeStart]
		title := strings.TrimSpace(strings.Join(strings.Fields(stripTags(inner)), " "))

		counter++
		id := extractAttrID(openTag)
		if id == "" {
			id = fmt.Sprintf("toc-%s-%d", slugifyTOC(title), counter)
			openTag = openTag + fmt.Sprintf(` id="%s"`, id)
		}
		if title != "" {
			items = append(items, tocItem{Level: level, ID: id, Title: title})
		}

		out.WriteString(openTag)
		out.WriteByte('>')
		out.WriteString(inner)
		out.WriteString(htmlOut[closeStart:closeEnd])
		cursor = closeEnd
	}

	if len(items) < 2 {
		return htmlOut
	}

	var nav strings.Builder
	nav.WriteString(`<nav class="gp-toc" aria-label="Table of Contents"><div class="gp-toc-title">Table of Contents</div><ul>`)
	for _, it := range items {
		cls := "gp-toc-h2"
		if it.Level == "h3" {
			cls = "gp-toc-h3"
		}
		nav.WriteString(fmt.Sprintf(`<li class="%s"><a href="#%s">%s</a></li>`, cls, it.ID, escapeSimpleHTML(it.Title)))
	}
	nav.WriteString(`</ul></nav>`)
	return nav.String() + out.String()
}

func extractAttrID(openTag string) string {
	lower := strings.ToLower(openTag)
	idx := strings.Index(lower, "id=")
	if idx < 0 {
		return ""
	}
	rest := openTag[idx+3:]
	if len(rest) < 2 {
		return ""
	}
	quote := rest[0]
	if quote != '"' && quote != '\'' {
		return ""
	}
	end := strings.IndexByte(rest[1:], quote)
	if end < 0 {
		return ""
	}
	return rest[1 : 1+end]
}

func slugifyTOC(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
		if b.Len() >= 40 {
			break
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "section"
	}
	return out
}

func escapeSimpleHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
