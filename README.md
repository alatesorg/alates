# Alates CMS — Collaborative Content Ecosystem
**One Colony. Infinite Possibilities.**

**Alates** adalah CMS open-source (Lisensi MIT) yang dibangun sepenuhnya dengan **Go** dan dikompilasi menjadi **satu binary mandiri** lengkap dengan SQLite bawaan, **Alates Sayap Visual Builder + TinyMCE 6**, **SEO Pro**, **Widgets & Ad Slots**, dan **5 Tema Industri Unggulan**.

Website resmi & live showcase: **https://alates.org**

## Fitur Utama
- **5-Minute Setup Wizard (`/install`)**: Pengaturan awal instan (akun admin, judul situs, logo, dan konten starter otomatis).
- **Alates Sayap Visual Builder + TinyMCE**:
  - Editor drag-and-drop bergaya Elementor dengan tab **Content / Style / Advanced**, **Navigator Layer Tree**, **Undo/Redo**, **Templates Library**, dan preview **Desktop / Tablet / Mobile**.
  - Toolbar **TinyMCE 6 self-hosted** langsung tampil penuh di setiap blok teks tanpa tersembunyi.
- **5 Tema Industri Premium + 3 Starter Themes**:
  - **Conseil BizPro** (*Business & Consulting*)
  - **Eventix Summit Pro** (*Conference & Event*)
  - **WartaPress Magazine** (*News & Editorial*)
  - **Korpora Enterprise** (*Corporate Profile*)
  - **Akademika Edu Pro** (*Education & University*)
  - Dilengkapi **Live Demo Preview** sebelum aktivasi dan import demo lengkap 1 klik.
- **Widgets, Ad Slots & Sidebar Menu**: Slot iklan header `728x90`, sidebar `300x250`, bawah artikel, kode AdSense, menu navigasi sidebar/header/footer.
- **Alates SEO Pro**: Preview Google SERP real-time, Schema.org JSON-LD, Open Graph, focus keyword checklist, serta `/sitemap.xml` dan `/robots.txt` otomatis.
- **Headless REST API**: Endpoint JSON publik `/api/v1/site`, `/api/v1/posts`, `/api/v1/pages`.

## Instalasi Cepat dari GitHub

### Opsi 1: One-Line Installer (Linux / macOS)
```bash
curl -fsSL https://raw.githubusercontent.com/triandi30/alates/main/install.sh | bash
```

### Opsi 2: Clone & Build dari Source (Go 1.22+)
```bash
git clone https://github.com/triandi30/alates.git
cd alates
CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/alates ./cmd/alates
./bin/alates
```

Buka di browser:
- **Setup Awal:** `http://localhost:8080/install`
- **Admin Dashboard:** `http://localhost:8080/al-admin`
- **Website Publik:** `http://localhost:8080/`

## Konfigurasi (Flags / Environment Variables)
| Flag | Env Variable | Default |
|---|---|---|
| `-addr` | `ALATES_ADDR` | `:8080` |
| `-db` | `ALATES_DB` | `./data/alates.db` |
| `-uploads` | `ALATES_UPLOADS` | `./data/uploads` |
| `-secret` | `ALATES_SECRET` | Auto-generated in DB |

## Lisensi
MIT License — lihat [LICENSE](./LICENSE).
