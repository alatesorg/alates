<p align="center">
  <img src="./site/assets/alates-logo.png" alt="Alates CMS Logo" width="130" />
</p>

<h1 align="center">Alates CMS</h1>
<p align="center">
  <strong>Collaborative Content Ecosystem — One Colony. Infinite Possibilities.</strong>
</p>

<p align="center">
  <a href="https://github.com/alatesorg/alates/releases/latest"><img src="https://img.shields.io/github/v/release/alatesorg/alates?color=3858e9" alt="Latest Release"></a>
  <a href="https://github.com/alatesorg/alates/releases"><img src="https://img.shields.io/github/downloads/alatesorg/alates/total?color=e86c1a" alt="Total Downloads"></a>
  <a href="https://github.com/alatesorg/alates/stargazers"><img src="https://img.shields.io/github/stars/alatesorg/alates?color=0f2421" alt="GitHub Stars"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white" alt="Go Version"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-green.svg" alt="License MIT"></a>
  <a href="https://alates.org/#stats"><img src="https://img.shields.io/endpoint?url=https://alates.org/api/telemetry/badge" alt="Active Installations"></a>
</p>

**Alates** is an open-source, self-contained content management system written in **Go** and compiled into a **single executable binary**. It includes an embedded SQLite database, the **Alates Sayap** drag-and-drop visual page builder with **self-hosted TinyMCE 6**, **Radar SEO**, configurable **Ad Slots & Sidebar Widgets**, **12 free native plugins**, and **8 flagship themes** with live demos before activation.

<p align="center">
  <img src="./site/assets/demos/hero-conseil.jpg" alt="Alates Conseil BizPro Showcase" width="760" />
</p>

