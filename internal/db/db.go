package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"alates/internal/auth"
	"alates/internal/models"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite database connection and provides CMS operations.
type Store struct {
	DB *sql.DB
}

// Open initializes SQLite at dbPath and runs schema migrations.
func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	conn, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite works best with a single writer connection in Go.
	conn.SetMaxOpenConns(1)

	s := &Store{DB: conn}
	if err := s.migrate(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close closes the database handle.
func (s *Store) Close() error {
	return s.DB.Close()
}

func (s *Store) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL UNIQUE,
		display_name TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'admin',
		password_hash TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		slug TEXT NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE IF NOT EXISTS contents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type TEXT NOT NULL DEFAULT 'post',
		status TEXT NOT NULL DEFAULT 'draft',
		title TEXT NOT NULL,
		slug TEXT NOT NULL,
		excerpt TEXT NOT NULL DEFAULT '',
		blocks_json TEXT NOT NULL DEFAULT '[]',
		featured_image TEXT NOT NULL DEFAULT '',
		category_id INTEGER NOT NULL DEFAULT 1,
		author_id INTEGER NOT NULL DEFAULT 1,
		seo_title TEXT NOT NULL DEFAULT '',
		seo_description TEXT NOT NULL DEFAULT '',
		is_homepage INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(type, slug)
	);

	CREATE TABLE IF NOT EXISTS media (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		filename TEXT NOT NULL,
		orig_name TEXT NOT NULL,
		url TEXT NOT NULL,
		mime_type TEXT NOT NULL,
		size_bytes INTEGER NOT NULL DEFAULT 0,
		alt_text TEXT NOT NULL DEFAULT '',
		uploaded_by INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS menus (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		location TEXT NOT NULL DEFAULT 'header',
		label TEXT NOT NULL,
		url TEXT NOT NULL,
		target TEXT NOT NULL DEFAULT '_self',
		sort_order INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS options (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS contact_submissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		message TEXT NOT NULL,
		page_slug TEXT NOT NULL DEFAULT '',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS widgets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		area TEXT NOT NULL DEFAULT 'sidebar',
		type TEXT NOT NULL,
		title TEXT NOT NULL DEFAULT '',
		props_json TEXT NOT NULL DEFAULT '{}',
		sort_order INTEGER NOT NULL DEFAULT 0,
		active INTEGER NOT NULL DEFAULT 1
	);

	CREATE TABLE IF NOT EXISTS telemetry_instances (
		instance_id TEXT PRIMARY KEY,
		version TEXT NOT NULL DEFAULT '',
		os TEXT NOT NULL DEFAULT '',
		arch TEXT NOT NULL DEFAULT '',
		active_theme TEXT NOT NULL DEFAULT '',
		posts_count INTEGER NOT NULL DEFAULT 0,
		pages_count INTEGER NOT NULL DEFAULT 0,
		pings_count INTEGER NOT NULL DEFAULT 1,
		first_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		last_seen DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := s.DB.Exec(schema); err != nil {
		return err
	}

	// Ensure default category exists.
	_, err := s.DB.Exec(`INSERT OR IGNORE INTO categories (id, name, slug, description) VALUES (1, 'Uncategorized', 'uncategorized', 'Default category')`)
	return err
}

// IsInstalled returns true once at least one admin user exists.
func (s *Store) IsInstalled() (bool, error) {
	var count int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count)
	return count > 0, err
}

// EnsureSecret returns an existing session secret from options or creates and persists a new one.
func (s *Store) EnsureSecret() (string, error) {
	val, ok, err := s.GetOption("session_secret")
	if err != nil {
		return "", err
	}
	if ok && val != "" {
		return val, nil
	}
	sec, err := auth.GenerateRandomSecret()
	if err != nil {
		return "", err
	}
	if err := s.SetOption("session_secret", sec); err != nil {
		return "", err
	}
	return sec, nil
}

// GetOption fetches a single key-value option.
func (s *Store) GetOption(key string) (string, bool, error) {
	var val string
	err := s.DB.QueryRow(`SELECT value FROM options WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// SetOption inserts or updates a key-value option.
func (s *Store) SetOption(key, value string) error {
	_, err := s.DB.Exec(`INSERT INTO options (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

// GetSettings loads SiteSettings with sensible defaults.
func (s *Store) GetSettings() (models.SiteSettings, error) {
	cfg := models.SiteSettings{
		SiteTitle:       "Alates",
		SiteTagline:     "Collaborative Content Ecosystem — One Colony. Infinite Possibilities.",
		ActiveTheme:     "modern_saas",
		PrimaryColor:    "#ea580c",
		AccentColor:     "#111827",
		FontFamily:      "system",
		LogoURL:         "/static/img/alates-logo.png",
		HomepageMode:    "page",
		PostsPerPage:    9,
		FooterText:      "Powered by Alates CMS — Collaborative Content Ecosystem • One Colony. Infinite Possibilities.",
		ShowReadingTime: true,
		ShowSidebar:     true,
	}
	raw, ok, err := s.GetOption("site_settings")
	if err != nil || !ok || raw == "" {
		return cfg, err
	}
	_ = json.Unmarshal([]byte(raw), &cfg)
	if cfg.PostsPerPage <= 0 {
		cfg.PostsPerPage = 9
	}
	if cfg.ActiveTheme == "" {
		cfg.ActiveTheme = "modern_saas"
	}
	if cfg.PrimaryColor == "" {
		cfg.PrimaryColor = "#2563eb"
	}
	if cfg.AccentColor == "" {
		cfg.AccentColor = "#0f172a"
	}
	return cfg, nil
}

// SaveSettings persists SiteSettings as JSON in options.
func (s *Store) SaveSettings(cfg models.SiteSettings) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.SetOption("site_settings", string(b))
}

// GetSEOSettings loads global SEO plugin settings with sensible defaults.
func (s *Store) GetSEOSettings() (models.SEOSettings, error) {
	cfg := models.SEOSettings{
		EnableSchemaOrg: true,
		NoIndexDrafts:   true,
	}
	raw, ok, err := s.GetOption("seo_settings")
	if err != nil || !ok || raw == "" {
		return cfg, err
	}
	_ = json.Unmarshal([]byte(raw), &cfg)
	return cfg, nil
}

// SaveSEOSettings persists SEOSettings as JSON in options.
func (s *Store) SaveSEOSettings(cfg models.SEOSettings) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return s.SetOption("seo_settings", string(b))
}

// BuildThemeDemo constructs in-memory settings and rich dummy demo blocks for any theme.
func BuildThemeDemo(themeSlug string, settings models.SiteSettings) (models.SiteSettings, string, []models.Block) {
	var title string
	var blocks []models.Block

	switch themeSlug {
	case "conference_pro":
		settings.ActiveTheme = "conference_pro"
		settings.PrimaryColor = "#5b21b6"
		settings.AccentColor = "#0a0a12"
		settings.HomepageMode = "page"
		settings.ShowSidebar = false
		title = "Eventix Summit 2026"
		blocks = []models.Block{
			{
				ID:   "conf_hero",
				Type: "hero",
				Props: map[string]any{
					"badge":      "NOVEMBER 12–14, 2026  •  SAN FRANCISCO, CA",
					"title":      "Global Cloud & Systems Architecture Summit",
					"subtitle":   "Three days of architectural deep dives, executive roundtables, and live engineering workshops with 2,500 builders and principal engineers.",
					"buttonText": "Reserve Delegate Pass",
					"buttonUrl":  "#pricing",
					"secText":    "Explore Agenda",
					"secUrl":     "#schedule",
					"bgImage":    "/static/img/demos/hero-conference.jpg",
					"align":      "left",
					"bgColor":    "#0a0a12",
					"textColor":  "#ffffff",
				},
			},
			{
				ID:   "conf_stats",
				Type: "columns",
				Props: map[string]any{"columns": 3, "layout": "33-33-33"},
				Children: [][]models.Block{
					{{ID: "conf_c1", Type: "counter", Props: map[string]any{"icon": "users", "number": "2,500", "suffix": "+", "title": "Global Delegates", "align": "left"}}},
					{{ID: "conf_c2", Type: "counter", Props: map[string]any{"icon": "mic", "number": "48", "suffix": "", "title": "Principal Speakers", "align": "left"}}},
					{{ID: "conf_c3", Type: "counter", Props: map[string]any{"icon": "calendar", "number": "18", "suffix": "", "title": "Technical Workshops", "align": "left"}}},
				},
			},
			{
				ID:   "conf_speakers_team",
				Type: "team",
				Props: map[string]any{
					"heading":    "Keynote Speakers",
					"subheading": "Engineering vice presidents, principal systems architects, and product directors sharing production lessons.",
					"members": []map[string]any{
						{"avatar": "/static/img/demos/portrait-1.jpg", "name": "Claire Holloway", "role": "VP of Infrastructure, CloudScale", "bio": "Scaling multi-region compute orchestration and deterministic runtime architectures."},
						{"avatar": "/static/img/demos/portrait-2.jpg", "name": "David Chen", "role": "Principal Engineer, GoCore", "bio": "Designing ultra-low-latency Go distributed storage systems with zero-downtime upgrades."},
						{"avatar": "/static/img/demos/portrait-3.jpg", "name": "Dr. Kenji Takahashi", "role": "Head of Systems Design, Meridian", "bio": "Architecting resilient editorial platforms and high-throughput web infrastructure."},
					},
				},
			},
			{
				ID:   "conf_schedule",
				Type: "schedule",
				Props: map[string]any{
					"heading":    "Two-Day Conference Timetable",
					"subheading": "All keynotes, technical tracks, and workshops take place at Moscone West.",
					"days": []map[string]any{
						{
							"date":  "Day 01  •  Nov 12",
							"title": "Systems, Runtime & Keynotes",
							"sessions": []map[string]any{
								{"time": "08:30", "track": "Registration", "title": "Badge Pickup & Executive Espresso", "speaker": "Main Concourse Hall"},
								{"time": "10:00", "track": "Opening Keynote", "title": "The Case for Single-Binary Web Infrastructure", "speaker": "David Chen, Principal Engineer at GoCore"},
								{"time": "13:30", "track": "Workshop Lab A", "title": "Zero-Downtime SQLite & Edge Caching Patterns", "speaker": "Claire Holloway, VP of Infrastructure"},
								{"time": "16:15", "track": "Fireside Panel", "title": "Operating Lean Platform Teams at Enterprise Scale", "speaker": "Executive Engineering Panel"},
							},
						},
						{
							"date":  "Day 02  •  Nov 13",
							"title": "Architecture, Security & Expo",
							"sessions": []map[string]any{
								{"time": "09:30", "track": "Main Stage", "title": "Designing Low-Latency Content Pipelines", "speaker": "Dr. Kenji Takahashi, Meridian"},
								{"time": "11:45", "track": "Security Track", "title": "Zero-Trust Compliance for Modern Media Teams", "speaker": "Elena Rostova, Chief Security Officer"},
								{"time": "14:30", "track": "Venture Stage", "title": "Open Source Commercialization & Ecosystem Models", "speaker": "Founder Roundtable"},
								{"time": "18:00", "track": "Closing", "title": "Closing Remarks & Architectural Reception", "speaker": "Terrace Gallery"},
							},
						},
					},
				},
			},
			{
				ID:   "conf_pricing",
				Type: "pricing",
				Props: map[string]any{
					"heading":    "Summit Registration Tiers",
					"subheading": "Early bird delegate pricing applies through October 31.",
					"plans": []map[string]any{
						{"name": "Remote Stream", "price": "$79", "period": "/pass", "featured": false, "features": []string{"Live Main-Stage Keynotes", "Full 4K On-Demand Archive", "Digital Attendee Directory"}, "buttonText": "Register Stream", "buttonUrl": "#register"},
						{"name": "Full Delegate", "price": "$299", "period": "/early bird", "featured": true, "features": []string{"All Keynotes & Breakout Tracks", "Hands-On Engineering Labs", "Breakfast, Lunch & Espresso Bar", "Evening Networking Reception", "On-Demand Recording Archive"}, "buttonText": "Reserve Delegate Pass", "buttonUrl": "#register"},
						{"name": "Engineering Team (5x)", "price": "$1,199", "period": "/5 seats", "featured": false, "features": []string{"5 Full Delegate Credentials", "Reserved Front-Section Seating", "Private Workshop Briefing"}, "buttonText": "Register Team", "buttonUrl": "#register"},
					},
				},
			},
			{
				ID:   "conf_faq",
				Type: "accordion",
				Props: map[string]any{
					"heading": "Delegate Information & FAQ",
					"items": []map[string]any{
						{"title": "What does the Full Delegate Pass cover?", "content": "<p>Full in-person access to all keynote sessions, technical workshops, daily catering, evening reception, and complete post-event video archives.</p>"},
						{"title": "Can companies transfer credentials between team members?", "content": "<p>Yes. Pass reassignments are complimentary up to 48 hours prior to opening registration.</p>"},
						{"title": "Are group invoice and PO billing options available?", "content": "<p>Organizations registering four or more delegates can request corporate invoicing through the registration form below.</p>"},
					},
				},
			},
			{
				ID:   "conf_reg_row",
				Type: "columns",
				Props: map[string]any{"columns": 2, "layout": "50-50"},
				Children: [][]models.Block{
					{{
						ID:   "conf_reg",
						Type: "contact_form",
						Props: map[string]any{
							"heading":    "Group Booking & Sponsorship Inquiry",
							"subheading": "Request team invoices or our 2026 partner exhibition prospectus.",
							"buttonText": "Submit Inquiry",
						},
					}},
					{{ID: "conf_map", Type: "maps", Props: map[string]any{"address": "Moscone West, San Francisco, CA", "height": 340}}},
				},
			},
		}

	case "berita_news":
		settings.ActiveTheme = "berita_news"
		settings.PrimaryColor = "#b91c1c"
		settings.AccentColor = "#111827"
		settings.HomepageMode = "page"
		settings.ShowSidebar = true
		title = "WartaPress — International News & Analysis"
		blocks = []models.Block{
			{
				ID:   "news_ad_top",
				Type: "ad_banner",
				Props: map[string]any{
					"mode":        "promo",
					"headline":    "Q4 Institutional Fixed-Income Outlook — Download Annual Report",
					"description": "Sponsor Slot (728x90 Leaderboard)  •  Manage placements via Appearance -> Widgets.",
					"buttonText":  "View Sponsorship",
					"linkUrl":     "#contact",
					"bgColor":     "#f8fafc",
					"textColor":   "#0f172a",
					"badgeText":   "Advertisement",
				},
			},
			{
				ID:   "news_feed",
				Type: "posts_feed",
				Props: map[string]any{
					"heading": "Front Page Dispatches",
					"layout":  "magazine",
					"limit":   7,
					"demo_posts": []map[string]any{
						{"title": "Global Markets Advance as Sovereign Infrastructure Spending Reaches Multi-Year High", "slug": "global-markets-infrastructure", "category": "Special Report", "author": "Arthur Pendelton", "date": "Dec 06, 2026", "image": "/static/img/demos/hero-news.jpg", "excerpt": "Cross-border capital flows into power grids, semiconductor fabrication, and transit corridors signal durable industrial expansion entering 2027."},
						{"title": "Chipmakers Unveil Low-Power Edge Inference Silicon for Industrial Nodes", "slug": "edge-ai-processors", "category": "Technology", "author": "Maya Lin", "date": "Dec 06, 2026", "image": "/static/img/demos/article-tech.jpg", "excerpt": "New 3nm neural co-processors cut thermal envelopes in half across industrial automation deployments."},
						{"title": "Central Banks Signal Data-Dependent Pause Amid Moderating Core Inflation", "slug": "central-banks-outlook", "category": "Markets", "author": "Marcus Vance", "date": "Dec 05, 2026", "excerpt": "Benchmark bond yields stabilized across London and Frankfurt following Friday's labor report."},
						{"title": "Why Single-Binary Publishing Stacks Are Replacing Legacy Monoliths in Media", "slug": "single-binary-media", "category": "Engineering", "author": "Liam O'Connor", "date": "Dec 05, 2026", "excerpt": "Newsrooms cutting database overhead report sub-50ms Time to First Byte under breaking-news traffic spikes."},
						{"title": "European Commercial Hubs Reassess Post-Merger Board Governance Standards", "slug": "board-governance-standards", "category": "Corporate", "author": "Sofia Morales", "date": "Dec 04, 2026", "image": "/static/img/demos/hero-corporate.jpg", "excerpt": "Institutional investors push for quarterly audit transparency across cross-border holdings."},
						{"title": "Executive Advisory Demand Shifts Toward Operational Margin Expansion", "slug": "executive-advisory-demand", "category": "Business", "author": "Hannah Park", "date": "Dec 03, 2026", "image": "/static/img/demos/hero-conseil.jpg", "excerpt": "Mid-market CFOs prioritize working-capital discipline over speculative headcount growth."},
						{"title": "Research Universities Expand Applied Systems Fellowships for 2027 Cohort", "slug": "applied-systems-fellowships", "category": "Education", "author": "Dr. James Porter", "date": "Dec 02, 2026", "image": "/static/img/demos/hero-campus.jpg", "excerpt": "Joint endowments fund 40 new graduate fellowships spanning distributed computing and energy storage."},
					},
				},
			},
			{
				ID:   "news_cats",
				Type: "cards",
				Props: map[string]any{
					"heading": "Editorial Desks",
					"items": []map[string]any{
						{"icon": "landmark", "title": "World & Policy", "desc": "Daily briefings on international policy, sovereign trade, and regulatory shifts."},
						{"icon": "trending", "title": "Markets & Finance", "desc": "Equities, fixed income, M&A transactions, and quarterly earnings analysis."},
						{"icon": "cpu", "title": "Tech & Infrastructure", "desc": "Semiconductors, cloud systems, and independent engineering journalism."},
					},
				},
			},
		}

	case "perusahaan_corp":
		settings.ActiveTheme = "perusahaan_corp"
		settings.PrimaryColor = "#0369a1"
		settings.AccentColor = "#0a192f"
		settings.HomepageMode = "page"
		settings.ShowSidebar = false
		title = "Korpora Global Holdings"
		blocks = []models.Block{
			{
				ID:   "corp_hero",
				Type: "hero",
				Props: map[string]any{
					"badge":      "KORPORA ENTERPRISE GROUP  •  EST. 2009",
					"title":      "Institutional Engineering & Strategic Capital Advisory",
					"subtitle":   "Partnering with global financial institutions, industrial conglomerates, and regulated infrastructure operators across 22 jurisdictions.",
					"buttonText": "Request Executive Briefing",
					"buttonUrl":  "#contact",
					"secText":    "Corporate Profile",
					"secUrl":     "/about",
					"sideImage":  "/static/img/demos/hero-corporate.jpg",
					"caption":    "ISO 27001 & SOC 2 Type II Certified  •  99.99% Operational SLA",
					"align":      "left",
					"bgColor":    "#0a192f",
					"textColor":  "#ffffff",
				},
			},
			{
				ID:   "corp_logos",
				Type: "logos",
				Props: map[string]any{
					"title": "Institutional Partners & Audit Jurisdictions",
					"items": []string{"MERIDIAN BANK", "VANGUARD GROUP", "ATLAS CAPITAL", "HELIX LOGISTICS", "NORDIC GRID"},
				},
			},
			{
				ID:   "corp_stats",
				Type: "columns",
				Props: map[string]any{"columns": 3, "layout": "33-33-33"},
				Children: [][]models.Block{
					{{ID: "corp_c1", Type: "counter", Props: map[string]any{"icon": "building", "number": "140", "suffix": "+", "title": "Institutional Clients", "align": "left"}}},
					{{ID: "corp_c2", Type: "counter", Props: map[string]any{"icon": "shield", "number": "99.99", "suffix": "%", "title": "Compliance & Uptime", "align": "left"}}},
					{{ID: "corp_c3", Type: "counter", Props: map[string]any{"icon": "globe", "number": "22", "suffix": "", "title": "Operating Jurisdictions", "align": "left"}}},
				},
			},
			{
				ID:   "corp_cards",
				Type: "cards",
				Props: map[string]any{
					"heading":    "Core Enterprise Practice Areas",
					"subheading": "Structured execution backed by auditable operational governance.",
					"items": []map[string]any{
						{"icon": "briefcase", "title": "Governance & IT Advisory", "desc": "Board-level technology roadmaps, risk assessment, and operational cost consolidation."},
						{"icon": "shield", "title": "Zero-Trust Systems Integration", "desc": "Sovereign cloud migrations with automated compliance telemetry and audit trails."},
						{"icon": "chart", "title": "24/7 Managed Infrastructure", "desc": "Dedicated site reliability teams backed by strict contractual performance guarantees."},
					},
				},
			},
			{
				ID:   "corp_cols",
				Type: "columns",
				Props: map[string]any{"columns": 2, "layout": "50-50"},
				Children: [][]models.Block{
					{
						{ID: "corp_h", Type: "heading", Props: map[string]any{"text": "Disciplined Execution for Regulated Industries", "level": "h2", "align": "left"}},
						{ID: "corp_p", Type: "paragraph", Props: map[string]any{"html": "<p>We combine deep domain governance with pragmatic systems engineering so complex organizations modernize mission-critical infrastructure without operational disruption.</p>", "align": "left"}},
						{ID: "corp_q", Type: "quote", Props: map[string]any{"text": "Their governance discipline and architectural rigor cut our core settlement migration timeline by four months.", "author": "Chief Operating Officer, Meridian Financial Group"}},
					},
					{
						{ID: "corp_pr1", Type: "progress", Props: map[string]any{"title": "Multi-Year Client Retention", "percent": 97, "barColor": "#0369a1"}},
						{ID: "corp_pr2", Type: "progress", Props: map[string]any{"title": "On-Schedule Milestone Delivery", "percent": 95, "barColor": "#0a192f"}},
						{ID: "corp_pr3", Type: "progress", Props: map[string]any{"title": "ISO 27001 Audit Pass Rate", "percent": 100, "barColor": "#0f766e"}},
					},
				},
			},
			{
				ID:   "corp_team",
				Type: "team",
				Props: map[string]any{
					"heading":    "Executive Board & Managing Directors",
					"subheading": "Seasoned operators in corporate governance, institutional finance, and platform security.",
					"members": []map[string]any{
						{"avatar": "/static/img/demos/portrait-1.jpg", "name": "Victoria Brooks", "role": "Chief Executive Officer", "bio": "Former Managing Director overseeing cross-border enterprise modernization programs."},
						{"avatar": "/static/img/demos/portrait-2.jpg", "name": "Richard Sterling", "role": "Chief Operating Officer", "bio": "Leads global delivery compliance across 22 jurisdictions and 140+ institutional accounts."},
						{"avatar": "/static/img/demos/portrait-3.jpg", "name": "Dr. Kenji Takahashi", "role": "Chief Security Architect", "bio": "Architected zero-trust clearing networks and automated regulatory audit pipelines."},
					},
				},
			},
			{
				ID:   "corp_faq",
				Type: "accordion",
				Props: map[string]any{
					"heading": "Governance & Procurement FAQ",
					"items": []map[string]any{
						{"title": "How are regional data residency mandates handled?", "content": "<p>Deployments run on isolated single-tenant cloud VPCs or on-premise clusters compliant with SOC 2, ISO 27001, and GDPR.</p>"},
						{"title": "What is the standard turnaround for an enterprise RFP?", "content": "<p>Our solutions architecture board delivers a scoped technical proposal, milestone schedule, and pricing schedule within five business days.</p>"},
					},
				},
			},
			{
				ID:   "corp_contact_row",
				Type: "columns",
				Props: map[string]any{"columns": 2, "layout": "50-50"},
				Children: [][]models.Block{
					{{
						ID:   "corp_contact",
						Type: "contact_form",
						Props: map[string]any{
							"heading":    "Corporate & RFP Desk",
							"subheading": "Schedule an executive briefing or transmit a Request for Proposal.",
							"buttonText": "Transmit Inquiry",
						},
					}},
					{{ID: "corp_map", Type: "maps", Props: map[string]any{"address": "One World Trade Center, New York, NY", "height": 340}}},
				},
			},
		}

	case "pendidikan_edu":
		settings.ActiveTheme = "pendidikan_edu"
		settings.PrimaryColor = "#b4832c"
		settings.AccentColor = "#0c3532"
		settings.HomepageMode = "page"
		settings.ShowSidebar = true
		title = "Akademika Institute of Technology"
		blocks = []models.Block{
			{
				ID:   "edu_hero",
				Type: "hero",
				Props: map[string]any{
					"badge":      "ACADEMIC YEAR 2026–2027  •  ADMISSIONS OPEN",
					"title":      "Advancing Applied Science, Letters & Civic Leadership",
					"subtitle":   "Accredited undergraduate and doctoral programs supported by endowment fellowships, multidisciplinary laboratories, and global industry partnerships.",
					"buttonText": "Admissions Portal",
					"buttonUrl":  "#admission",
					"secText":    "Campus Dispatches",
					"secUrl":     "/blog",
					"bgImage":    "/static/img/demos/hero-campus.jpg",
					"align":      "left",
					"bgColor":    "#0c3532",
					"textColor":  "#ffffff",
				},
			},
			{
				ID:   "edu_stats",
				Type: "columns",
				Props: map[string]any{"columns": 3, "layout": "33-33-33"},
				Children: [][]models.Block{
					{{ID: "edu_c1", Type: "counter", Props: map[string]any{"icon": "book", "number": "18,400", "suffix": "+", "title": "Enrolled Scholars", "align": "left"}}},
					{{ID: "edu_c2", Type: "counter", Props: map[string]any{"icon": "award", "number": "94", "suffix": "%", "title": "Graduate Placement", "align": "left"}}},
					{{ID: "edu_c3", Type: "counter", Props: map[string]any{"icon": "microscope", "number": "120", "suffix": "", "title": "Research Institutes", "align": "left"}}},
				},
			},
			{
				ID:   "edu_prog",
				Type: "cards",
				Props: map[string]any{
					"heading":    "Schools & Featured Degree Tracks",
					"subheading": "Rigorous curricula combining theoretical foundations with laboratory apprenticeships.",
					"items": []map[string]any{
						{"icon": "cpu", "title": "B.Sc. Computer Science & Systems", "desc": "Operating systems, distributed computing, and machine intelligence with funded industry residencies."},
						{"icon": "briefcase", "title": "M.Sc. Quantitative Economics & Policy", "desc": "Econometrics, capital markets, and public policy analysis taught by senior faculty fellows."},
						{"icon": "award", "title": "Merit Fellowships & Tuition Grants", "desc": "Need-blind scholarships and full doctoral stipends for qualified international applicants."},
					},
				},
			},
			{
				ID:   "edu_feed",
				Type: "posts_feed",
				Props: map[string]any{
					"heading": "Campus Announcements & Research",
					"limit":   3,
					"demo_posts": []map[string]any{
						{"title": "Autumn 2026 Merit Fellowship Applications Now Open", "slug": "fall-scholarships-2026", "category": "Admissions", "author": "Office of Admissions", "date": "Dec 06, 2026", "image": "/static/img/demos/hero-campus.jpg", "excerpt": "Over 150 full-tuition endowed fellowships available for incoming undergraduate and doctoral candidates."},
						{"title": "Autonomous Systems Laboratory Awarded $2.4M National Grant", "slug": "robotics-research-grant", "category": "Research", "author": "School of Engineering", "date": "Dec 03, 2026", "image": "/static/img/demos/article-tech.jpg", "excerpt": "Multi-year federal funding supports clean-energy grid simulation and twelve postdoctoral appointments."},
						{"title": "Annual Industry Recruiting Symposium Concludes With 90+ Employers", "slug": "annual-career-fair", "category": "Campus Life", "author": "Career Services", "date": "Nov 29, 2026", "image": "/static/img/demos/hero-conseil.jpg", "excerpt": "Graduating seniors interviewed directly with research laboratories, advisory firms, and engineering teams."},
					},
				},
			},
			{
				ID:   "edu_faq",
				Type: "accordion",
				Props: map[string]any{
					"heading": "Admissions & Financial Aid FAQ",
					"items": []map[string]any{
						{"title": "Which credentials are required for first-year applicants?", "content": "<p>Official secondary transcripts, two academic faculty recommendations, a statement of purpose, and language proficiency verification where applicable.</p>"},
						{"title": "Are merit fellowships open to international students?", "content": "<p>Yes. All endowed academic scholarships evaluate domestic and international candidates on identical merit criteria.</p>"},
					},
				},
			},
			{
				ID:   "edu_contact_row",
				Type: "columns",
				Props: map[string]any{"columns": 2, "layout": "50-50"},
				Children: [][]models.Block{
					{{
						ID:   "edu_form",
						Type: "contact_form",
						Props: map[string]any{
							"heading":    "Request Prospectus & Campus Tour",
							"subheading": "Receive our 2026 academic catalog, tuition schedule, or arrange a guided visit.",
							"buttonText": "Request Prospectus",
						},
					}},
					{{ID: "edu_map", Type: "maps", Props: map[string]any{"address": "Stanford University, CA", "height": 340}}},
				},
			},
		}

	case "bisnis_agency":
		settings.ActiveTheme = "bisnis_agency"
		settings.PrimaryColor = "#c84b31"
		settings.AccentColor = "#0f2421"
		settings.HomepageMode = "page"
		settings.ShowSidebar = false
		title = "Conseil — Management & Strategy Advisory"
		blocks = []models.Block{
			{
				ID:   "biz_hero",
				Type: "hero",
				Props: map[string]any{
					"badge":      "STRATEGY  •  CAPITAL ADVISORY  •  DIGITAL ARCHITECTURE",
					"title":      "Clear Financial & Operational Strategy for Ambitious Firms",
					"subtitle":   "<p>We advise boards, founders, and middle-market operators on commercial growth, unit economics, and high-reliability digital systems.</p>",
					"buttonText": "Book Partner Consultation",
					"buttonUrl":  "#contact",
					"secText":    "Selected Case Studies",
					"secUrl":     "#cases",
					"sideImage":  "/static/img/demos/hero-conseil.jpg",
					"caption":    "420+ Advisory Mandates  •  3.4x Verified Client ROI",
					"align":      "left",
					"bgColor":    "#0f2421",
					"textColor":  "#f7f5f0",
				},
			},
			{
				ID:   "biz_logos",
				Type: "logos",
				Props: map[string]any{
					"title": "Representative Mandates & Institutional Partners",
					"items": []string{"NORTHSTAR", "MERIDIAN BANK", "APEX LABS", "CLOUDCORE", "VANGUARD"},
				},
			},
			{
				ID:   "biz_stats",
				Type: "columns",
				Props: map[string]any{"columns": 3, "layout": "33-33-33"},
				Children: [][]models.Block{
					{{ID: "biz_c1", Type: "counter", Props: map[string]any{"icon": "trending", "number": "3.4", "suffix": "x", "title": "Median Client ROI", "align": "left"}}},
					{{ID: "biz_c2", Type: "counter", Props: map[string]any{"icon": "briefcase", "number": "420", "suffix": "+", "title": "Delivered Mandates", "align": "left"}}},
					{{ID: "biz_c3", Type: "counter", Props: map[string]any{"icon": "compass", "number": "$85M", "suffix": "+", "title": "Incremental ARR Added", "align": "left"}}},
				},
			},
			{
				ID:   "biz_cards",
				Type: "cards",
				Props: map[string]any{
					"heading":    "Advisory Practice Areas",
					"subheading": "Senior-led execution from commercial diagnosis through operational rollout.",
					"variant":    "numbered",
					"items": []map[string]any{
						{"num": "01", "icon": "compass", "title": "Corporate Growth & Pricing", "desc": "Market expansion models, packaging strategy, and unit-economics discipline engineered for profitable scale."},
						{"num": "02", "icon": "briefcase", "title": "Financial & M&A Diligence", "desc": "Commercial due diligence, capital allocation frameworks, and post-acquisition integration."},
						{"num": "03", "icon": "zap", "title": "Digital Platform Modernization", "desc": "High-speed publishing ecosystems, revenue analytics, and conversion engineering built on Go."},
					},
				},
			},
			{
				ID:   "biz_about_split",
				Type: "columns",
				Props: map[string]any{"columns": 2, "layout": "50-50"},
				Children: [][]models.Block{
					{
						{ID: "biz_ab_h", Type: "heading", Props: map[string]any{"text": "Direct Senior Accountability From Day One", "level": "h2", "align": "left"}},
						{ID: "biz_ab_p", Type: "paragraph", Props: map[string]any{"html": "<p>Rather than delegating accounts to junior associates, our managing partners embed directly alongside your executive team from initial diagnostic review to quarterly board delivery.</p>", "align": "left"}},
						{ID: "biz_q", Type: "quote", Props: map[string]any{"text": "Working with Conseil doubled our qualified enterprise pipeline and lifted net dollar retention to 118% inside two quarters.", "author": "Claire Holloway, VP of Revenue at Northstar"}},
					},
					{
						{ID: "biz_p1", Type: "progress", Props: map[string]any{"title": "Multi-Year Mandate Renewal", "percent": 98, "barColor": "#0f2421"}},
						{ID: "biz_p2", Type: "progress", Props: map[string]any{"title": "On-Budget Milestone Execution", "percent": 96, "barColor": "#c84b31"}},
						{ID: "biz_p3", Type: "progress", Props: map[string]any{"title": "Pipeline Conversion Improvement", "percent": 88, "barColor": "#2c5e54"}},
					},
				},
			},
			{
				ID:   "biz_pricing",
				Type: "pricing",
				Props: map[string]any{
					"heading":    "Retainer & Advisory Engagements",
					"subheading": "Predictable quarterly engagements without hidden agency markups.",
					"plans": []map[string]any{
						{"name": "Advisory Diagnostic", "price": "$1,500", "period": "/mo", "featured": false, "features": []string{"Monthly Commercial Audit", "Pricing & Funnel Benchmarking", "Technical SEO Architecture", "Bi-Weekly Partner Review"}, "buttonText": "Start Diagnostic", "buttonUrl": "#contact"},
						{"name": "Growth Partner", "price": "$3,500", "period": "/mo", "featured": true, "features": []string{"Dedicated Managing Partner", "Full Editorial & Demand Engine", "Acquisition Channel Management", "Weekly Executive KPI Scorecard", "Priority Engineering Support"}, "buttonText": "Engage Growth Partner", "buttonUrl": "#contact"},
						{"name": "Board Retainer", "price": "Custom", "period": "", "featured": false, "features": []string{"Cross-Market Advisory Pod", "Investor & Board Preparation", "Custom Systems Architecture", "Contractual 24/7 SLA"}, "buttonText": "Request Proposal", "buttonUrl": "#contact"},
					},
				},
			},
			{
				ID:   "biz_team",
				Type: "team",
				Props: map[string]any{
					"heading":    "Managing Partners",
					"subheading": "Former operating executives, capital advisors, and principal systems architects.",
					"members": []map[string]any{
						{"avatar": "/static/img/demos/portrait-1.jpg", "name": "Claire Bennett", "role": "Managing Partner", "bio": "Sixteen years advising boards and SaaS executives on commercial efficiency and expansion."},
						{"avatar": "/static/img/demos/portrait-2.jpg", "name": "Marcus Sterling", "role": "Head of Financial Strategy", "bio": "Former corporate finance director who structured $1.2B in mid-market transactions."},
						{"avatar": "/static/img/demos/portrait-3.jpg", "name": "Dr. Ethan Park", "role": "Principal Systems Architect", "bio": "Leads enterprise platform modernization and high-speed single-binary web systems."},
					},
				},
			},
			{
				ID:   "biz_feed",
				Type: "posts_feed",
				Props: map[string]any{
					"heading": "Client Briefs & Research Notes",
					"limit":   3,
					"demo_posts": []map[string]any{
						{"title": "How Northstar Cut Page Load Time to 180ms and Lifted Trials 38%", "slug": "northstar-case-study", "category": "Case Study", "author": "Rachel Green", "date": "Dec 05, 2026", "image": "/static/img/demos/article-tech.jpg", "excerpt": "Replacing heavy legacy templates with lean Go rendering accelerated organic conversion across 14 markets."},
						{"title": "Capital-Efficient Pipeline Architecture for B2B Firms in 2027", "slug": "b2b-lead-playbook", "category": "Strategy", "author": "Tom Bradley", "date": "Dec 02, 2026", "image": "/static/img/demos/hero-corporate.jpg", "excerpt": "Aligning executive content, transparent pricing tiers, and qualification workflows."},
						{"title": "Structuring Enterprise Pricing Tiers Without Margin Erosion", "slug": "pricing-page-ux", "category": "Advisory", "author": "Claire Bennett", "date": "Nov 28, 2026", "image": "/static/img/demos/hero-news.jpg", "excerpt": "Clear package differentiation and buyer reassurance grounded in behavioral research."},
					},
				},
			},
			{
				ID:   "biz_faq",
				Type: "accordion",
				Props: map[string]any{
					"heading": "Engagement FAQ",
					"items": []map[string]any{
						{"title": "How quickly does onboarding begin after mandate sign-off?", "content": "<p>Onboarding begins within <strong>48 hours</strong>, opening with a commercial, pricing, and technical architecture diagnostic in week one.</p>"},
						{"title": "Do retainers require multi-year lock-ins?", "content": "<p>No. Both Advisory Diagnostic and Growth Partner engagements run on transparent quarterly or monthly terms.</p>"},
						{"title": "Can our editorial team update this entire layout visually?", "content": "<p>Yes — every headline, numbered service, team portrait, and case brief is editable inside <strong>Alates Sayap</strong> with full TinyMCE formatting.</p>"},
					},
				},
			},
			{
				ID:   "biz_contact_row",
				Type: "columns",
				Props: map[string]any{"columns": 2, "layout": "50-50"},
				Children: [][]models.Block{
					{{
						ID:   "biz_contact",
						Type: "contact_form",
						Props: map[string]any{
							"heading":    "Schedule a Partner Briefing",
							"subheading": "Outline your growth priorities and a managing partner will respond within one business day.",
							"buttonText": "Request Consultation",
						},
					}},
					{{ID: "biz_map", Type: "maps", Props: map[string]any{"address": "Wall Street, New York, NY", "height": 340}}},
				},
			},
		}

	case "minimalist":
		settings.ActiveTheme = "minimalist"
		settings.PrimaryColor = "#111827"
		settings.AccentColor = "#111827"
		settings.HomepageMode = "page"
		settings.ShowSidebar = false
		title = "Minimalist Studio"
		blocks = []models.Block{
			{
				ID:   "min_hero",
				Type: "hero",
				Props: map[string]any{
					"badge":      "SWISS EDITORIAL STUDIO",
					"title":      "Clarity Through Restraint.",
					"subtitle":   "An unhurried, typography-led showcase shaped around proportion, generous margins, and purposeful software.",
					"buttonText": "Read Journal",
					"buttonUrl":  "/blog",
					"secText":    "Studio Profile",
					"secUrl":     "/about",
					"align":      "left",
					"bgColor":    "#111827",
					"textColor":  "#ffffff",
				},
			},
			{
				ID:   "min_icons",
				Type: "columns",
				Props: map[string]any{"columns": 3, "layout": "33-33-33"},
				Children: [][]models.Block{
					{{ID: "min_i1", Type: "icon_box", Props: map[string]any{"icon": "layers", "title": "Identity Systems", "description": "Enduring visual architecture rooted in grid discipline and typographic hierarchy.", "align": "left"}}},
					{{ID: "min_i2", Type: "icon_box", Props: map[string]any{"icon": "feather", "title": "Editorial Web", "description": "Calm, distraction-free reading layouts tuned for long-form comprehension.", "align": "left"}}},
					{{ID: "min_i3", Type: "icon_box", Props: map[string]any{"icon": "terminal", "title": "Lean Engineering", "description": "Single-binary Go execution with sub-second response times and clean markup.", "align": "left"}}},
				},
			},
			{
				ID:   "min_feed",
				Type: "posts_feed",
				Props: map[string]any{
					"heading": "Selected Writing",
					"limit":   3,
					"demo_posts": []map[string]any{
						{"title": "On Whitespace and Cognitive Calm in Digital Products", "slug": "on-whitespace", "category": "Essay", "author": "Soren Lindqvist", "date": "Dec 04, 2026", "excerpt": "Why subtracting visual noise consistently strengthens reader trust and comprehension."},
						{"title": "Monochrome Palettes That Retain Warmth", "slug": "monochrome-palettes", "category": "Design", "author": "Claire Martin", "date": "Nov 30, 2026", "excerpt": "Using typographic contrast and measured cadence instead of decorative gradients."},
						{"title": "Architecture Notes: Shipping Single-Binary Web Systems", "slug": "single-binary-notes", "category": "Engineering", "author": "Kenji Sato", "date": "Nov 25, 2026", "excerpt": "How operational simplicity lowers long-term maintenance costs."},
					},
				},
			},
		}

	case "editorial":
		settings.ActiveTheme = "editorial"
		settings.PrimaryColor = "#92400e"
		settings.AccentColor = "#451a03"
		settings.FontFamily = "serif"
		settings.HomepageMode = "page"
		settings.ShowSidebar = true
		title = "The Alates Quarterly"
		blocks = []models.Block{
			{
				ID:   "ed_hero",
				Type: "hero",
				Props: map[string]any{
					"badge":      "QUARTERLY LITERARY & CULTURAL REVIEW",
					"title":      "Long-Form Dispatches, Criticism & Independent Essays",
					"subtitle":   "Warm serif typesetting designed for unhurried journalism, architectural reviews, and cultural notebooks.",
					"buttonText": "Browse Current Issue",
					"buttonUrl":  "/blog",
					"secText":    "About the Review",
					"secUrl":     "/about",
					"align":      "left",
					"bgColor":    "#29160a",
					"textColor":  "#fdfbf6",
				},
			},
			{
				ID:   "ed_quote",
				Type: "quote",
				Props: map[string]any{
					"text":   "Good editing is quiet architecture: every paragraph exists to bring clear light into the room.",
					"author": "Editor-in-Chief, The Alates Quarterly",
				},
			},
			{
				ID:   "ed_feed",
				Type: "posts_feed",
				Props: map[string]any{
					"heading": "Featured Essays",
					"limit":   4,
					"demo_posts": []map[string]any{
						{"title": "The Quiet Return of Independent Digital Periodicals", "slug": "independent-magazines", "category": "Culture", "author": "Eleanor Vance", "date": "Dec 06, 2026", "excerpt": "Why thoughtful readers are trading algorithmic streams for finite weekly editions."},
						{"title": "Letters From Kyoto: Craftsmanship in an Automated Era", "slug": "letters-from-kyoto", "category": "Dispatches", "author": "Haruki Tanaka", "date": "Dec 02, 2026", "excerpt": "Inside third-generation workshops pairing hand joinery with modern precision."},
						{"title": "Optical Sizing and Serif Rhythm for Long-Form Screens", "slug": "typefaces-screen-reading", "category": "Typography", "author": "Julian Mercer", "date": "Nov 27, 2026", "excerpt": "What centuries of bookbinding still teach modern web typographers."},
						{"title": "Winter Reading: Computing History and Civic Agency", "slug": "winter-book-review", "category": "Books", "author": "Nora Bellamy", "date": "Nov 21, 2026", "excerpt": "Three standout essays examining how public tools shape institutional resilience."},
					},
				},
			},
		}

	default: // modern_saas
		settings.ActiveTheme = "modern_saas"
		settings.PrimaryColor = "#ea580c"
		settings.AccentColor = "#111827"
		settings.HomepageMode = "page"
		settings.ShowSidebar = false
		title = "Alates Core Platform"
		blocks = []models.Block{
			{
				ID:   "saas_hero",
				Type: "hero",
				Props: map[string]any{
					"badge":      "ALATES CMS  •  ONE COLONY. INFINITE POSSIBILITIES.",
					"title":      "Publish Faster With Single-Binary Precision",
					"subtitle":   "Combine Sayap visual editing, integrated TinyMCE rich formatting, SEO Pro structured schema, and embedded SQLite performance.",
					"buttonText": "Read Journal",
					"buttonUrl":  "/blog",
					"secText":    "About Alates",
					"secUrl":     "/about",
					"sideImage":  "/static/img/demos/article-tech.jpg",
					"caption":    "Zero external runtime dependencies  •  Built with Go",
					"align":      "left",
					"bgColor":    "#111827",
					"textColor":  "#ffffff",
				},
			},
			{
				ID:   "saas_cards",
				Type: "cards",
				Props: map[string]any{
					"heading": "Platform Foundations",
					"variant": "numbered",
					"items": []map[string]any{
						{"num": "01", "icon": "layers", "title": "Alates Sayap Builder", "desc": "Drag-and-drop visual layout composition with Content, Style, Advanced tabs, Navigator, and TinyMCE."},
						{"num": "02", "icon": "globe", "title": "Integrated SEO Pro", "desc": "SERP snippet previews, Schema.org JSON-LD markup, XML sitemaps, and per-page meta controls."},
						{"num": "03", "icon": "zap", "title": "Compiled Go Binary", "desc": "No PHP interpreter or external database server required — ship a self-contained binary anywhere."},
					},
				},
			},
			{
				ID:   "saas_feed",
				Type: "posts_feed",
				Props: map[string]any{
					"heading": "Product Notes & Guides",
					"limit":   3,
					"demo_posts": []map[string]any{
						{"title": "Introducing Alates: Collaborative Content Ecosystem", "slug": "introducing-alates-2", "category": "Announcements", "author": "Alates Team", "date": "Dec 06, 2026", "image": "/static/img/demos/article-tech.jpg", "excerpt": "Inside the Sayap page builder, modular widget areas, and five flagship industry themes."},
						{"title": "Technical SEO Architecture with Alates SEO Pro", "slug": "seo-pro-guide", "category": "Guides", "author": "Alates Team", "date": "Dec 04, 2026", "image": "/static/img/demos/hero-corporate.jpg", "excerpt": "Structured JSON-LD entities, Open Graph tags, and keyword checklists built into your editor."},
						{"title": "Monetizing Publications With Native Ad Slots", "slug": "monetizing-ad-slots", "category": "Guides", "author": "Alates Team", "date": "Dec 01, 2026", "image": "/static/img/demos/hero-news.jpg", "excerpt": "Configure header leaderboards, sidebar units, and custom ad code without third-party scripts."},
					},
				},
			},
		}
	}

	return settings, title, blocks
}

// ApplyThemeDemo activates a theme, updates brand palette, and installs its English starter Homepage.
func (s *Store) ApplyThemeDemo(themeSlug string, authorID int64) (*models.ContentItem, error) {
	cur, _ := s.GetSettings()
	settings, title, blocks := BuildThemeDemo(themeSlug, cur)

	if err := s.SaveSettings(settings); err != nil {
		return nil, err
	}

	existingHome, _ := s.GetHomepage()
	item := &models.ContentItem{
		Type:       "page",
		Status:     "published",
		Title:      title,
		Slug:       "home",
		Excerpt:    "Starter layout for " + themeSlug,
		Blocks:     blocks,
		AuthorID:   authorID,
		IsHomepage: true,
		SEOTitle:   settings.SiteTitle + " — " + title,
		SEODesc:    settings.SiteTagline,
	}
	if existingHome != nil {
		item.ID = existingHome.ID
		item.Slug = existingHome.Slug
	}
	return s.SaveContent(item)
}

// GetActivePlugins returns a map of pluginSlug -> bool.
func (s *Store) GetActivePlugins() (map[string]bool, error) {
	res := map[string]bool{
		"sayap":             true,
		"seo-sitemap":       true,
		"reading-time":      true,
		"contact-form":      true,
		"custom-css":        true,
		"social-share":      true,
		"table-of-contents": true,
		"code-highlight":    true,
		"rss-feed":          true,
		"security-headers":  true,
		"maintenance-mode":  false,
		"claude-ai":         true,
	}
	raw, ok, err := s.GetOption("active_plugins")
	if err != nil || !ok || raw == "" {
		return res, err
	}
	_ = json.Unmarshal([]byte(raw), &res)
	return res, nil
}

// SaveActivePlugins saves plugin activation states.
func (s *Store) SaveActivePlugins(states map[string]bool) error {
	b, err := json.Marshal(states)
	if err != nil {
		return err
	}
	return s.SetOption("active_plugins", string(b))
}

// InstallSite creates the initial admin user, settings, and optional demo content.
func (s *Store) InstallSite(siteTitle, tagline, username, email, password string, installDemo bool) (*models.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	res, err := s.DB.Exec(
		`INSERT INTO users (username, email, display_name, role, password_hash) VALUES (?, ?, ?, 'admin', ?)`,
		strings.TrimSpace(username), strings.TrimSpace(email), strings.TrimSpace(username), hash,
	)
	if err != nil {
		return nil, err
	}
	uid, _ := res.LastInsertId()

	settings, _ := s.GetSettings()
	if siteTitle != "" {
		settings.SiteTitle = siteTitle
	}
	if tagline != "" {
		settings.SiteTagline = tagline
	}
	if err := s.SaveSettings(settings); err != nil {
		return nil, err
	}
	_ = s.SaveActivePlugins(map[string]bool{
		"sayap":             true,
		"seo-sitemap":       true,
		"reading-time":      true,
		"contact-form":      true,
		"custom-css":        true,
		"social-share":      true,
		"table-of-contents": true,
		"code-highlight":    true,
		"rss-feed":          true,
		"security-headers":  true,
		"maintenance-mode":  false,
		"claude-ai":         true,
	})

	if installDemo {
		if err := s.seedStarterContent(uid, settings.SiteTitle); err != nil {
			return nil, err
		}
	}

	return s.GetUserByID(uid)
}

func (s *Store) seedStarterContent(authorID int64, siteTitle string) error {
	// Seed categories
	_, _ = s.DB.Exec(`INSERT OR IGNORE INTO categories (name, slug, description) VALUES ('Announcements', 'announcements', 'Product updates and news')`)
	_, _ = s.DB.Exec(`INSERT OR IGNORE INTO categories (name, slug, description) VALUES ('Guides', 'guides', 'Step-by-step tutorials')`)

	// Starter Homepage using Visual Drag & Drop blocks
	homeBlocks := []models.Block{
		{
			ID:   "blk_hero_1",
			Type: "hero",
			Props: map[string]any{
				"badge":       "Open Source Go CMS",
				"title":       "Build Beautiful Websites with Drag & Drop Speed",
				"subtitle":    siteTitle + " is powered by Alates — an open-source visual publishing CMS compiled into a single ultra-fast Go binary.",
				"buttonText":  "Explore Blog",
				"buttonUrl":   "/blog",
				"secText":     "Open Admin",
				"secUrl":      "/al-admin",
				"align":       "center",
				"bgColor":     "#0f172a",
				"textColor":   "#ffffff",
			},
		},
		{
			ID:   "blk_cards_1",
			Type: "cards",
			Props: map[string]any{
				"heading": "Why Creators Love Alates",
				"items": []map[string]any{
					{
						"title": "Visual Drag & Drop",
						"desc":  "Arrange heroes, multi-column layouts, images, buttons, and forms visually — zero coding required.",
						"icon":  "layers",
					},
					{
						"title": "Single Go Binary",
						"desc":  "No PHP, no heavy stack. Deploy anywhere with built-in SQLite and embedded assets.",
						"icon":  "zap",
					},
					{
						"title": "Themes, Menus & Plugins",
						"desc":  "Switch themes instantly, build custom navigation menus, and toggle modular plugins in one click.",
						"icon":  "globe",
					},
				},
			},
		},
		{
			ID:   "blk_cols_1",
			Type: "columns",
			Props: map[string]any{
				"columns": 2,
				"gap":     "24px",
			},
			Children: [][]models.Block{
				{
					{
						ID:   "blk_col_h",
						Type: "heading",
						Props: map[string]any{
							"text":  "Intuitive Editing, Modern Go Speed",
							"level": "h2",
							"align": "left",
						},
					},
					{
						ID:   "blk_col_p",
						Type: "paragraph",
						Props: map[string]any{
							"html":  "<p>Edit any block directly on the canvas, upload images to your Media Library, and customize colors and typography in real time.</p>",
							"align": "left",
						},
					},
					{
						ID:   "blk_col_btn",
						Type: "button",
						Props: map[string]any{
							"text":  "Read About Us",
							"url":   "/about",
							"style": "primary",
							"align": "left",
						},
					},
				},
				{
					{
						ID:   "blk_col_quote",
						Type: "quote",
						Props: map[string]any{
							"text":   "Simplicity is about subtracting the obvious and adding the meaningful. Alates brings effortless visual publishing to Go.",
							"author": "Alates Open Source Community",
						},
					},
				},
			},
		},
		{
			ID:   "blk_feed_1",
			Type: "posts_feed",
			Props: map[string]any{
				"heading": "Latest From the Blog",
				"limit":   3,
			},
		},
		{
			ID:   "blk_contact_1",
			Type: "contact_form",
			Props: map[string]any{
				"heading":    "Get in Touch",
				"subheading": "Have a question? Send us a message directly using this drag-and-drop Contact Form block.",
				"buttonText": "Send Message",
			},
		},
	}

	aboutBlocks := []models.Block{
		{
			ID:   "blk_about_h1",
			Type: "heading",
			Props: map[string]any{
				"text":  "About " + siteTitle,
				"level": "h1",
				"align": "left",
			},
		},
		{
			ID:   "blk_about_p1",
			Type: "paragraph",
			Props: map[string]any{
				"html":  "<p>Welcome! This is an example page created with the <strong>Alates Drag & Drop Builder</strong>. You can open it in the Admin Dashboard, rearrange blocks, change themes, or add new columns effortlessly.</p>",
				"align": "left",
			},
		},
	}

	postBlocks := []models.Block{
		{
			ID:   "blk_post_p1",
			Type: "paragraph",
			Props: map[string]any{
				"html":  "<p>Welcome to <strong>Alates</strong>! This is your very first post. Edit or delete it from <code>/al-admin</code>, or drag new blocks right onto the page.</p>",
				"align": "left",
			},
		},
		{
			ID:   "blk_post_q1",
			Type: "quote",
			Props: map[string]any{
				"text":   "Every great website starts with a blank canvas — and a fast publishing tool.",
				"author": "Alates Starter",
			},
		},
		{
			ID:   "blk_post_p2",
			Type: "paragraph",
			Props: map[string]any{
				"html":  "<p>Try switching themes under <strong>Appearance → Themes</strong>, building your header menu under <strong>Appearance → Menus</strong>, or toggling SEO &amp; Reading Time plugins under <strong>Plugins</strong>.</p>",
				"align": "left",
			},
		},
	}

	_, _ = s.SaveContent(&models.ContentItem{
		Type:       "page",
		Status:     "published",
		Title:      "Home",
		Slug:       "home",
		Excerpt:    "Welcome to our Alates website.",
		Blocks:     homeBlocks,
		AuthorID:   authorID,
		IsHomepage: true,
		SEOTitle:   siteTitle + " — Home",
		SEODesc:    "Built with Alates Open Source Drag & Drop CMS.",
	})

	_, _ = s.SaveContent(&models.ContentItem{
		Type:     "page",
		Status:   "published",
		Title:    "About",
		Slug:     "about",
		Excerpt:  "Learn more about this site.",
		Blocks:   aboutBlocks,
		AuthorID: authorID,
	})

	_, _ = s.SaveContent(&models.ContentItem{
		Type:       "post",
		Status:     "published",
		Title:      "Hello World! Welcome to Alates",
		Slug:       "hello-world",
		Excerpt:    "Discover how Alates combines intuitive visual publishing with Go single-binary speed and drag & drop editing.",
		Blocks:     postBlocks,
		CategoryID: 2,
		AuthorID:   authorID,
	})

	// Seed default header, sidebar & footer menus
	_ = s.ReplaceMenu("header", []models.MenuItem{
		{Location: "header", Label: "Home", URL: "/", Target: "_self", Order: 1},
		{Location: "header", Label: "Blog", URL: "/blog", Target: "_self", Order: 2},
		{Location: "header", Label: "About", URL: "/about", Target: "_self", Order: 3},
	})
	_ = s.ReplaceMenu("sidebar", []models.MenuItem{
		{Location: "sidebar", Label: "Home", URL: "/", Target: "_self", Order: 1},
		{Location: "sidebar", Label: "All Articles", URL: "/blog", Target: "_self", Order: 2},
		{Location: "sidebar", Label: "Guides", URL: "/category/guides", Target: "_self", Order: 3},
		{Location: "sidebar", Label: "About Us", URL: "/about", Target: "_self", Order: 4},
	})
	_ = s.ReplaceMenu("footer", []models.MenuItem{
		{Location: "footer", Label: "Home", URL: "/", Target: "_self", Order: 1},
		{Location: "footer", Label: "Blog", URL: "/blog", Target: "_self", Order: 2},
		{Location: "footer", Label: "Admin", URL: "/al-admin", Target: "_self", Order: 3},
	})

	// Seed default sidebar widgets (Sidebar Menu + Ad Slot + Categories)
	_ = s.ReplaceAreaWidgets("sidebar", []models.Widget{
		{
			Area:   "sidebar",
			Type:   "sidebar_menu",
			Title:  "Quick Navigation",
			Active: true,
			Props:  map[string]any{"menu_location": "sidebar"},
		},
		{
			Area:   "sidebar",
			Type:   "ad_banner",
			Title:  "Sponsored Ad",
			Active: true,
			Props: map[string]any{
				"mode":        "promo",
				"headline":    "Place Your Ad Here",
				"description": "Ready-to-use 300x250 ad slot. Replace with a banner image or AdSense code via Appearance → Widgets.",
				"buttonText":  "Advertise With Us",
				"linkUrl":     "/#contact",
				"bgColor":     "#1e293b",
				"textColor":   "#ffffff",
				"showBadge":   true,
				"badgeText":   "Sponsored Ad",
			},
		},
		{
			Area:   "sidebar",
			Type:   "categories",
			Title:  "Categories",
			Active: true,
			Props:  map[string]any{},
		},
	})

	return nil
}

// --- Users ---

func (s *Store) GetUserByUsername(username string) (*models.User, error) {
	u := &models.User{}
	err := s.DB.QueryRow(
		`SELECT id, username, email, display_name, role, password_hash, created_at FROM users WHERE username = ? OR email = ?`,
		username, username,
	).Scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.Role, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (s *Store) GetUserByID(id int64) (*models.User, error) {
	u := &models.User{}
	err := s.DB.QueryRow(
		`SELECT id, username, email, display_name, role, password_hash, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.Role, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (s *Store) ListUsers() ([]models.User, error) {
	rows, err := s.DB.Query(`SELECT id, username, email, display_name, role, created_at FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.DisplayName, &u.Role, &u.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func (s *Store) CreateUser(username, email, displayName, role, password string) (*models.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	if displayName == "" {
		displayName = username
	}
	if role == "" {
		role = "editor"
	}
	res, err := s.DB.Exec(
		`INSERT INTO users (username, email, display_name, role, password_hash) VALUES (?, ?, ?, ?, ?)`,
		strings.TrimSpace(username), strings.TrimSpace(email), strings.TrimSpace(displayName), role, hash,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetUserByID(id)
}

func (s *Store) DeleteUser(id int64) error {
	var count int
	if err := s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count <= 1 {
		return errors.New("cannot delete the last user")
	}
	_, err := s.DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}

// --- Categories ---

func (s *Store) ListCategories() ([]models.Category, error) {
	rows, err := s.DB.Query(`
		SELECT c.id, c.name, c.slug, c.description,
			(SELECT COUNT(*) FROM contents p WHERE p.category_id = c.id AND p.type = 'post') AS post_count
		FROM categories c ORDER BY c.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.PostCount); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *Store) CreateCategory(name, slug, desc string) (*models.Category, error) {
	if slug == "" {
		slug = Slugify(name)
	} else {
		slug = Slugify(slug)
	}
	res, err := s.DB.Exec(`INSERT INTO categories (name, slug, description) VALUES (?, ?, ?)`, strings.TrimSpace(name), slug, desc)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &models.Category{ID: id, Name: name, Slug: slug, Description: desc}, nil
}

func (s *Store) DeleteCategory(id int64) error {
	if id == 1 {
		return errors.New("cannot delete default category")
	}
	_, _ = s.DB.Exec(`UPDATE contents SET category_id = 1 WHERE category_id = ?`, id)
	_, err := s.DB.Exec(`DELETE FROM categories WHERE id = ?`, id)
	return err
}

// --- Contents (Posts & Pages) ---

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slugify converts a title into a URL-safe slug.
func Slugify(input string) string {
	s := strings.ToLower(strings.TrimSpace(input))
	s = nonAlnumRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return fmt.Sprintf("item-%d", time.Now().Unix())
	}
	return s
}

func (s *Store) SaveContent(item *models.ContentItem) (*models.ContentItem, error) {
	if item.Type == "" {
		item.Type = "post"
	}
	if item.Status == "" {
		item.Status = "draft"
	}
	if item.Title == "" {
		item.Title = "Untitled"
	}
	if item.Slug == "" {
		item.Slug = Slugify(item.Title)
	} else {
		item.Slug = Slugify(item.Slug)
	}
	if item.CategoryID <= 0 {
		item.CategoryID = 1
	}
	if item.AuthorID <= 0 {
		item.AuthorID = 1
	}
	if item.Blocks == nil && item.BlocksJSON != "" {
		_ = json.Unmarshal([]byte(item.BlocksJSON), &item.Blocks)
	}
	if item.Blocks == nil {
		item.Blocks = []models.Block{}
	}
	b, err := json.Marshal(item.Blocks)
	if err != nil {
		return nil, err
	}
	item.BlocksJSON = string(b)

	// If marked as homepage, clear previous homepage flag
	if item.Type == "page" && item.IsHomepage {
		_, _ = s.DB.Exec(`UPDATE contents SET is_homepage = 0 WHERE type = 'page'`)
	}

	now := time.Now()
	if item.ID == 0 {
		item.Slug = s.ensureUniqueSlug(item.Type, item.Slug, 0)
		res, err := s.DB.Exec(`
			INSERT INTO contents (type, status, title, slug, excerpt, blocks_json, featured_image, category_id, author_id, seo_title, seo_description, is_homepage, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, item.Type, item.Status, item.Title, item.Slug, item.Excerpt, item.BlocksJSON, item.FeaturedImage, item.CategoryID, item.AuthorID, item.SEOTitle, item.SEODesc, boolToInt(item.IsHomepage), now, now)
		if err != nil {
			return nil, err
		}
		item.ID, _ = res.LastInsertId()
	} else {
		item.Slug = s.ensureUniqueSlug(item.Type, item.Slug, item.ID)
		_, err := s.DB.Exec(`
			UPDATE contents
			SET status = ?, title = ?, slug = ?, excerpt = ?, blocks_json = ?, featured_image = ?, category_id = ?, seo_title = ?, seo_description = ?, is_homepage = ?, updated_at = ?
			WHERE id = ?
		`, item.Status, item.Title, item.Slug, item.Excerpt, item.BlocksJSON, item.FeaturedImage, item.CategoryID, item.SEOTitle, item.SEODesc, boolToInt(item.IsHomepage), now, item.ID)
		if err != nil {
			return nil, err
		}
	}
	return s.GetContentByID(item.ID)
}

func (s *Store) ensureUniqueSlug(contentType, baseSlug string, ignoreID int64) string {
	slug := baseSlug
	for i := 2; i < 100; i++ {
		var count int
		_ = s.DB.QueryRow(`SELECT COUNT(*) FROM contents WHERE type = ? AND slug = ? AND id != ?`, contentType, slug, ignoreID).Scan(&count)
		if count == 0 {
			return slug
		}
		slug = fmt.Sprintf("%s-%d", baseSlug, i)
	}
	return fmt.Sprintf("%s-%d", baseSlug, time.Now().Unix())
}

func (s *Store) GetContentByID(id int64) (*models.ContentItem, error) {
	return s.scanSingleContent(`
		SELECT c.id, c.type, c.status, c.title, c.slug, c.excerpt, c.blocks_json, c.featured_image,
		       c.category_id, COALESCE(cat.name, 'Uncategorized'), COALESCE(cat.slug, 'uncategorized'),
		       c.author_id, COALESCE(u.display_name, 'Admin'), c.seo_title, c.seo_description, c.is_homepage, c.created_at, c.updated_at
		FROM contents c
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN users u ON c.author_id = u.id
		WHERE c.id = ?
	`, id)
}

func (s *Store) GetPublishedBySlug(contentType, slug string) (*models.ContentItem, error) {
	return s.scanSingleContent(`
		SELECT c.id, c.type, c.status, c.title, c.slug, c.excerpt, c.blocks_json, c.featured_image,
		       c.category_id, COALESCE(cat.name, 'Uncategorized'), COALESCE(cat.slug, 'uncategorized'),
		       c.author_id, COALESCE(u.display_name, 'Admin'), c.seo_title, c.seo_description, c.is_homepage, c.created_at, c.updated_at
		FROM contents c
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN users u ON c.author_id = u.id
		WHERE c.type = ? AND c.slug = ? AND c.status = 'published'
	`, contentType, slug)
}

func (s *Store) GetHomepage() (*models.ContentItem, error) {
	item, err := s.scanSingleContent(`
		SELECT c.id, c.type, c.status, c.title, c.slug, c.excerpt, c.blocks_json, c.featured_image,
		       c.category_id, COALESCE(cat.name, 'Uncategorized'), COALESCE(cat.slug, 'uncategorized'),
		       c.author_id, COALESCE(u.display_name, 'Admin'), c.seo_title, c.seo_description, c.is_homepage, c.created_at, c.updated_at
		FROM contents c
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN users u ON c.author_id = u.id
		WHERE c.type = 'page' AND c.status = 'published' AND c.is_homepage = 1
		LIMIT 1
	`)
	if item != nil || err != nil {
		return item, err
	}
	return s.GetPublishedBySlug("page", "home")
}

func (s *Store) scanSingleContent(query string, args ...any) (*models.ContentItem, error) {
	var c models.ContentItem
	var isHome int
	err := s.DB.QueryRow(query, args...).Scan(
		&c.ID, &c.Type, &c.Status, &c.Title, &c.Slug, &c.Excerpt, &c.BlocksJSON, &c.FeaturedImage,
		&c.CategoryID, &c.CategoryName, &c.CategorySlug,
		&c.AuthorID, &c.AuthorName, &c.SEOTitle, &c.SEODesc, &isHome, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.IsHomepage = isHome == 1
	_ = json.Unmarshal([]byte(c.BlocksJSON), &c.Blocks)
	return &c, nil
}

// ListContents returns posts or pages filtered by optional type, status, categorySlug, and limit.
func (s *Store) ListContents(contentType, status, categorySlug string, limit int) ([]models.ContentItem, error) {
	var where []string
	var args []any
	if contentType != "" {
		where = append(where, "c.type = ?")
		args = append(args, contentType)
	}
	if status != "" {
		where = append(where, "c.status = ?")
		args = append(args, status)
	}
	if categorySlug != "" {
		where = append(where, "cat.slug = ?")
		args = append(args, categorySlug)
	}
	clause := ""
	if len(where) > 0 {
		clause = "WHERE " + strings.Join(where, " AND ")
	}
	limitSQL := ""
	if limit > 0 {
		limitSQL = fmt.Sprintf("LIMIT %d", limit)
	}

	query := fmt.Sprintf(`
		SELECT c.id, c.type, c.status, c.title, c.slug, c.excerpt, c.blocks_json, c.featured_image,
		       c.category_id, COALESCE(cat.name, 'Uncategorized'), COALESCE(cat.slug, 'uncategorized'),
		       c.author_id, COALESCE(u.display_name, 'Admin'), c.seo_title, c.seo_description, c.is_homepage, c.created_at, c.updated_at
		FROM contents c
		LEFT JOIN categories cat ON c.category_id = cat.id
		LEFT JOIN users u ON c.author_id = u.id
		%s
		ORDER BY c.is_homepage DESC, c.updated_at DESC
		%s
	`, clause, limitSQL)

	rows, err := s.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.ContentItem
	for rows.Next() {
		var c models.ContentItem
		var isHome int
		if err := rows.Scan(
			&c.ID, &c.Type, &c.Status, &c.Title, &c.Slug, &c.Excerpt, &c.BlocksJSON, &c.FeaturedImage,
			&c.CategoryID, &c.CategoryName, &c.CategorySlug,
			&c.AuthorID, &c.AuthorName, &c.SEOTitle, &c.SEODesc, &isHome, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		c.IsHomepage = isHome == 1
		_ = json.Unmarshal([]byte(c.BlocksJSON), &c.Blocks)
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *Store) DeleteContent(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM contents WHERE id = ?`, id)
	return err
}

// --- Media ---

func (s *Store) CreateMedia(m *models.MediaItem) (*models.MediaItem, error) {
	res, err := s.DB.Exec(
		`INSERT INTO media (filename, orig_name, url, mime_type, size_bytes, alt_text, uploaded_by) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		m.Filename, m.OrigName, m.URL, m.MimeType, m.SizeBytes, m.AltText, m.UploadedBy,
	)
	if err != nil {
		return nil, err
	}
	m.ID, _ = res.LastInsertId()
	m.CreatedAt = time.Now()
	return m, nil
}

func (s *Store) ListMedia() ([]models.MediaItem, error) {
	rows, err := s.DB.Query(`SELECT id, filename, orig_name, url, mime_type, size_bytes, alt_text, uploaded_by, created_at FROM media ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.MediaItem
	for rows.Next() {
		var m models.MediaItem
		if err := rows.Scan(&m.ID, &m.Filename, &m.OrigName, &m.URL, &m.MimeType, &m.SizeBytes, &m.AltText, &m.UploadedBy, &m.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *Store) GetMediaByID(id int64) (*models.MediaItem, error) {
	var m models.MediaItem
	err := s.DB.QueryRow(`SELECT id, filename, orig_name, url, mime_type, size_bytes, alt_text, uploaded_by, created_at FROM media WHERE id = ?`, id).
		Scan(&m.ID, &m.Filename, &m.OrigName, &m.URL, &m.MimeType, &m.SizeBytes, &m.AltText, &m.UploadedBy, &m.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &m, err
}

func (s *Store) DeleteMedia(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM media WHERE id = ?`, id)
	return err
}

// --- Menus ---

func (s *Store) ListMenu(location string) ([]models.MenuItem, error) {
	rows, err := s.DB.Query(`SELECT id, location, label, url, target, sort_order FROM menus WHERE location = ? ORDER BY sort_order ASC, id ASC`, location)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.MenuItem
	for rows.Next() {
		var m models.MenuItem
		if err := rows.Scan(&m.ID, &m.Location, &m.Label, &m.URL, &m.Target, &m.Order); err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *Store) ReplaceMenu(location string, items []models.MenuItem) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM menus WHERE location = ?`, location); err != nil {
		return err
	}
	for i, item := range items {
		target := item.Target
		if target == "" {
			target = "_self"
		}
		if _, err := tx.Exec(
			`INSERT INTO menus (location, label, url, target, sort_order) VALUES (?, ?, ?, ?, ?)`,
			location, item.Label, item.URL, target, i+1,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// --- Widgets ---

func (s *Store) ListWidgets(area string, activeOnly bool) ([]models.Widget, error) {
	query := `SELECT id, area, type, title, props_json, sort_order, active FROM widgets WHERE area = ?`
	if activeOnly {
		query += ` AND active = 1`
	}
	query += ` ORDER BY sort_order ASC, id ASC`
	rows, err := s.DB.Query(query, area)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.Widget
	for rows.Next() {
		var w models.Widget
		var propsJSON string
		var act int
		if err := rows.Scan(&w.ID, &w.Area, &w.Type, &w.Title, &propsJSON, &w.Order, &act); err != nil {
			return nil, err
		}
		w.Active = act == 1
		w.Props = map[string]any{}
		_ = json.Unmarshal([]byte(propsJSON), &w.Props)
		list = append(list, w)
	}
	return list, rows.Err()
}

func (s *Store) ReplaceAreaWidgets(area string, items []models.Widget) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM widgets WHERE area = ?`, area); err != nil {
		return err
	}
	for i, item := range items {
		if item.Props == nil {
			item.Props = map[string]any{}
		}
		b, err := json.Marshal(item.Props)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO widgets (area, type, title, props_json, sort_order, active) VALUES (?, ?, ?, ?, ?, ?)`,
			area, item.Type, item.Title, string(b), i+1, boolToInt(item.Active),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// --- Contact Submissions ---

func (s *Store) SaveContactSubmission(sub *models.ContactSubmission) error {
	_, err := s.DB.Exec(
		`INSERT INTO contact_submissions (name, email, message, page_slug) VALUES (?, ?, ?, ?)`,
		sub.Name, sub.Email, sub.Message, sub.PageSlug,
	)
	return err
}

func (s *Store) ListContactSubmissions() ([]models.ContactSubmission, error) {
	rows, err := s.DB.Query(`SELECT id, name, email, message, page_slug, created_at FROM contact_submissions ORDER BY id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []models.ContactSubmission
	for rows.Next() {
		var sub models.ContactSubmission
		if err := rows.Scan(&sub.ID, &sub.Name, &sub.Email, &sub.Message, &sub.PageSlug, &sub.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, sub)
	}
	return list, rows.Err()
}

// --- Stats ---

type DashboardStats struct {
	PostsCount       int `json:"posts_count"`
	PublishedPosts   int `json:"published_posts"`
	PagesCount       int `json:"pages_count"`
	MediaCount       int `json:"media_count"`
	UsersCount       int `json:"users_count"`
	SubmissionsCount int `json:"submissions_count"`
}

func (s *Store) GetStats() (DashboardStats, error) {
	var st DashboardStats
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM contents WHERE type = 'post'`).Scan(&st.PostsCount)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM contents WHERE type = 'post' AND status = 'published'`).Scan(&st.PublishedPosts)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM contents WHERE type = 'page'`).Scan(&st.PagesCount)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM media`).Scan(&st.MediaCount)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&st.UsersCount)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM contact_submissions`).Scan(&st.SubmissionsCount)
	return st, nil
}

// EnsureInstanceID returns a stable random anonymous ID for usage telemetry.
func (s *Store) EnsureInstanceID() (string, error) {
	val, ok, err := s.GetOption("instance_id")
	if err != nil {
		return "", err
	}
	if ok && val != "" {
		return val, nil
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := "alates-" + hex.EncodeToString(b)
	if err := s.SetOption("instance_id", id); err != nil {
		return "", err
	}
	return id, nil
}

// RecordTelemetryPing stores or updates an anonymous installation heartbeat.
func (s *Store) RecordTelemetryPing(p models.TelemetryPing) error {
	if p.InstanceID == "" {
		return errors.New("instance_id required")
	}
	_, err := s.DB.Exec(`
		INSERT INTO telemetry_instances (instance_id, version, os, arch, active_theme, posts_count, pages_count, pings_count, first_seen, last_seen)
		VALUES (?, ?, ?, ?, ?, ?, ?, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT(instance_id) DO UPDATE SET
			version = excluded.version,
			os = excluded.os,
			arch = excluded.arch,
			active_theme = excluded.active_theme,
			posts_count = excluded.posts_count,
			pages_count = excluded.pages_count,
			pings_count = telemetry_instances.pings_count + 1,
			last_seen = CURRENT_TIMESTAMP
	`, p.InstanceID, p.Version, p.OS, p.Arch, p.ActiveTheme, p.PostsCount, p.PagesCount)
	return err
}

// GetTelemetryStats aggregates anonymous installation and theme adoption metrics.
func (s *Store) GetTelemetryStats() (models.TelemetryStats, error) {
	var out models.TelemetryStats
	out.ByTheme = []models.TelemetryBucket{}
	out.ByOS = []models.TelemetryBucket{}

	_ = s.DB.QueryRow(`SELECT COUNT(*), COALESCE(SUM(posts_count), 0), COALESCE(SUM(pages_count), 0) FROM telemetry_instances`).
		Scan(&out.TotalInstallations, &out.TotalPosts, &out.TotalPages)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM telemetry_instances WHERE last_seen >= datetime('now', '-30 days')`).Scan(&out.Active30Days)
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM telemetry_instances WHERE last_seen >= datetime('now', '-1 day')`).Scan(&out.Active24Hours)

	themeRows, err := s.DB.Query(`SELECT active_theme, COUNT(*) as c FROM telemetry_instances WHERE active_theme != '' GROUP BY active_theme ORDER BY c DESC LIMIT 10`)
	if err == nil {
		defer themeRows.Close()
		for themeRows.Next() {
			var b models.TelemetryBucket
			if themeRows.Scan(&b.Label, &b.Count) == nil {
				out.ByTheme = append(out.ByTheme, b)
			}
		}
	}

	osRows, err := s.DB.Query(`SELECT os, COUNT(*) as c FROM telemetry_instances WHERE os != '' GROUP BY os ORDER BY c DESC LIMIT 10`)
	if err == nil {
		defer osRows.Close()
		for osRows.Next() {
			var b models.TelemetryBucket
			if osRows.Scan(&b.Label, &b.Count) == nil {
				out.ByOS = append(out.ByOS, b)
			}
		}
	}
	return out, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
