package renderer

import (
	"fmt"
	"html"
	"html/template"
	"net/url"
	"regexp"
	"strings"

	"alates/internal/db"
	"alates/internal/models"
)

// AvailableThemes returns Alates's built-in Starter and 5 Popular Premium Themes with complete specifications.
func AvailableThemes(activeSlug string) []models.ThemeInfo {
	themes := []models.ThemeInfo{
		{
			Slug:          "bisnis_agency",
			Name:          "Conseil BizPro",
			Category:      "Business",
			InspiredBy:    "Conseil / Astra Business",
			IdealFor:      "Management Consulting, Advisory Firms, B2B Strategy & Studios",
			Description:   "Editorial consulting theme pairing warm alabaster surfaces, deep emerald-slate bands, Instrument Serif accents, numbered practice areas, and executive portraits.",
			Features:      []string{"Editorial Split Executive Hero", "Monochrome Client Wordmarks", "Numbered Practice Grid", "Leadership Portrait Cards", "Transparent Retainer Tiers", "Executive Advisory Form"},
			ColorSwatches: []string{"#0f2421", "#c84b31", "#f7f5f0", "#ffffff"},
			SectionsCount: 9,
			PreviewBg:     "linear-gradient(135deg, #0f2421 0%, #1d3c36 100%)",
			Accent:        "#0f2421",
			PrimaryColor:  "#c84b31",
			IsPremium:     true,
			DemoAvailable: true,
		},
		{
			Slug:          "conference_pro",
			Name:          "Eventix Summit Pro",
			Category:      "Conference",
			InspiredBy:    "Eventum / Grand Conference",
			IdealFor:      "Tech Summits, Industry Conventions, Forums & Executive Symposia",
			Description:   "Stage-driven event theme with obsidian auditorium hero, structured multi-day timetable, speaker portrait grid, ticket tiers, and venue guide.",
			Features:      []string{"Full-Bleed Stage Hero", "Structured Agenda Timetable", "Keynote Speaker Portraits", "Delegate Pass Tiers", "Event FAQ Accordion", "Venue Map + Registration"},
			ColorSwatches: []string{"#0a0a12", "#5b21b6", "#d97706", "#f6f7fb"},
			SectionsCount: 8,
			PreviewBg:     "linear-gradient(135deg, #0a0a12 0%, #3b1c7a 100%)",
			Accent:        "#0f172a",
			PrimaryColor:  "#5b21b6",
			IsPremium:     true,
			DemoAvailable: true,
		},
		{
			Slug:          "berita_news",
			Name:          "WartaPress Magazine",
			Category:      "News & Magazine",
			InspiredBy:    "Newspaper / Financial Times",
			IdealFor:      "Online Broadsheets, Financial Media Portals, Trade Journals & Magazines",
			Description:   "Crisp broadsheet news portal featuring double-rule masthead, lead-story + headline-rail magazine grid, 728x90 ad slot, and editorial desks.",
			Features:      []string{"Broadsheet Edition Masthead", "728x90 Leaderboard Slot", "Lead Story + Headlines Rail", "Newsreader Serif Headlines", "Editorial Desks Directory", "Monetizable Sticky Sidebar"},
			ColorSwatches: []string{"#111827", "#b91c1c", "#f8fafc", "#ffffff"},
			SectionsCount: 6,
			PreviewBg:     "linear-gradient(135deg, #111827 0%, #7f1d1d 100%)",
			Accent:        "#111827",
			PrimaryColor:  "#b91c1c",
			IsPremium:     true,
			DemoAvailable: true,
		},
		{
			Slug:          "perusahaan_corp",
			Name:          "Korpora Enterprise",
			Category:      "Corporate",
			InspiredBy:    "Avada / Swiss Corporate",
			IdealFor:      "Global Corporations, Financial Institutions, Legal & Engineering Groups",
			Description:   "Swiss architectural enterprise theme with steel-grid typography, institutional partner strip, compliance metrics, board portraits, and RFP contact.",
			Features:      []string{"Architectural Skyscraper Hero", "Institutional Partner Strip", "Tabular Compliance Metrics", "Executive Board Grid", "Governance FAQ", "Enterprise RFP + HQ Map"},
			ColorSwatches: []string{"#0a192f", "#0369a1", "#f1f5f9", "#ffffff"},
			SectionsCount: 8,
			PreviewBg:     "linear-gradient(135deg, #0a192f 0%, #0369a1 100%)",
			Accent:        "#0a192f",
			PrimaryColor:  "#0369a1",
			IsPremium:     true,
			DemoAvailable: true,
		},
		{
			Slug:          "pendidikan_edu",
			Name:          "Akademika Edu Pro",
			Category:      "Education",
			InspiredBy:    "Eduma / Ivy Collegiate",
			IdealFor:      "Universities, Research Institutes, Preparatory Schools & Academies",
			Description:   "Collegiate pine-and-gold university theme with parchment surfaces, Playfair serif display headings, degree catalog, and campus research dispatches.",
			Features:      []string{"Campus Atrium Hero", "Collegiate Impact Figures", "Degree & Fellowship Grid", "Research & News Feed", "Admissions & Aid FAQ", "Prospectus Form + Campus Map"},
			ColorSwatches: []string{"#0c3532", "#b4832c", "#faf7f0", "#ffffff"},
			SectionsCount: 8,
			PreviewBg:     "linear-gradient(135deg, #0c3532 0%, #115e59 100%)",
			Accent:        "#0c3532",
			PrimaryColor:  "#b4832c",
			IsPremium:     true,
			DemoAvailable: true,
		},
		{
			Slug:          "modern_saas",
			Name:          "Modern SaaS",
			Category:      "Starter",
			InspiredBy:    "Alates Core",
			IdealFor:      "SaaS Startups, Product Launches & Tech Landing Pages",
			Description:   "Clean layout with rounded cards, spacious hero sections, and vibrant CTA buttons.",
			Features:      []string{"Split SaaS Hero", "Feature Cards Grid", "Pricing Tiers", "Updates Blog Feed"},
			ColorSwatches: []string{"#ea580c", "#111827", "#2563eb", "#f8fafc"},
			SectionsCount: 4,
			PreviewBg:     "linear-gradient(135deg, #0f172a 0%, #ea580c 100%)",
			Accent:        "#111827",
			PrimaryColor:  "#ea580c",
			DemoAvailable: true,
		},
		{
			Slug:          "minimalist",
			Name:          "Minimalist Studio",
			Category:      "Starter",
			InspiredBy:    "Alates Core",
			IdealFor:      "Design Studios, Portfolios, Architects & Independent Creators",
			Description:   "Ultra-clean monochrome design with generous whitespace and crisp borders.",
			Features:      []string{"Monochrome Studio Hero", "3-Col Icon Services", "Selected Writing Feed"},
			ColorSwatches: []string{"#111827", "#475569", "#e2e8f0", "#ffffff"},
			SectionsCount: 3,
			PreviewBg:     "linear-gradient(135deg, #334155 0%, #94a3b8 100%)",
			Accent:        "#111827",
			PrimaryColor:  "#111827",
			DemoAvailable: true,
		},
		{
			Slug:          "editorial",
			Name:          "Editorial Press",
			Category:      "Starter",
			InspiredBy:    "Alates Core",
			IdealFor:      "Writers, Essayists, Literary Journals & Personal Publications",
			Description:   "Warm magazine-style typography tailored for long-form writing and blogs.",
			Features:      []string{"Editorial Serif Typography", "Featured Quote", "Essay Feed + Sidebar"},
			ColorSwatches: []string{"#b45309", "#78350f", "#fef9ef", "#fffdf8"},
			SectionsCount: 4,
			PreviewBg:     "linear-gradient(135deg, #78350f 0%, #d97706 100%)",
			Accent:        "#78350f",
			PrimaryColor:  "#b45309",
			DemoAvailable: true,
		},
	}
	for i := range themes {
		themes[i].Active = themes[i].Slug == activeSlug
	}
	return themes
}