Official website & live showcase: **[alates.org](https://alates.org)** &middot; Source & releases: **[github.com/alatesorg/alates](https://github.com/alatesorg/alates)**

---

## Key Features

- **5-Minute Setup Wizard (`/install`)**: Guided first-run setup for administrator account creation, site title, branding, and optional starter content.
- **Alates Sayap Visual Page Builder + TinyMCE 6**:
  - Elementor-style drag-and-drop block workspace with **Content / Style / Advanced** tabs, **Navigator Layer Tree**, **Undo/Redo**, **Templates Library**, and live **Desktop / Tablet / Mobile** viewport switching.
  - Bundled self-hosted **TinyMCE 6** rich editor with full multi-row wrapped toolbars exposed directly without collapsed menus.
- **5 Industry Themes + 3 Starter Themes**:
  - **Conseil BizPro** (*Business & Consulting*)
  - **Eventix Summit Pro** (*Conferences & Summits*)
  - **WartaPress Magazine** (*Editorial Broadsheet & News Portal*)
  - **Korpora Enterprise** (*Enterprise & Financial Institutions*)
  - **Akademika Edu Pro** (*Universities & Research Institutes*)
  - **Starter Suite**: *Modern SaaS*, *Minimalist Studio*, and *Editorial Press* — all previewable via **Live Demo** before activation and supporting one-click demo layout import.
- **Monetization Widgets, Ad Slots & Sidebar Menus**: Manage `728x90` header leaderboards, `300x250` sidebar ad promos, post-bottom banners, custom AdSense/HTML snippets, sidebar navigation menus, categories, and recent article feeds.
- **Alates SEO Pro**: Real-time Google SERP snippet preview, Schema.org JSON-LD output, Open Graph metadata, focus keyword scoring, plus automatic `/sitemap.xml` and `/robots.txt`.
- **Headless REST API**: Public JSON endpoints at `/api/v1/site`, `/api/v1/posts`, and `/api/v1/pages`.
- **Usage Statistics & Privacy-First Telemetry**: Built-in anonymous installation counter and theme/OS adoption analytics with full opt-out support.

---

## 12 Free Native Plugins

All plugins ship compiled into Alates under the MIT license—no paid upgrades or third-party dependencies required:

| Slug | Plugin | Capability | Default |
| :--- | :--- | :--- | :--- |
| `claude-ai` | **Claude Studio AI** | AI site & Sayap page design via Anthropic API or Claude.ai chat | Active |
| `sayap` | **Sayap Visual Builder** | Drag-and-drop canvas, columns, cards, forms & TinyMCE 6 | Active |
| `seo-sitemap` | **Radar SEO & Sitemaps** | Meta tags, OpenGraph, Schema.org JSON-LD, `/sitemap.xml` | Active |
| `rss-feed` | **Beacon RSS 2.0** | Standards-compliant XML feeds at `/feed` & `/rss.xml` | Active |
| `social-share` | **SpreadBar Social** | Privacy-first X, LinkedIn, WhatsApp & copy-link sharing | Active |
| `table-of-contents` | **Compass Outline** | Automatic H2 & H3 jump-link navigation anchors | Active |
| `code-highlight` | **PrismSlate Code** | Offline dark-mode styling for `<pre>` & `<code>` blocks | Active |
| `contact-form` | **Relay Forms & Inbox** | Embeddable contact form block & SQLite lead inbox | Active |
| `reading-time` | **Tempo Read Meter** | Automatic estimated reading duration badge | Active |
| `custom-css` | **Palette Custom CSS** | Safe live stylesheet overrides from Site Settings | Active |
| `security-headers` | **ShieldGuard Headers** | HTTP `nosniff`, `SAMEORIGIN` & `Referrer-Policy` middleware | Active |
| `maintenance-mode` | **Shutter 503 Mode** | Guest HTTP 503 maintenance curtain with admin bypass | Off (toggleable) |

## Quick Start

### Option 1: One-Line Installer (Downloads Pre-Built Binary Automatically)

```bash
curl -fsSL https://raw.githubusercontent.com/alatesorg/alates/main/install.sh | bash
cd alates && ./bin/alates
```

### Option 2: Direct Pre-Built Binary Downloads (`v1.0.0`)

Download the standalone binary for your server directly from **[GitHub Releases](https://github.com/alatesorg/alates/releases/latest)**:

| Platform | Binary Asset |
|---|---|
| Linux x86_64 | `alates-linux-amd64` |
| Linux ARM64 | `alates-linux-arm64` |
| macOS Apple Silicon | `alates-darwin-arm64` |
| macOS Intel | `alates-darwin-amd64` |
| Windows x86_64 | `alates-windows-amd64.exe` |

### Option 3: Build From Source (Go 1.22+)

```bash
git clone https://github.com/alatesorg/alates.git
cd alates
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/alates ./cmd/alates
./bin/alates
```

### Option 4: Docker

```bash
docker build -t alates-cms .
docker run -d -p 8080:8080 -v alates_data:/data alates-cms
```

Once running, open in your browser:

- **First-Time Setup:** `http://localhost:8080/install`
- **Admin Dashboard:** `http://localhost:8080/al-admin`
- **Public Site:** `http://localhost:8080/`

---

## Usage Statistics & Anonymous Telemetry

To help track ecosystem adoption when Alates is installed and run in production, Alates includes a lightweight, non-identifying usage heartbeat for core version and theme statistics.

### What Is Collected
- Randomly generated anonymous `instance_id` (no site domain, hostname, IP payload, usernames, or content text)
- Alates version (`1.0.0`), server OS/architecture (`runtime.GOOS` / `runtime.GOARCH`), active theme slug, and aggregate post/page counts

### Telemetry Endpoints
- `POST /api/telemetry/ping` — Receives anonymous installation heartbeats
- `GET /api/telemetry/stats` — Returns JSON summary (`total_installations`, `active_30d`, `active_24h`, `by_theme`, `by_os`)
- `GET /api/telemetry/badge` — Returns Shields.io endpoint JSON for live repository badges

Live community metrics are published at **[https://alates.org/#stats](https://alates.org/#stats)**, and GitHub repository traffic/clones/stars are tracked directly under this repository's **Insights → Traffic** tab.

### How to Opt Out
Disable anonymous telemetry at any time via either:
- **Admin Dashboard:** *Settings → General & Reading → Uncheck "Share Anonymous Usage Statistics"*
- **CLI Flag or Environment Variable:**
  ```bash
  ./bin/alates -no-telemetry
  # or
  ALATES_NO_TELEMETRY=true ./bin/alates
  ```

---

## Configuration Reference

| CLI Flag | Environment Variable | Default | Description |
|---|---|---|---|
| `-addr` | `ALATES_ADDR` | `:8080` | HTTP listen address |
| `-db` | `ALATES_DB` | `./data/alates.db` | SQLite database file path |
| `-uploads` | `ALATES_UPLOADS` | `./data/uploads` | Uploaded media directory |
| `-secret` | `ALATES_SECRET` | Auto-generated in DB | Session signing secret |
| `-no-telemetry` | `ALATES_NO_TELEMETRY` | `false` | Disable anonymous usage heartbeat |
| `-telemetry-url` | `ALATES_TELEMETRY_URL` | `https://alates.org/api/telemetry/ping` | Telemetry collector endpoint |

---

## License

Released under the [MIT License](./LICENSE).
