package models

import "time"

// User represents a Alates dashboard user (Administrator, Editor, Author).
type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"display_name"`
	Role         string    `json:"role"` // admin, editor, author
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// Block represents a single visual drag-and-drop content block.
// Blocks are stored as JSON inside pages/posts and rendered cleanly on the frontend.
type Block struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"` // hero, heading, paragraph, image, columns, button, cards, quote, video, divider, posts_feed, contact_form, html
	Props    map[string]any    `json:"props"`
	Children [][]Block         `json:"children,omitempty"` // For multi-column layouts: Children[colIndex] -> []Block
	Styles   map[string]string `json:"styles,omitempty"`
}

// ContentItem represents either a Blog Post or a Static Page (unified WordPress wp_posts concept).
type ContentItem struct {
	ID            int64     `json:"id"`
	Type          string    `json:"type"`   // "post" or "page"
	Status        string    `json:"status"` // "draft" or "published"
	Title         string    `json:"title"`
	Slug          string    `json:"slug"`
	Excerpt       string    `json:"excerpt"`
	BlocksJSON    string    `json:"blocks_json"`
	Blocks        []Block   `json:"blocks"`
	FeaturedImage string    `json:"featured_image"`
	CategoryID    int64     `json:"category_id"`
	CategoryName  string    `json:"category_name,omitempty"`
	CategorySlug  string    `json:"category_slug,omitempty"`
	AuthorID      int64     `json:"author_id"`
	AuthorName    string    `json:"author_name,omitempty"`
	SEOTitle      string    `json:"seo_title"`
	SEODesc       string    `json:"seo_description"`
	IsHomepage    bool      `json:"is_homepage"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Category groups blog posts.
type Category struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	PostCount   int    `json:"post_count"`
}

// MediaItem represents an uploaded image or file in the Media Library.
type MediaItem struct {
	ID         int64     `json:"id"`
	Filename   string    `json:"filename"`
	OrigName   string    `json:"orig_name"`
	URL        string    `json:"url"`
	MimeType   string    `json:"mime_type"`
	SizeBytes  int64     `json:"size_bytes"`
	AltText    string    `json:"alt_text"`
	UploadedBy int64     `json:"uploaded_by"`
	CreatedAt  time.Time `json:"created_at"`
}

// MenuItem represents a navigation link in header or footer menus.
type MenuItem struct {
	ID       int64  `json:"id"`
	Location string `json:"location"` // "header" or "footer"
	Label    string `json:"label"`
	URL      string `json:"url"`
	Target   string `json:"target"` // "_self" or "_blank"
	Order    int    `json:"sort_order"`
}

// PluginInfo describes a built-in modular Alates plugin and its activation state.
type PluginInfo struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Author      string `json:"author"`
	Description string `json:"description"`
	Active      bool   `json:"active"`
}

// ThemeInfo describes an available visual theme.
type ThemeInfo struct {
	Slug          string   `json:"slug"`
	Name          string   `json:"name"`
	Category      string   `json:"category"` // Starter, Conference, News & Magazine, Corporate, Education, Business
	InspiredBy    string   `json:"inspired_by"`
	IdealFor      string   `json:"ideal_for"`
	Description   string   `json:"description"`
	Features      []string `json:"features"`
	ColorSwatches []string `json:"color_swatches"`
	SectionsCount int      `json:"sections_count"`
	PreviewBg     string   `json:"preview_bg"`
	Accent        string   `json:"accent"`
	PrimaryColor  string   `json:"primary_color"`
	IsPremium     bool     `json:"is_premium"`
	DemoAvailable bool     `json:"demo_available"`
	Active        bool     `json:"active"`
}

// SEOSettings holds global SEO plugin settings (similar to Yoast / RankMath).
type SEOSettings struct {
	DefaultDescription string `json:"default_description"`
	DefaultOGImage     string `json:"default_og_image"`
	TwitterHandle      string `json:"twitter_handle"`
	GoogleVerification string `json:"google_verification"`
	CanonicalBaseURL   string `json:"canonical_base_url"`
	EnableSchemaOrg    bool   `json:"enable_schema_org"`
	NoIndexDrafts      bool   `json:"no_index_drafts"`
}

// SiteSettings represents WordPress-like General, Reading, and Appearance Customizer settings.
type SiteSettings struct {
	SiteTitle       string `json:"site_title"`
	SiteTagline     string `json:"site_tagline"`
	ActiveTheme     string `json:"active_theme"`     // minimalist, editorial, modern_saas
	PrimaryColor    string `json:"primary_color"`    // e.g. #2563eb
	AccentColor     string `json:"accent_color"`     // e.g. #0f172a
	FontFamily      string `json:"font_family"`      // system, serif, inter
	LogoURL         string `json:"logo_url"`
	HomepageMode    string `json:"homepage_mode"`    // "page" or "posts"
	PostsPerPage    int    `json:"posts_per_page"`
	FooterText        string `json:"footer_text"`
	CustomCSS         string `json:"custom_css"`
	ShowReadingTime   bool   `json:"show_reading_time"`
	ShowSidebar       bool   `json:"show_sidebar"`
	TelemetryDisabled bool   `json:"telemetry_disabled"`
}

// TelemetryPing captures non-identifying runtime usage metrics for community statistics.
type TelemetryPing struct {
	InstanceID  string `json:"instance_id"`
	Version     string `json:"version"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	ActiveTheme string `json:"active_theme"`
	PostsCount  int    `json:"posts_count"`
	PagesCount  int    `json:"pages_count"`
}

// TelemetryBucket holds an aggregated label + count pair.
type TelemetryBucket struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// TelemetryStats summarizes ecosystem adoption reported by active Alates installations.
type TelemetryStats struct {
	TotalInstallations int               `json:"total_installations"`
	Active30Days       int               `json:"active_30d"`
	Active24Hours      int               `json:"active_24h"`
	TotalPosts         int               `json:"total_posts"`
	TotalPages         int               `json:"total_pages"`
	ByTheme            []TelemetryBucket `json:"by_theme"`
	ByOS               []TelemetryBucket `json:"by_os"`
}

// Widget represents a configurable sidebar or ad-slot widget (WordPress Appearance -> Widgets).
type Widget struct {
	ID     int64          `json:"id"`
	Area   string         `json:"area"`   // "sidebar", "header_ad", "post_bottom_ad"
	Type   string         `json:"type"`   // "ad_banner", "sidebar_menu", "recent_posts", "categories", "text_html"
	Title  string         `json:"title"`
	Props  map[string]any `json:"props"`
	Order  int            `json:"sort_order"`
	Active bool           `json:"active"`
}

// ContactSubmission stores submissions from the drag-and-drop Contact Form block.
type ContactSubmission struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	PageSlug  string    `json:"page_slug"`
	CreatedAt time.Time `json:"created_at"`
}