// RenderBlocks turns structured drag-and-drop JSON blocks into responsive HTML.
func RenderBlocks(blocks []models.Block, store *db.Store, pageSlug string, contactPluginActive bool) template.HTML {
	var sb strings.Builder
	for idx, blk := range blocks {
		inner := renderSingleBlock(blk, store, pageSlug, contactPluginActive)
		if inner == "" {
			continue
		}
		if blk.Type == "hero" {
			sb.WriteString(inner)
			continue
		}
		altCls := "gp-band-even"
		if idx%2 == 1 {
			altCls = "gp-band-odd"
		}
		sb.WriteString(fmt.Sprintf(`<div class="gp-band gp-band-%s %s"><div class="gp-container">%s</div></div>`,
			html.EscapeString(blk.Type), altCls, inner))
	}
	return template.HTML(sb.String())
}

func renderSingleBlock(blk models.Block, store *db.Store, pageSlug string, contactPluginActive bool) string {
	switch blk.Type {
	case "hero":
		badge := strProp(blk.Props, "badge", "")
		title := strProp(blk.Props, "title", "Your Headline Here")
		subtitle := strProp(blk.Props, "subtitle", "")
		btnText := strProp(blk.Props, "buttonText", "")
		btnURL := safeURL(strProp(blk.Props, "buttonUrl", "#"))
		secText := strProp(blk.Props, "secText", "")
		secURL := safeURL(strProp(blk.Props, "secUrl", "#"))
		sideImg := safeURL(strProp(blk.Props, "sideImage", ""))
		bgImg := safeURL(strProp(blk.Props, "bgImage", ""))
		caption := strProp(blk.Props, "caption", "")
		align := safeAlign(strProp(blk.Props, "align", "center"))
		bg := safeColor(strProp(blk.Props, "bgColor", "#0f172a"))
		fg := safeColor(strProp(blk.Props, "textColor", "#ffffff"))

		var b strings.Builder
		splitCls := ""
		if sideImg != "" {
			splitCls = " gp-hero-split"
			align = "left"
		} else if bgImg != "" {
			splitCls = " gp-hero-cover"
		}
		heroStyle := fmt.Sprintf("background-color:%s;color:%s;", bg, fg)
		if bgImg != "" {
			heroStyle = fmt.Sprintf("background-color:%s;background-image:linear-gradient(105deg,rgba(10,15,24,0.86) 0%%,rgba(10,15,24,0.68) 55%%,rgba(10,15,24,0.45) 100%%),url('%s');background-size:cover;background-position:center;color:%s;",
				bg, html.EscapeString(bgImg), fg)
		}
		b.WriteString(fmt.Sprintf(`<section class="gp-block gp-hero%s gp-align-%s" style="%s">`, splitCls, align, heroStyle))
		b.WriteString(`<div class="gp-container gp-hero-wrap">`)
		b.WriteString(`<div class="gp-hero-inner">`)
		if badge != "" {
			b.WriteString(fmt.Sprintf(`<span class="gp-hero-badge">%s</span>`, html.EscapeString(badge)))
		}
		b.WriteString(fmt.Sprintf(`<h1>%s</h1>`, html.EscapeString(title)))
		if subtitle != "" {
			b.WriteString(fmt.Sprintf(`<div class="gp-hero-sub">%s</div>`, sanitizeRichHTML(subtitle)))
		}
		if btnText != "" || secText != "" {
			b.WriteString(`<div class="gp-hero-actions">`)
			if btnText != "" {
				b.WriteString(fmt.Sprintf(`<a class="gp-btn gp-btn-primary" href="%s">%s</a>`, html.EscapeString(btnURL), html.EscapeString(btnText)))
			}
			if secText != "" {
				b.WriteString(fmt.Sprintf(`<a class="gp-btn gp-btn-ghost" href="%s">%s</a>`, html.EscapeString(secURL), html.EscapeString(secText)))
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div>`)
		if sideImg != "" {
			b.WriteString(`<div class="gp-hero-media">`)
			b.WriteString(fmt.Sprintf(`<img src="%s" alt="%s" loading="eager">`, html.EscapeString(sideImg), html.EscapeString(title)))
			if caption != "" {
				b.WriteString(fmt.Sprintf(`<div class="gp-hero-caption">%s</div>`, html.EscapeString(caption)))
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div></section>`)
		return wrapSayapStyle(b.String(), blk)

	case "heading":
		text := strProp(blk.Props, "text", "Heading")
		level := strProp(blk.Props, "level", "h2")
		switch level {
		case "h1", "h2", "h3", "h4":
		default:
			level = "h2"
		}
		align := safeAlign(strProp(blk.Props, "align", "left"))
		return fmt.Sprintf(`<%s class="gp-block gp-heading gp-align-%s">%s</%s>`, level, align, html.EscapeString(text), level)

	case "paragraph":
		rawHTML := strProp(blk.Props, "html", "")
		if rawHTML == "" {
			rawHTML = "<p>" + html.EscapeString(strProp(blk.Props, "text", "")) + "</p>"
		}
		align := safeAlign(strProp(blk.Props, "align", "left"))
		return fmt.Sprintf(`<div class="gp-block gp-paragraph gp-align-%s">%s</div>`, align, sanitizeRichHTML(rawHTML))

	case "image":
		src := safeURL(strProp(blk.Props, "src", ""))
		alt := strProp(blk.Props, "alt", "")
		caption := strProp(blk.Props, "caption", "")
		if src == "" {
			return ""
		}
		var b strings.Builder
		b.WriteString(`<figure class="gp-block gp-image">`)
		b.WriteString(fmt.Sprintf(`<img src="%s" alt="%s" loading="lazy">`, html.EscapeString(src), html.EscapeString(alt)))
		if caption != "" {
			b.WriteString(fmt.Sprintf(`<figcaption>%s</figcaption>`, html.EscapeString(caption)))
		}
		b.WriteString(`</figure>`)
		return b.String()

	case "button":
		text := strProp(blk.Props, "text", "Click Here")
		href := safeURL(strProp(blk.Props, "url", "#"))
		style := strProp(blk.Props, "style", "primary")
		if style != "outline" && style != "dark" {
			style = "primary"
		}
		align := safeAlign(strProp(blk.Props, "align", "left"))
		return fmt.Sprintf(`<div class="gp-block gp-btn-wrap gp-align-%s"><a class="gp-btn gp-btn-%s" href="%s">%s</a></div>`,
			align, style, html.EscapeString(href), html.EscapeString(text))

	case "columns":
		cols := intProp(blk.Props, "columns", 2)
		if cols < 2 {
			cols = 2
		}
		if cols > 4 {
			cols = 4
		}
		layout := strProp(blk.Props, "layout", "")
		gridStyle := ""
		switch layout {
		case "70-30":
			gridStyle = ` style="grid-template-columns:minmax(0,2.3fr) minmax(0,1fr);"`
		case "30-70":
			gridStyle = ` style="grid-template-columns:minmax(0,1fr) minmax(0,2.3fr);"`
		}
		var b strings.Builder
		b.WriteString(fmt.Sprintf(`<div class="gp-block gp-columns gp-cols-%d"%s>`, cols, gridStyle))
		for i := 0; i < cols; i++ {
			b.WriteString(`<div class="gp-col">`)
			if i < len(blk.Children) {
				for _, child := range blk.Children[i] {
					b.WriteString(renderSingleBlock(child, store, pageSlug, contactPluginActive))
				}
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div>`)
		return wrapSayapStyle(b.String(), blk)

	case "cards":
		heading := strProp(blk.Props, "heading", "")
		sub := strProp(blk.Props, "subheading", "")
		variant := strProp(blk.Props, "variant", "default")
		var b strings.Builder
		b.WriteString(fmt.Sprintf(`<section class="gp-block gp-cards-section gp-cards-%s">`, html.EscapeString(variant)))
		if heading != "" {
			b.WriteString(fmt.Sprintf(`<h2 class="gp-section-title">%s</h2>`, html.EscapeString(heading)))
		}
		if sub != "" {
			b.WriteString(fmt.Sprintf(`<p class="gp-section-sub">%s</p>`, html.EscapeString(sub)))
		}
		b.WriteString(`<div class="gp-cards-grid">`)
		for i, m := range mapSliceProp(blk.Props, "items") {
			icon := strProp(m, "icon", "layers")
			title := strProp(m, "title", "Feature")
			desc := strProp(m, "desc", "")
			num := strProp(m, "num", fmt.Sprintf("%02d", i+1))
			b.WriteString(`<div class="gp-card">`)
			if variant == "numbered" {
				b.WriteString(fmt.Sprintf(`<div class="gp-card-num">%s</div>`, html.EscapeString(num)))
			} else {
				b.WriteString(fmt.Sprintf(`<div class="gp-card-icon">%s</div>`, renderIconSVG(icon)))
			}
			b.WriteString(fmt.Sprintf(`<h3>%s</h3>`, html.EscapeString(title)))
			b.WriteString(fmt.Sprintf(`<div class="gp-card-desc">%s</div>`, sanitizeRichHTML(desc)))
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div></section>`)
		return wrapSayapStyle(b.String(), blk)

	case "quote":
		text := strProp(blk.Props, "text", "")
		author := strProp(blk.Props, "author", "")
		var b strings.Builder
		b.WriteString(`<blockquote class="gp-block gp-quote">`)
		b.WriteString(fmt.Sprintf(`<div class="gp-quote-body">%s</div>`, sanitizeRichHTML(text)))
		if author != "" {
			b.WriteString(fmt.Sprintf(`<cite>— %s</cite>`, html.EscapeString(author)))
		}
		b.WriteString(`</blockquote>`)
		return b.String()

	case "divider":
		height := intProp(blk.Props, "height", 24)
		showLine := boolProp(blk.Props, "line", true)
		if showLine {
			return fmt.Sprintf(`<hr class="gp-block gp-divider" style="margin:%dpx 0;">`, height)
		}
		return fmt.Sprintf(`<div class="gp-block gp-spacer" style="height:%dpx;"></div>`, height)

	case "video":
		rawURL := strProp(blk.Props, "url", "")
		embed := toEmbedVideoURL(rawURL)
		if embed == "" {
			return ""
		}
		return fmt.Sprintf(`<div class="gp-block gp-video"><iframe src="%s" allowfullscreen loading="lazy"></iframe></div>`, html.EscapeString(embed))

	case "posts_feed":
		heading := strProp(blk.Props, "heading", "Latest Posts")
		layout := strProp(blk.Props, "layout", "grid")
		limit := intProp(blk.Props, "limit", 3)
		if limit <= 0 || limit > 12 {
			limit = 3
		}
		posts, _ := store.ListContents("post", "published", "", limit)
		type feedCard struct {
			Title, Slug, Excerpt, Category, Author, Date, Image string
			IsDemo                                              bool
		}
		var cards []feedCard
		if demoItems := mapSliceProp(blk.Props, "demo_posts"); len(demoItems) > 0 && len(posts) <= 1 {
			for i, m := range demoItems {
				if i >= limit {
					break
				}
				cards = append(cards, feedCard{
					Title:    strProp(m, "title", "Sample Article"),
					Slug:     strProp(m, "slug", "hello-world"),
					Excerpt:  strProp(m, "excerpt", ""),
					Category: strProp(m, "category", "Editorial"),
					Author:   strProp(m, "author", "Editorial Team"),
					Date:     strProp(m, "date", "Dec 06, 2026"),
					Image:    strProp(m, "image", ""),
					IsDemo:   true,
				})
			}
		} else {
			for _, p := range posts {
				cards = append(cards, feedCard{
					Title:    p.Title,
					Slug:     p.Slug,
					Excerpt:  p.Excerpt,
					Category: p.CategoryName,
					Author:   p.AuthorName,
					Date:     p.CreatedAt.Format("Jan 02, 2006"),
					Image:    p.FeaturedImage,
				})
			}
		}

		cardLink := func(c feedCard) string {
			if c.IsDemo {
				return "#post-" + html.EscapeString(c.Slug)
			}
			return "/post/" + html.EscapeString(c.Slug)
		}

		var b strings.Builder
		b.WriteString(`<section class="gp-block gp-posts-feed">`)
		if heading != "" {
			b.WriteString(fmt.Sprintf(`<div class="gp-feed-header"><h2>%s</h2><a href="/blog">View all articles →</a></div>`, html.EscapeString(heading)))
		}
		if len(cards) == 0 {
			b.WriteString(`<p class="gp-muted">No published posts yet.</p>`)
		} else if layout == "magazine" && len(cards) >= 3 {
			lead := cards[0]
			rail := cards[1:min(4, len(cards))]
			rest := []feedCard{}
			if len(cards) > 4 {
				rest = cards[4:]
			}
			b.WriteString(`<div class="gp-mag-feature">`)
			b.WriteString(`<article class="gp-mag-lead">`)
			if lead.Image != "" {
				b.WriteString(fmt.Sprintf(`<a href="%s" class="gp-mag-lead-img"><img src="%s" alt="%s" loading="eager"></a>`,
					cardLink(lead), html.EscapeString(safeURL(lead.Image)), html.EscapeString(lead.Title)))
			}
			b.WriteString(`<div class="gp-mag-lead-body">`)
			b.WriteString(fmt.Sprintf(`<span class="gp-post-cat">%s</span>`, html.EscapeString(lead.Category)))
			b.WriteString(fmt.Sprintf(`<h3><a href="%s">%s</a></h3>`, cardLink(lead), html.EscapeString(lead.Title)))
			if lead.Excerpt != "" {
				b.WriteString(fmt.Sprintf(`<p>%s</p>`, html.EscapeString(lead.Excerpt)))
			}
			b.WriteString(fmt.Sprintf(`<div class="gp-post-meta">%s &bull; %s</div>`, html.EscapeString(lead.Author), html.EscapeString(lead.Date)))
			b.WriteString(`</div></article>`)

			b.WriteString(`<div class="gp-mag-rail">`)
			b.WriteString(`<div class="gp-mag-rail-head">Latest Wire Dispatches</div>`)
			for _, p := range rail {
				b.WriteString(`<article class="gp-mag-rail-item">`)
				b.WriteString(fmt.Sprintf(`<span class="gp-post-cat">%s</span>`, html.EscapeString(p.Category)))
				b.WriteString(fmt.Sprintf(`<h4><a href="%s">%s</a></h4>`, cardLink(p), html.EscapeString(p.Title)))
				b.WriteString(fmt.Sprintf(`<div class="gp-post-meta">%s &bull; %s</div>`, html.EscapeString(p.Author), html.EscapeString(p.Date)))
				b.WriteString(`</article>`)
			}
			b.WriteString(`</div></div>`)

			if len(rest) > 0 {
				b.WriteString(`<div class="gp-posts-grid gp-mag-subgrid">`)
				for _, p := range rest {
					b.WriteString(`<article class="gp-post-card">`)
					if p.Image != "" {
						b.WriteString(fmt.Sprintf(`<a href="%s" class="gp-post-thumb"><img src="%s" alt="%s" loading="lazy"></a>`,
							cardLink(p), html.EscapeString(safeURL(p.Image)), html.EscapeString(p.Title)))
					}
					b.WriteString(`<div class="gp-post-body">`)
					b.WriteString(fmt.Sprintf(`<span class="gp-post-cat">%s</span>`, html.EscapeString(p.Category)))
					b.WriteString(fmt.Sprintf(`<h3><a href="%s">%s</a></h3>`, cardLink(p), html.EscapeString(p.Title)))
					if p.Excerpt != "" {
						b.WriteString(fmt.Sprintf(`<p>%s</p>`, html.EscapeString(p.Excerpt)))
					}
					b.WriteString(fmt.Sprintf(`<div class="gp-post-meta">%s &bull; %s</div>`, html.EscapeString(p.Author), html.EscapeString(p.Date)))
					b.WriteString(`</div></article>`)
				}
				b.WriteString(`</div>`)
			}
		} else {
			b.WriteString(`<div class="gp-posts-grid">`)
			for _, p := range cards {
				b.WriteString(`<article class="gp-post-card">`)
				if p.Image != "" {
					b.WriteString(fmt.Sprintf(`<a href="%s" class="gp-post-thumb"><img src="%s" alt="%s" loading="lazy"></a>`,
						cardLink(p), html.EscapeString(safeURL(p.Image)), html.EscapeString(p.Title)))
				}
				b.WriteString(`<div class="gp-post-body">`)
				b.WriteString(fmt.Sprintf(`<span class="gp-post-cat">%s</span>`, html.EscapeString(p.Category)))
				b.WriteString(fmt.Sprintf(`<h3><a href="%s">%s</a></h3>`, cardLink(p), html.EscapeString(p.Title)))
				if p.Excerpt != "" {
					b.WriteString(fmt.Sprintf(`<p>%s</p>`, html.EscapeString(p.Excerpt)))
				}
				b.WriteString(fmt.Sprintf(`<div class="gp-post-meta">%s &bull; %s</div>`, html.EscapeString(p.Author), html.EscapeString(p.Date)))
				b.WriteString(`</div></article>`)
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</section>`)
		return wrapSayapStyle(b.String(), blk)

	case "contact_form":
		if !contactPluginActive {
			return `<div class="gp-block gp-notice">Contact Form plugin is currently deactivated.</div>`
		}
		heading := strProp(blk.Props, "heading", "Contact Us")
		sub := strProp(blk.Props, "subheading", "")
		btnText := strProp(blk.Props, "buttonText", "Send Message")
		return fmt.Sprintf(`
		<section class="gp-block gp-contact-box">
			<h2>%s</h2>
			%s
			<form class="gp-contact-form" data-page="%s" onsubmit="return gpSubmitContact(event, this)">
				<div class="gp-form-row">
					<input type="text" name="name" placeholder="Your Name" required>
					<input type="email" name="email" placeholder="Your Email" required>
				</div>
				<textarea name="message" rows="4" placeholder="Write your message..." required></textarea>
				<button type="submit" class="gp-btn gp-btn-primary">%s</button>
				<div class="gp-contact-status" aria-live="polite"></div>
			</form>
		</section>`,
			html.EscapeString(heading),
			func() string {
				if sub != "" {
					return `<div class="gp-muted" style="margin-bottom:10px;">` + sanitizeRichHTML(sub) + `</div>`
				}
				return ""
			}(),
			html.EscapeString(pageSlug),
			html.EscapeString(btnText),
		)

	case "html":
		return fmt.Sprintf(`<div class="gp-block gp-custom-html">%s</div>`, sanitizeRichHTML(strProp(blk.Props, "html", "")))

	case "ad_banner":
		return wrapSayapStyle(renderAdSlot(blk.Props, "gp-block gp-ad-block"), blk)

	case "sidebar_menu":
		title := strProp(blk.Props, "title", "Navigation")
		loc := strProp(blk.Props, "menu_location", "sidebar")
		return wrapSayapStyle(renderSidebarMenuBox(title, loc, store, "gp-block gp-sidebar-menu-block"), blk)

	case "spacer":
		h := intProp(blk.Props, "height", 40)
		if h < 4 {
			h = 4
		}
		if h > 400 {
			h = 400
		}
		return wrapSayapStyle(fmt.Sprintf(`<div class="gp-block gp-spacer" style="height:%dpx;"></div>`, h), blk)

	case "icon_box":
		icon := strProp(blk.Props, "icon", "layers")
		title := strProp(blk.Props, "title", "Icon Box Title")
		desc := strProp(blk.Props, "description", "")
		align := safeAlign(strProp(blk.Props, "align", "center"))
		return wrapSayapStyle(fmt.Sprintf(
			`<div class="gp-block gp-icon-box gp-align-%s"><div class="gp-icon-circle">%s</div><h3>%s</h3><div class="gp-icon-desc">%s</div></div>`,
			align, renderIconSVG(icon), html.EscapeString(title), sanitizeRichHTML(desc),
		), blk)

	case "accordion":
		heading := strProp(blk.Props, "heading", "")
		var b strings.Builder
		b.WriteString(`<div class="gp-block gp-accordion">`)
		if heading != "" {
			b.WriteString(fmt.Sprintf(`<h3 class="gp-accordion-head">%s</h3>`, html.EscapeString(heading)))
		}
		for i, m := range mapSliceProp(blk.Props, "items") {
			openAttr := ""
			if i == 0 {
				openAttr = " open"
			}
			b.WriteString(fmt.Sprintf(
				`<details class="gp-acc-item"%s><summary>%s</summary><div class="gp-acc-body">%s</div></details>`,
				openAttr, html.EscapeString(strProp(m, "title", "Question")), sanitizeRichHTML(strProp(m, "content", "")),
			))
		}
		b.WriteString(`</div>`)
		return wrapSayapStyle(b.String(), blk)

	case "counter":
		num := strProp(blk.Props, "number", "100")
		suffix := strProp(blk.Props, "suffix", "+")
		title := strProp(blk.Props, "title", "Happy Clients")
		icon := strProp(blk.Props, "icon", "trending")
		align := safeAlign(strProp(blk.Props, "align", "center"))
		return wrapSayapStyle(fmt.Sprintf(
			`<div class="gp-block gp-counter gp-align-%s"><div class="gp-counter-ico">%s</div><div class="gp-counter-num">%s<span>%s</span></div><div class="gp-counter-title">%s</div></div>`,
			align, renderIconSVG(icon), html.EscapeString(num), html.EscapeString(suffix), html.EscapeString(title),
		), blk)

	case "progress":
		title := strProp(blk.Props, "title", "Skill / Completion")
		pct := intProp(blk.Props, "percent", 85)
		if pct < 0 {
			pct = 0
		}
		if pct > 100 {
			pct = 100
		}
		barColor := safeColor(strProp(blk.Props, "barColor", "#2563eb"))
		return wrapSayapStyle(fmt.Sprintf(
			`<div class="gp-block gp-progress"><div class="gp-progress-top"><span>%s</span><span>%d%%</span></div><div class="gp-progress-track"><div class="gp-progress-fill" style="width:%d%%;background:%s;"></div></div></div>`,
			html.EscapeString(title), pct, pct, barColor,
		), blk)

	case "maps":
		addr := strProp(blk.Props, "address", "San Francisco, CA")
		height := intProp(blk.Props, "height", 320)
		if height < 150 || height > 700 {
			height = 320
		}
		src := "https://maps.google.com/maps?q=" + url.QueryEscape(addr) + "&output=embed"
		return wrapSayapStyle(fmt.Sprintf(
			`<div class="gp-block gp-maps"><div class="gp-maps-bar"><span>Location</span><strong>%s</strong></div><iframe src="%s" style="width:100%%;height:%dpx;border:0;" loading="lazy" allowfullscreen></iframe></div>`,
			html.EscapeString(addr), html.EscapeString(src), height,
		), blk)

	case "pricing":
		heading := strProp(blk.Props, "heading", "Pricing Plans")
		sub := strProp(blk.Props, "subheading", "")
		var b strings.Builder
		b.WriteString(`<section class="gp-block gp-pricing-sec">`)
		if heading != "" {
			b.WriteString(fmt.Sprintf(`<h2 class="gp-section-title">%s</h2>`, html.EscapeString(heading)))
		}
		if sub != "" {
			b.WriteString(fmt.Sprintf(`<p class="gp-section-sub">%s</p>`, html.EscapeString(sub)))
		}
		b.WriteString(`<div class="gp-pricing-grid">`)
		checkSVG := renderIconSVG("check")
		for _, m := range mapSliceProp(blk.Props, "plans") {
			featured := boolProp(m, "featured", false)
			cls := "gp-price-card"
			if featured {
				cls += " featured"
			}
			b.WriteString(fmt.Sprintf(`<div class="%s">`, cls))
			if featured {
				b.WriteString(`<span class="gp-price-pop">Recommended</span>`)
			}
			b.WriteString(fmt.Sprintf(`<h3>%s</h3>`, html.EscapeString(strProp(m, "name", "Plan"))))
			b.WriteString(fmt.Sprintf(`<div class="gp-price-val">%s<span>%s</span></div>`,
				html.EscapeString(strProp(m, "price", "$99")), html.EscapeString(strProp(m, "period", "/mo"))))
			b.WriteString(`<ul class="gp-price-list">`)
			if feats, ok := m["features"].([]string); ok {
				for _, f := range feats {
					b.WriteString(fmt.Sprintf(`<li><span class="gp-chk">%s</span><span>%s</span></li>`, checkSVG, html.EscapeString(f)))
				}
			} else if featsAny, ok := m["features"].([]any); ok {
				for _, f := range featsAny {
					if s, ok := f.(string); ok {
						b.WriteString(fmt.Sprintf(`<li><span class="gp-chk">%s</span><span>%s</span></li>`, checkSVG, html.EscapeString(s)))
					}
				}
			}
			b.WriteString(`</ul>`)
			btnCls := "gp-btn-outline"
			if featured {
				btnCls = "gp-btn-primary"
			}
			b.WriteString(fmt.Sprintf(`<a class="gp-btn %s" style="width:100%%;" href="%s">%s</a>`,
				btnCls, html.EscapeString(safeURL(strProp(m, "buttonUrl", "#contact"))), html.EscapeString(strProp(m, "buttonText", "Choose Plan"))))
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div></section>`)
		return wrapSayapStyle(b.String(), blk)

	case "team":
		heading := strProp(blk.Props, "heading", "Meet Our Leadership")
		sub := strProp(blk.Props, "subheading", "")
		var b strings.Builder
		b.WriteString(`<section class="gp-block gp-team-sec">`)
		if heading != "" {
			b.WriteString(fmt.Sprintf(`<h2 class="gp-section-title">%s</h2>`, html.EscapeString(heading)))
		}
		if sub != "" {
			b.WriteString(fmt.Sprintf(`<p class="gp-section-sub">%s</p>`, html.EscapeString(sub)))
		}
		b.WriteString(`<div class="gp-team-grid">`)
		for _, m := range mapSliceProp(blk.Props, "members") {
			avatar := safeURL(strProp(m, "avatar", "/static/img/demos/portrait-1.jpg"))
			name := strProp(m, "name", "Team Member")
			role := strProp(m, "role", "Director")
			bio := strProp(m, "bio", "")
			b.WriteString(`<div class="gp-team-card">`)
			b.WriteString(fmt.Sprintf(`<div class="gp-team-media"><img src="%s" alt="%s" class="gp-team-avatar" loading="lazy"></div>`, html.EscapeString(avatar), html.EscapeString(name)))
			b.WriteString(`<div class="gp-team-info">`)
			b.WriteString(fmt.Sprintf(`<div class="gp-team-role">%s</div>`, html.EscapeString(role)))
			b.WriteString(fmt.Sprintf(`<h3>%s</h3>`, html.EscapeString(name)))
			if bio != "" {
				b.WriteString(fmt.Sprintf(`<p>%s</p>`, html.EscapeString(bio)))
			}
			b.WriteString(`</div></div>`)
		}
		b.WriteString(`</div></section>`)
		return wrapSayapStyle(b.String(), blk)

	case "schedule":
		heading := strProp(blk.Props, "heading", "Event Schedule")
		sub := strProp(blk.Props, "subheading", "")
		var b strings.Builder
		b.WriteString(`<section class="gp-block gp-schedule-sec">`)
		if heading != "" {
			b.WriteString(fmt.Sprintf(`<h2 class="gp-section-title">%s</h2>`, html.EscapeString(heading)))
		}
		if sub != "" {
			b.WriteString(fmt.Sprintf(`<p class="gp-section-sub">%s</p>`, html.EscapeString(sub)))
		}
		b.WriteString(`<div class="gp-schedule-grid">`)
		for _, day := range mapSliceProp(blk.Props, "days") {
			b.WriteString(`<div class="gp-schedule-day">`)
			b.WriteString(fmt.Sprintf(`<div class="gp-schedule-day-head"><span>%s</span><h3>%s</h3></div>`,
				html.EscapeString(strProp(day, "date", "Day 1")), html.EscapeString(strProp(day, "title", "Agenda"))))
			b.WriteString(`<div class="gp-schedule-list">`)
			for _, sess := range mapSliceProp(day, "sessions") {
				b.WriteString(`<div class="gp-schedule-row">`)
				b.WriteString(fmt.Sprintf(`<div class="gp-sch-time">%s</div>`, html.EscapeString(strProp(sess, "time", "09:00"))))
				b.WriteString(`<div class="gp-sch-body">`)
				if track := strProp(sess, "track", ""); track != "" {
					b.WriteString(fmt.Sprintf(`<span class="gp-sch-track">%s</span>`, html.EscapeString(track)))
				}
				b.WriteString(fmt.Sprintf(`<div class="gp-sch-title">%s</div>`, html.EscapeString(strProp(sess, "title", "Session"))))
				if spk := strProp(sess, "speaker", ""); spk != "" {
					b.WriteString(fmt.Sprintf(`<div class="gp-sch-speaker">%s</div>`, html.EscapeString(spk)))
				}
				b.WriteString(`</div></div>`)
			}
			b.WriteString(`</div></div>`)
		}
		b.WriteString(`</div></section>`)
		return wrapSayapStyle(b.String(), blk)

	case "logos":
		title := strProp(blk.Props, "title", "Trusted by Leading Organizations")
		var b strings.Builder
		b.WriteString(`<section class="gp-block gp-logos-bar">`)
		if title != "" {
			b.WriteString(fmt.Sprintf(`<div class="gp-logos-title">%s</div>`, html.EscapeString(title)))
		}
		b.WriteString(`<div class="gp-logos-row">`)
		renderWordmark := func(idx int, name string) string {
			shapes := []string{
				`<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polygon points="12 2 22 20 2 20"/></svg>`,
				`<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="3" width="18" height="18"/><line x1="3" y1="12" x2="21" y2="12"/></svg>`,
				`<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="3"/></svg>`,
				`<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 20L12 4l8 16"/><path d="M8 14h8"/></svg>`,
				`<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="4" y="4" width="7" height="7"/><rect x="13" y="13" width="7" height="7"/><rect x="13" y="4" width="7" height="7"/></svg>`,
			}
			return fmt.Sprintf(`<div class="gp-logo-item">%s<span>%s</span></div>`, shapes[idx%len(shapes)], html.EscapeString(name))
		}
		if items, ok := blk.Props["items"].([]string); ok {
			for i, name := range items {
				b.WriteString(renderWordmark(i, name))
			}
		} else if itemsAny, ok := blk.Props["items"].([]any); ok {
			for i, it := range itemsAny {
				if name, ok := it.(string); ok {
					b.WriteString(renderWordmark(i, name))
				}
			}
		}
		b.WriteString(`</div></section>`)
		return wrapSayapStyle(b.String(), blk)

	default:
		return ""
	}
}

func wrapSayapStyle(inner string, blk models.Block) string {
	if len(blk.Styles) == 0 {
		return inner
	}
	st := blk.Styles
	var css []string
	if v := strings.TrimSpace(st["bgColor"]); v != "" && hexColorRe.MatchString(v) {
		css = append(css, "background:"+v)
	}
	if v := strings.TrimSpace(st["textColor"]); v != "" && hexColorRe.MatchString(v) {
		css = append(css, "color:"+v)
	}
	if v := safePx(st["fontSize"]); v != "" {
		css = append(css, "font-size:"+v)
	}
	if v := st["fontWeight"]; v == "400" || v == "600" || v == "700" || v == "800" {
		css = append(css, "font-weight:"+v)
	}
	if v := safePx(st["borderRadius"]); v != "" {
		css = append(css, "border-radius:"+v)
	}
	if bw := safePx(st["borderWidth"]); bw != "" && bw != "0px" {
		bc := "#cbd5e1"
		if c := strings.TrimSpace(st["borderColor"]); hexColorRe.MatchString(c) {
			bc = c
		}
		css = append(css, fmt.Sprintf("border:%s solid %s", bw, bc))
	}
	switch st["boxShadow"] {
	case "soft":
		css = append(css, "box-shadow:0 4px 16px rgba(15,23,42,0.06)")
	case "medium":
		css = append(css, "box-shadow:0 10px 28px rgba(15,23,42,0.12)")
	case "strong":
		css = append(css, "box-shadow:0 20px 45px rgba(15,23,42,0.20)")
	}
	for _, k := range []struct{ prop, cssProp string }{
		{"marginTop", "margin-top"}, {"marginRight", "margin-right"}, {"marginBottom", "margin-bottom"}, {"marginLeft", "margin-left"},
		{"paddingTop", "padding-top"}, {"paddingRight", "padding-right"}, {"paddingBottom", "padding-bottom"}, {"paddingLeft", "padding-left"},
	} {
		if v := safePx(st[k.prop]); v != "" {
			css = append(css, k.cssProp+":"+v)
		}
	}

	var cls []string
	cls = append(cls, "gp-el-wrap")
	switch st["animation"] {
	case "fade":
		cls = append(cls, "gp-anim-fade")
	case "slide":
		cls = append(cls, "gp-anim-slide")
	case "zoom":
		cls = append(cls, "gp-anim-zoom")
	}
	if st["hideDesktop"] == "1" {
		cls = append(cls, "gp-hide-desktop")
	}
	if st["hideTablet"] == "1" {
		cls = append(cls, "gp-hide-tablet")
	}
	if st["hideMobile"] == "1" {
		cls = append(cls, "gp-hide-mobile")
	}
	if customCls := sanitizeClassList(st["cssClass"]); customCls != "" {
		cls = append(cls, customCls)
	}

	idAttr := ""
	if cid := sanitizeClassList(st["cssId"]); cid != "" {
		idAttr = fmt.Sprintf(` id="%s"`, html.EscapeString(strings.Fields(cid)[0]))
	}
	styleAttr := ""
	if len(css) > 0 {
		styleAttr = fmt.Sprintf(` style="%s"`, html.EscapeString(strings.Join(css, ";")))
	}
	if idAttr == "" && styleAttr == "" && len(cls) == 1 {
		return inner
	}
	return fmt.Sprintf(`<div%s class="%s"%s>%s</div>`, idAttr, html.EscapeString(strings.Join(cls, " ")), styleAttr, inner)
}

var pxValRe = regexp.MustCompile(`^-?\d{1,3}$`)
var classSanRe = regexp.MustCompile(`[^a-zA-Z0-9_\-\s]`)

func safePx(v string) string {
	v = strings.TrimSpace(v)
	if pxValRe.MatchString(v) {
		return v + "px"
	}
	return ""
}

func sanitizeClassList(v string) string {
	return strings.TrimSpace(classSanRe.ReplaceAllString(v, ""))
}

// RenderWidgets renders all active widgets for a given area ("sidebar", "header_ad", "post_bottom_ad").
func RenderWidgets(area string, widgets []models.Widget, store *db.Store) template.HTML {
	var sb strings.Builder
	for _, w := range widgets {
		if !w.Active {
			continue
		}
		switch w.Type {
		case "ad_banner":
			sb.WriteString(`<div class="gp-widget gp-widget-ad">`)
			if w.Title != "" && strProp(w.Props, "mode", "image") != "promo" {
				sb.WriteString(fmt.Sprintf(`<h3 class="gp-widget-title">%s</h3>`, html.EscapeString(w.Title)))
			}
			sb.WriteString(renderAdSlot(w.Props, "gp-ad-slot"))
			sb.WriteString(`</div>`)

		case "sidebar_menu":
			loc := strProp(w.Props, "menu_location", "sidebar")
			title := w.Title
			if title == "" {
				title = "Menu"
			}
			sb.WriteString(renderSidebarMenuBox(title, loc, store, "gp-widget gp-widget-menu"))

		case "categories":
			title := w.Title
			if title == "" {
				title = "Categories"
			}
			cats, _ := store.ListCategories()
			sb.WriteString(`<div class="gp-widget gp-widget-cats">`)
			sb.WriteString(fmt.Sprintf(`<h3 class="gp-widget-title">%s</h3>`, html.EscapeString(title)))
			sb.WriteString(`<ul class="gp-widget-list">`)
			for _, c := range cats {
				sb.WriteString(fmt.Sprintf(`<li><a href="/category/%s"><span>%s</span><span class="gp-count">%d</span></a></li>`,
					html.EscapeString(c.Slug), html.EscapeString(c.Name), c.PostCount))
			}
			sb.WriteString(`</ul></div>`)

		case "recent_posts":
			title := w.Title
			if title == "" {
				title = "Recent Posts"
			}
			limit := intProp(w.Props, "limit", 5)
			if limit <= 0 || limit > 15 {
				limit = 5
			}
			posts, _ := store.ListContents("post", "published", "", limit)
			sb.WriteString(`<div class="gp-widget gp-widget-posts">`)
			sb.WriteString(fmt.Sprintf(`<h3 class="gp-widget-title">%s</h3>`, html.EscapeString(title)))
			if len(posts) == 0 {
				sb.WriteString(`<p class="gp-muted" style="margin:0;font-size:13px;">No posts yet.</p>`)
			} else {
				sb.WriteString(`<ul class="gp-widget-list">`)
				for _, p := range posts {
					sb.WriteString(fmt.Sprintf(`<li><a href="/post/%s"><span>%s</span></a></li>`,
						html.EscapeString(p.Slug), html.EscapeString(p.Title)))
				}
				sb.WriteString(`</ul>`)
			}
			sb.WriteString(`</div>`)

		case "text_html":
			sb.WriteString(`<div class="gp-widget gp-widget-text">`)
			if w.Title != "" {
				sb.WriteString(fmt.Sprintf(`<h3 class="gp-widget-title">%s</h3>`, html.EscapeString(w.Title)))
			}
			sb.WriteString(fmt.Sprintf(`<div class="gp-widget-html">%s</div>`, sanitizeRichHTML(strProp(w.Props, "html", ""))))
			sb.WriteString(`</div>`)
		}
	}
	return template.HTML(sb.String())
}

func renderSidebarMenuBox(title, location string, store *db.Store, wrapperClass string) string {
	if location != "header" && location != "footer" && location != "sidebar" {
		location = "sidebar"
	}
	items, _ := store.ListMenu(location)
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<aside class="%s">`, wrapperClass))
	if title != "" {
		b.WriteString(fmt.Sprintf(`<h3 class="gp-widget-title">%s</h3>`, html.EscapeString(title)))
	}
	if len(items) == 0 {
		b.WriteString(`<p class="gp-muted" style="margin:0;font-size:13px;">No menu items configured.</p>`)
	} else {
		b.WriteString(`<nav class="gp-sidebar-nav">`)
		for _, it := range items {
			target := "_self"
			rel := ""
			if it.Target == "_blank" {
				target = "_blank"
				rel = ` rel="noopener noreferrer"`
			}
			b.WriteString(fmt.Sprintf(`<a href="%s" target="%s"%s>%s</a>`,
				html.EscapeString(safeURL(it.URL)), target, rel, html.EscapeString(it.Label)))
		}
		b.WriteString(`</nav>`)
	}
	b.WriteString(`</aside>`)
	return b.String()
}

func renderAdSlot(props map[string]any, wrapperClass string) string {
	mode := strProp(props, "mode", "image")
	showBadge := boolProp(props, "showBadge", true)
	badgeText := strProp(props, "badgeText", "Advertisement")
	if badgeText == "" {
		badgeText = "Advertisement"
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<div class="%s gp-ad-box">`, wrapperClass))
	if showBadge {
		b.WriteString(fmt.Sprintf(`<div class="gp-ad-label">%s</div>`, html.EscapeString(badgeText)))
	}

	switch mode {
	case "code":
		b.WriteString(fmt.Sprintf(`<div class="gp-ad-code">%s</div>`, strProp(props, "adCode", "")))
	case "promo":
		bg := safeColor(strProp(props, "bgColor", "#1e293b"))
		fg := safeColor(strProp(props, "textColor", "#ffffff"))
		headline := strProp(props, "headline", "Sponsored Offer")
		desc := strProp(props, "description", "")
		btnText := strProp(props, "buttonText", "Learn More")
		linkURL := safeURL(strProp(props, "linkUrl", "#"))
		b.WriteString(fmt.Sprintf(`<div class="gp-ad-promo" style="background:%s;color:%s;">`, bg, fg))
		b.WriteString(fmt.Sprintf(`<h4>%s</h4>`, html.EscapeString(headline)))
		if desc != "" {
			b.WriteString(fmt.Sprintf(`<p>%s</p>`, html.EscapeString(desc)))
		}
		if btnText != "" {
			b.WriteString(fmt.Sprintf(`<a class="gp-btn gp-btn-primary gp-ad-btn" href="%s" target="_blank" rel="noopener sponsored">%s</a>`,
				html.EscapeString(linkURL), html.EscapeString(btnText)))
		}
		b.WriteString(`</div>`)
	default: // "image"
		imgURL := safeURL(strProp(props, "imageUrl", ""))
		linkURL := safeURL(strProp(props, "linkUrl", "#"))
		alt := strProp(props, "alt", "Advertisement")
		if imgURL == "" {
			b.WriteString(`<div class="gp-ad-empty">Ad Banner Slot (set an image or ad code in Admin → Widgets)</div>`)
		} else {
			b.WriteString(fmt.Sprintf(`<a class="gp-ad-link" href="%s" target="_blank" rel="noopener sponsored"><img src="%s" alt="%s" loading="lazy"></a>`,
				html.EscapeString(linkURL), html.EscapeString(imgURL), html.EscapeString(alt)))
		}
	}
	b.WriteString(`</div>`)
	return b.String()
}

// --- Helpers & Sanitizers ---

func mapSliceProp(m map[string]any, key string) []map[string]any {
	if m == nil {
		return nil
	}
	if direct, ok := m[key].([]map[string]any); ok {
		return direct
	}
	raw, ok := m[key].([]any)
	if !ok {
		return nil
	}
	out := make([]map[string]any, 0, len(raw))
	for _, it := range raw {
		if item, ok := it.(map[string]any); ok {
			out = append(out, item)
		}
	}
	return out
}

func strProp(m map[string]any, key, fallback string) string {
	if m == nil {
		return fallback
	}
	if v, ok := m[key].(string); ok {
		return v
	}
	return fallback
}

func intProp(m map[string]any, key string, fallback int) int {
	if m == nil {
		return fallback
	}
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return fallback
	}
}

