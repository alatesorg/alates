# Alates CMS — Collaborative Content Ecosystem

**One Colony. Infinite Possibilities.**

[![License: MIT](https://img.shields.io/badge/License-MIT-ea580c.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![GitHub Stars](https://img.shields.io/github/stars/triandi30/alates?style=flat&color=0f2421)](https://github.com/triandi30/alates/stargazers)
[![GitHub Last Commit](https://img.shields.io/github/last-commit/triandi30/alates?color=0369a1)](https://github.com/triandi30/alates/commits/main)
[![Active Installations](https://img.shields.io/endpoint?url=https://alates.org/api/telemetry/badge)](https://alates.org/#statistik)

**Alates** is an open-source, WordPress-inspired content management system written in **Go** and compiled into a **single self-contained executable binary**. It includes an embedded SQLite database, the **Alates Sayap** drag-and-drop visual page builder with **self-hosted TinyMCE 6**, **SEO Pro**, configurable **Ad Slots & Sidebar Widgets**, and **5 flagship industry themes** with live demos before activation.

Official showcase & live telemetry dashboard: **[alates.org](https://alates.org)**

---

## Key Features

- **5-Minute Setup Wizard (`/install`)**: First-run guided setup for administrator account creation, site title, branding, and optional starter content.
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
- **Monetization Widgets, Ad Slots & Sidebar Menus**: Manage `728x90` header leaderboards, `300x250` sidebar ad promos, post-bottom banners, custom AdSense/HTML snippets, dynamic sidebar menus, categories, and recent post lists.
- **Alates SEO Pro**: Real-time Google SERP snippet preview, Schema.org JSON-LD output, Open Graph metadata, focus keyword scoring, plus automatic `/sitemap.xml` and `/robots.txt`.
- **Headless REST API**: Public JSON endpoints at `/api/v1/site`, `/api/v1/posts`, and `/api/v1/pages`.
- **Usage Statistics & Privacy-First Telemetry**: Built-in anonymous installation counter and theme/OS adoption analytics with full opt-out support.

---

## Quick Start

### Option 1: One-Line Installer (Linux / macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/triandi30/alates/main/install.sh | bash
```

### Option 2: Clone & Build From Source (Go 1.22+)

```bash
git clone https://github.com/triandi30/alates.git
cd alates
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/alates ./cmd/alates
./bin/alates
```

Once running, open in your browser:

- **First-Time Setup:** `http://localhost:8080/install`
- **Admin Dashboard:** `http://localhost:8080/al-admin`
- **Public Site:** `http://localhost:8080/`

---

## Usage Statistics & Anonymous Telemetry

To help track ecosystem adoption when Alates is installed and run in production, Alates includes a lightweight, non-identifying usage heartbeat (similar to WordPress.org core version/theme statistics).

### What Is Collected
- Randomly generated anonymous `instance_id` (no site domain, hostname, IP payload, usernames, or content text)
- Alates version (`1.0.0`), server OS/architecture (`runtime.GOOS` / `runtime.GOARCH`), active theme slug, and aggregate post/page counts

### Telemetry Endpoints
- `POST /api/telemetry/ping` — Receives anonymous installation heartbeats
- `GET /api/telemetry/stats` — Returns JSON summary (`total_installations`, `active_30d`, `active_24h`, `by_theme`, `by_os`)
- `GET /api/telemetry/badge` — Returns Shields.io endpoint JSON for live repository badges

Live community metrics are published at **[https://alates.org/#statistik](https://alates.org/#statistik)**, and GitHub repository traffic/clones/stars are tracked directly under this repository's **Insights → Traffic** tab.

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