func boolProp(m map[string]any, key string, fallback bool) bool {
	if m == nil {
		return fallback
	}
	if v, ok := m[key].(bool); ok {
		return v
	}
	return fallback
}

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)

func safeColor(c string) string {
	c = strings.TrimSpace(c)
	if hexColorRe.MatchString(c) {
		return c
	}
	return "#0f172a"
}

func safeAlign(a string) string {
	switch a {
	case "center", "right":
		return a
	default:
		return "left"
	}
}

func safeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "#") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "#"
	}
	if u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto" {
		return raw
	}
	return "#"
}

var (
	scriptTagRe  = regexp.MustCompile(`(?is)<script.*?>.*?</script>`)
	eventAttrRe  = regexp.MustCompile(`(?i)\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	jsProtoRe    = regexp.MustCompile(`(?i)javascript\s*:`)
)

func sanitizeRichHTML(s string) string {
	s = scriptTagRe.ReplaceAllString(s, "")
	s = eventAttrRe.ReplaceAllString(s, "")
	s = jsProtoRe.ReplaceAllString(s, "blocked:")
	return s
}

func toEmbedVideoURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	host := strings.ToLower(u.Host)
	if strings.Contains(host, "youtube.com") {
		if id := u.Query().Get("v"); id != "" {
			return "https://www.youtube.com/embed/" + url.PathEscape(id)
		}
		if strings.HasPrefix(u.Path, "/embed/") {
			return raw
		}
	}
	if strings.Contains(host, "youtu.be") {
		id := strings.Trim(u.Path, "/")
		if id != "" {
			return "https://www.youtube.com/embed/" + url.PathEscape(id)
		}
	}
	if strings.Contains(host, "vimeo.com") {
		id := strings.Trim(u.Path, "/")
		if id != "" {
			return "https://player.vimeo.com/video/" + url.PathEscape(id)
		}
	}
	return ""
}

func renderIconSVG(key string) string {
	paths := map[string]string{
		"compass":    `<circle cx="12" cy="12" r="10"/><polygon points="16.24 7.76 14.12 14.12 7.76 16.24 9.88 9.88 16.24 7.76"/>`,
		"briefcase":  `<rect x="2" y="7" width="20" height="14" rx="2"/><path d="M16 21V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16"/>`,
		"zap":        `<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>`,
		"shield":     `<path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z"/><path d="m9 12 2 2 4-4"/>`,
		"globe":      `<circle cx="12" cy="12" r="10"/><line x1="2" y1="12" x2="22" y2="12"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/>`,
		"chart":      `<line x1="18" y1="20" x2="18" y2="10"/><line x1="12" y1="20" x2="12" y2="4"/><line x1="6" y1="20" x2="6" y2="14"/>`,
		"trending":   `<polyline points="23 6 13.5 15.5 8.5 10.5 1 18"/><polyline points="17 6 23 6 23 12"/>`,
		"users":      `<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>`,
		"award":      `<circle cx="12" cy="8" r="6"/><path d="M15.477 12.89 17 22l-5-3-5 3 1.523-9.11"/>`,
		"mic":        `<path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><line x1="12" y1="19" x2="12" y2="22"/>`,
		"calendar":   `<rect x="3" y="4" width="18" height="18" rx="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/>`,
		"layers":     `<polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 17 12 22 22 17"/><polyline points="2 12 12 17 22 12"/>`,
		"book":       `<path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/>`,
		"cpu":        `<rect x="4" y="4" width="16" height="16" rx="2"/><rect x="9" y="9" width="6" height="6"/><line x1="9" y1="1" x2="9" y2="4"/><line x1="15" y1="1" x2="15" y2="4"/><line x1="9" y1="20" x2="9" y2="23"/><line x1="15" y1="20" x2="15" y2="23"/>`,
		"landmark":   `<line x1="3" y1="22" x2="21" y2="22"/><line x1="6" y1="18" x2="6" y2="11"/><line x1="10" y1="18" x2="10" y2="11"/><line x1="14" y1="18" x2="14" y2="11"/><line x1="18" y1="18" x2="18" y2="11"/><polygon points="12 2 20 7 4 7"/>`,
		"check":      `<polyline points="20 6 9 17 4 12"/>`,
		"ticket":     `<path d="M2 9a3 3 0 0 1 0 6v2a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-2a3 3 0 0 1 0-6V7a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2Z"/>`,
		"feather":    `<path d="M20.24 12.24a6 6 0 0 0-8.49-8.49L5 10.5V19h8.5z"/><line x1="16" y1="8" x2="2" y2="22"/><line x1="17.5" y1="15" x2="9" y2="15"/>`,
		"terminal":   `<polyline points="4 17 10 11 4 5"/><line x1="12" y1="19" x2="20" y2="19"/>`,
		"building":   `<rect x="4" y="2" width="16" height="20" rx="2"/><path d="M9 22v-4h6v4"/><path d="M8 6h.01M16 6h.01M12 6h.01M12 10h.01M12 14h.01M16 10h.01M16 14h.01M8 10h.01M8 14h.01"/>`,
		"microscope": `<path d="M6 18h8"/><path d="M3 22h18"/><path d="M14 22a7 7 0 1 0 0-14h-1"/><path d="M9 14h2"/><path d="M9 12a2 2 0 0 1-2-2V6h6v4a2 2 0 0 1-2 2Z"/><path d="M12 6V3a1 1 0 0 0-1-1H9a1 1 0 0 0-1 1v3"/>`,
	}
	normalized := strings.ToLower(strings.TrimSpace(key))
	if d, ok := paths[normalized]; ok {
		return fmt.Sprintf(`<svg class="gp-svg-ico" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">%s</svg>`, d)
	}
	return fmt.Sprintf(`<span class="gp-ico-txt">%s</span>`, html.EscapeString(key))
}
