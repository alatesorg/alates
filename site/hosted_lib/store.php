<?php
declare(strict_types=1);

const HOSTED_NATIVE_PLUGINS = [
    'sayap' => ['name' => 'Sayap Visual Builder', 'version' => '2.0.0', 'author' => 'Alates Core', 'description' => 'Visual drag-and-drop website builder with TinyMCE WYSIWYG, Content/Style/Advanced tabs, Navigator, Undo/Redo History, Templates Library & 20+ widgets.', 'default' => true],
    'seo-sitemap' => ['name' => 'Radar SEO & Sitemaps', 'version' => '2.0.0', 'author' => 'Alates Core', 'description' => 'Full technical SEO suite: Meta Tags, OpenGraph, Twitter Cards, Canonical URLs, Schema.org JSON-LD, /robots.txt, and /sitemap.xml.', 'default' => true],
    'reading-time' => ['name' => 'Tempo Read Meter', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Calculates and displays estimated reading time at the top of published blog posts.', 'default' => true],
    'contact-form' => ['name' => 'Relay Forms & Inbox', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Enables the drag-and-drop Contact Form block and inbox storage inside Alates.', 'default' => true],
    'custom-css' => ['name' => 'Palette Custom CSS', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Safely injects your Appearance Customizer CSS rules directly into the active theme.', 'default' => true],
    'social-share' => ['name' => 'SpreadBar Social', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Lightweight X, LinkedIn, WhatsApp, and Copy Link share buttons for articles with zero tracking scripts.', 'default' => true],
    'table-of-contents' => ['name' => 'Compass Outline', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Automatically extracts H2 and H3 headings into an anchored jump-link navigation box for long posts.', 'default' => true],
    'code-highlight' => ['name' => 'PrismSlate Code', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Clean dark-mode styling and monospace formatting for preformatted code snippets without external CDNs.', 'default' => true],
    'rss-feed' => ['name' => 'Beacon RSS 2.0', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Publishes standards-compliant RSS 2.0 XML at /feed and /rss.xml with automatic feed discovery headers.', 'default' => true],
    'security-headers' => ['name' => 'ShieldGuard Headers', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Sends X-Content-Type-Options, X-Frame-Options, Referrer-Policy, and Permissions-Policy headers on every response.', 'default' => true],
    'maintenance-mode' => ['name' => 'Shutter 503 Mode', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Shows an HTTP 503 maintenance screen to public visitors while signed-in administrators continue editing.', 'default' => false],
    'claude-ai' => ['name' => 'Claude Studio AI', 'version' => '1.0.0', 'author' => 'Alates Core', 'description' => 'Connect Anthropic Claude AI (API Key or free Claude.ai JSON Bridge) to generate full Sayap page layouts, copy, and articles from plain-language prompts.', 'default' => true],
];

function ensureCMSSchema(PDO $pdo): void {
    $pdo->exec("
        CREATE TABLE IF NOT EXISTS cms_options (
            subdomain TEXT NOT NULL,
            opt_key TEXT NOT NULL,
            opt_val TEXT NOT NULL DEFAULT '',
            PRIMARY KEY (subdomain, opt_key)
        );
        CREATE TABLE IF NOT EXISTS cms_users (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            subdomain TEXT NOT NULL,
            username TEXT NOT NULL,
            email TEXT NOT NULL,
            display_name TEXT NOT NULL,
            role TEXT NOT NULL DEFAULT 'admin',
            password_hash TEXT NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            UNIQUE(subdomain, username)
        );
        CREATE TABLE IF NOT EXISTS cms_categories (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            subdomain TEXT NOT NULL,
            name TEXT NOT NULL,
            slug TEXT NOT NULL,
            description TEXT NOT NULL DEFAULT '',
            UNIQUE(subdomain, slug)
        );
        CREATE TABLE IF NOT EXISTS cms_contents (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            subdomain TEXT NOT NULL,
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
            UNIQUE(subdomain, slug)
        );
        CREATE TABLE IF NOT EXISTS cms_media (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            subdomain TEXT NOT NULL,
            filename TEXT NOT NULL,
            orig_name TEXT NOT NULL,
            url TEXT NOT NULL,
            mime_type TEXT NOT NULL DEFAULT 'image/jpeg',
            size_bytes INTEGER NOT NULL DEFAULT 0,
            alt_text TEXT NOT NULL DEFAULT '',
            uploaded_by INTEGER NOT NULL DEFAULT 1,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        );
        CREATE TABLE IF NOT EXISTS cms_menus (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            subdomain TEXT NOT NULL,
            location TEXT NOT NULL,
            label TEXT NOT NULL,
            url TEXT NOT NULL,
            target TEXT NOT NULL DEFAULT '_self',
            sort_order INTEGER NOT NULL DEFAULT 0
        );
        CREATE TABLE IF NOT EXISTS cms_widgets (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            subdomain TEXT NOT NULL,
            area TEXT NOT NULL,
            type TEXT NOT NULL,
            title TEXT NOT NULL DEFAULT '',
            props_json TEXT NOT NULL DEFAULT '{}',
            sort_order INTEGER NOT NULL DEFAULT 0,
            active INTEGER NOT NULL DEFAULT 1
        );
    ");
}

function cmsSlugify(string $s): string {
    $s = strtolower(trim($s));
    $s = preg_replace('/[^a-z0-9]+/', '-', $s) ?? '';
    $s = trim($s, '-');
    return $s !== '' ? $s : 'item-' . time();
}

function cmsGetOption(PDO $pdo, string $sub, string $key): ?string {
    $st = $pdo->prepare("SELECT opt_val FROM cms_options WHERE subdomain = ? AND opt_key = ?");
    $st->execute([$sub, $key]);
    $v = $st->fetchColumn();
    return $v === false ? null : (string)$v;
}

function cmsSetOption(PDO $pdo, string $sub, string $key, string $val): void {
    $st = $pdo->prepare("INSERT INTO cms_options (subdomain, opt_key, opt_val) VALUES (?, ?, ?) ON CONFLICT(subdomain, opt_key) DO UPDATE SET opt_val = excluded.opt_val");
    $st->execute([$sub, $key, $val]);
}

function cmsEnsureInitialized(PDO $pdo, array $site): void {
    ensureCMSSchema($pdo);
    $sub = (string)$site['subdomain'];

    // Sync primary owner account into cms_users if empty
    $uChk = $pdo->prepare("SELECT COUNT(*) FROM cms_users WHERE subdomain = ?");
    $uChk->execute([$sub]);
    if ((int)$uChk->fetchColumn() === 0) {
        $pdo->prepare("INSERT INTO cms_users (subdomain, username, email, display_name, role, password_hash) VALUES (?, ?, ?, ?, 'admin', ?)")
            ->execute([$sub, $sub, (string)$site['owner_email'], ucfirst($sub), (string)$site['password_hash']]);
    } else {
        // Keep primary admin email/password synced with sites table updates
        $pdo->prepare("UPDATE cms_users SET email = ?, password_hash = ? WHERE subdomain = ? AND role = 'admin' AND username = ?")
            ->execute([(string)$site['owner_email'], (string)$site['password_hash'], $sub, $sub]);
    }

    // Categories
    $cChk = $pdo->prepare("SELECT COUNT(*) FROM cms_categories WHERE subdomain = ?");
    $cChk->execute([$sub]);
    $defCatId = 0;
    if ((int)$cChk->fetchColumn() === 0) {
        $pdo->prepare("INSERT INTO cms_categories (subdomain, name, slug, description) VALUES (?, 'Announcements', 'announcements', 'Product updates and news')")->execute([$sub]);
        $defCatId = (int)$pdo->lastInsertId();
        $pdo->prepare("INSERT INTO cms_categories (subdomain, name, slug, description) VALUES (?, 'Guides', 'guides', 'Step-by-step tutorials')")->execute([$sub]);
    } else {
        $f = $pdo->prepare("SELECT id FROM cms_categories WHERE subdomain = ? ORDER BY id ASC LIMIT 1");
        $f->execute([$sub]);
        $defCatId = (int)$f->fetchColumn();
    }

    // Options: settings, seo, active_plugins
    if (cmsGetOption($pdo, $sub, 'settings') === null) {
        $themeSlug = (string)($site['theme'] ?? 'bisnis_agency');
        $themes = hostedAvailableThemes($themeSlug);
        $pCol = cleanHexColor((string)($site['primary_color'] ?? ''));
        $aCol = cleanHexColor((string)($site['accent_color'] ?? ''));
        foreach ($themes as $tm) {
            if ($tm['slug'] === $themeSlug) {
                if (!$pCol) $pCol = $tm['primary_color'];
                if (!$aCol) $aCol = $tm['accent'];
                break;
            }
        }
        $settings = [
            'site_title' => (string)$site['site_title'],
            'site_tagline' => (string)($site['tagline'] ?? ''),
            'active_theme' => $themeSlug,
            'primary_color' => $pCol ?: '#2563eb',
            'accent_color' => $aCol ?: '#0f172a',
            'font_family' => 'system',
            'logo_url' => '/static/img/alates-logo.png',
            'homepage_mode' => 'page',
            'posts_per_page' => 9,
            'footer_text' => '© 2026 ' . (string)$site['site_title'] . ' — Hosted Free on Alates',
            'custom_css' => (string)($site['custom_css'] ?? ''),
            'show_reading_time' => true,
            'show_sidebar' => false,
            'telemetry_disabled' => false,
        ];
        cmsSetOption($pdo, $sub, 'settings', json_encode($settings));
    }
    if (cmsGetOption($pdo, $sub, 'seo_settings') === null) {
        cmsSetOption($pdo, $sub, 'seo_settings', json_encode([
            'default_description' => (string)($site['seo_description'] ?: $site['tagline']),
            'default_og_image' => '/static/img/demos/hero-conseil.jpg',
            'twitter_handle' => '',
            'google_verification' => '',
            'canonical_base_url' => 'https://' . $sub . '.alates.org',
            'enable_schema_org' => true,
            'no_index_drafts' => true,
        ]));
    }
    if (cmsGetOption($pdo, $sub, 'active_plugins') === null) {
        $states = [];
        foreach (HOSTED_NATIVE_PLUGINS as $slug => $m) {
            $states[$slug] = (bool)$m['default'];
        }
        $existingRaw = trim((string)($site['active_plugins'] ?? ''));
        if ($existingRaw !== '') {
            $dec = json_decode($existingRaw, true);
            if (is_array($dec)) {
                foreach ($dec as $k => $v) {
                    if (isset(HOSTED_NATIVE_PLUGINS[$k])) $states[$k] = (bool)$v;
                }
            }
        }
        cmsSetOption($pdo, $sub, 'active_plugins', json_encode($states));
    }
    if (trim((string)($site['mcp_token'] ?? '')) === '') {
        $tok = 'alates_tok_' . bin2hex(random_bytes(16));
        $pdo->prepare("UPDATE sites SET mcp_token = ? WHERE subdomain = ?")->execute([$tok, $sub]);
        $site['mcp_token'] = $tok;
    }
    if (cmsGetOption($pdo, $sub, 'mcp_token') === null && !empty($site['mcp_token'])) {
        cmsSetOption($pdo, $sub, 'mcp_token', (string)$site['mcp_token']);
    }
    if (!empty($site['claude_api_key']) && cmsGetOption($pdo, $sub, 'claude_api_key') === null) {
        cmsSetOption($pdo, $sub, 'claude_api_key', (string)$site['claude_api_key']);
    }

    // Menus
    $mChk = $pdo->prepare("SELECT COUNT(*) FROM cms_menus WHERE subdomain = ?");
    $mChk->execute([$sub]);
    if ((int)$mChk->fetchColumn() === 0) {
        $mIns = $pdo->prepare("INSERT INTO cms_menus (subdomain, location, label, url, target, sort_order) VALUES (?, ?, ?, ?, '_self', ?)");
        $mIns->execute([$sub, 'header', 'Home', '/', 1]);
        $mIns->execute([$sub, 'header', 'Blog', '/blog', 2]);
        $mIns->execute([$sub, 'header', 'About', '/about', 3]);
        $mIns->execute([$sub, 'sidebar', 'Home', '/', 1]);
        $mIns->execute([$sub, 'sidebar', 'All Articles', '/blog', 2]);
        $mIns->execute([$sub, 'footer', 'Home', '/', 1]);
        $mIns->execute([$sub, 'footer', 'Blog', '/blog', 2]);
        $mIns->execute([$sub, 'footer', 'Admin', '/admin', 3]);
    }

    // Starter Widgets
    $wChk = $pdo->prepare("SELECT COUNT(*) FROM cms_widgets WHERE subdomain = ?");
    $wChk->execute([$sub]);
    if ((int)$wChk->fetchColumn() === 0) {
        $wIns = $pdo->prepare("INSERT INTO cms_widgets (subdomain, area, type, title, props_json, sort_order, active) VALUES (?, ?, ?, ?, ?, ?, 1)");
        $wIns->execute([$sub, 'sidebar', 'sidebar_menu', 'Quick Navigation', json_encode(['menu_location' => 'sidebar']), 1]);
        $wIns->execute([$sub, 'sidebar', 'categories', 'Categories', '{}', 2]);
    }

    // Migrate initial homepage & posts from sites/site_posts if cms_contents is empty
    $cntChk = $pdo->prepare("SELECT COUNT(*) FROM cms_contents WHERE subdomain = ?");
    $cntChk->execute([$sub]);
    if ((int)$cntChk->fetchColumn() === 0) {
        $adminRow = $pdo->prepare("SELECT id FROM cms_users WHERE subdomain = ? ORDER BY id ASC LIMIT 1");
        $adminRow->execute([$sub]);
        $authorId = (int)$adminRow->fetchColumn() ?: 1;

        $tMeta = THEMES[$site['theme']] ?? THEMES['bisnis_agency'];
        $homeBlocks = [
            [
                'id' => 'blk_hero_1',
                'type' => 'hero',
                'props' => [
                    'badge' => (string)($site['hero_badge'] ?: 'HOSTED ON ALATES'),
                    'title' => (string)($site['hero_title'] ?: $site['site_title']),
                    'subtitle' => (string)($site['hero_subtitle'] ?: $site['tagline']),
                    'buttonText' => (string)($site['cta_text'] ?: 'Explore Blog'),
                    'buttonUrl' => '#contact',
                    'secText' => 'View Articles',
                    'secUrl' => '/blog',
                    'sideImage' => str_replace('/assets/demos/', '/static/img/demos/', (string)$tMeta['hero_img']),
                    'bgColor' => cleanHexColor((string)($site['accent_color'] ?? '')) ?: $tMeta['bg'],
                    'textColor' => '#ffffff',
                    'align' => 'left',
                ],
            ],
        ];
        if (trim((string)($site['sections_html'] ?? '')) !== '') {
            $homeBlocks[] = ['id' => 'blk_sec_1', 'type' => 'html', 'props' => ['html' => (string)$site['sections_html']]];
        } else {
            $homeBlocks[] = [
                'id' => 'blk_cards_1',
                'type' => 'cards',
                'props' => [
                    'heading' => 'Why ' . (string)$site['site_title'],
                    'items' => [
                        ['icon' => 'zap', 'title' => 'Visual Page Builder', 'desc' => 'Customize sections visually using Sayap Drag & Drop + TinyMCE 6.'],
                        ['icon' => 'layers', 'title' => '12 Native Free Plugins', 'desc' => 'Claude Studio AI, Radar SEO, Beacon RSS, Relay Forms & ShieldGuard included.'],
                        ['icon' => 'globe', 'title' => 'Automatic HTTPS SSL', 'desc' => 'Published live on your dedicated ' . $sub . '.alates.org domain.'],
                    ],
                ],
            ];
        }
        $homeBlocks[] = ['id' => 'blk_about_1', 'type' => 'paragraph', 'props' => ['html' => (string)($site['about_html'] ?: '<p>Welcome to <strong>' . htmlspecialchars((string)$site['site_title']) . '</strong>.</p>'), 'align' => 'left']];
        $homeBlocks[] = ['id' => 'blk_feed_1', 'type' => 'posts_feed', 'props' => ['heading' => 'Latest Publications', 'limit' => 3]];
        $homeBlocks[] = ['id' => 'blk_contact_1', 'type' => 'contact_form', 'props' => ['heading' => 'Get in Touch', 'subheading' => 'Send a direct inquiry to our inbox.', 'buttonText' => 'Send Message']];

        cmsSaveContent($pdo, $sub, [
            'type' => 'page',
            'status' => 'published',
            'title' => 'Home',
            'slug' => 'home',
            'excerpt' => (string)$site['tagline'],
            'blocks' => $homeBlocks,
            'author_id' => $authorId,
            'is_homepage' => true,
            'seo_title' => (string)$site['site_title'] . ' — Home',
            'seo_description' => (string)($site['seo_description'] ?: $site['tagline']),
        ]);

        cmsSaveContent($pdo, $sub, [
            'type' => 'page',
            'status' => 'published',
            'title' => 'About',
            'slug' => 'about',
            'excerpt' => 'About ' . (string)$site['site_title'],
            'blocks' => [
                ['id' => 'ab_h1', 'type' => 'heading', 'props' => ['text' => 'About ' . (string)$site['site_title'], 'level' => 'h1', 'align' => 'left']],
                ['id' => 'ab_p1', 'type' => 'paragraph', 'props' => ['html' => (string)($site['about_html'] ?: '<p>Edit this About page visually with Sayap Page Builder.</p>'), 'align' => 'left']],
            ],
            'author_id' => $authorId,
        ]);

        $sp = $pdo->prepare("SELECT * FROM site_posts WHERE subdomain = ? ORDER BY id ASC");
        $sp->execute([$sub]);
        foreach ($sp->fetchAll(PDO::FETCH_ASSOC) as $idx => $p) {
            cmsSaveContent($pdo, $sub, [
                'type' => 'post',
                'status' => 'published',
                'title' => (string)$p['title'],
                'slug' => cmsSlugify((string)$p['title']) . ($idx > 0 ? '-' . ($idx + 1) : ''),
                'excerpt' => (string)$p['excerpt'],
                'blocks' => [
                    ['id' => 'p_blk_' . $idx, 'type' => 'paragraph', 'props' => ['html' => (string)$p['content_html'], 'align' => 'left']],
                ],
                'category_id' => $defCatId,
                'author_id' => $authorId,
            ]);
        }
    }
}

function cmsGetSettings(PDO $pdo, string $sub): array {
    $raw = cmsGetOption($pdo, $sub, 'settings');
    $s = $raw ? (json_decode($raw, true) ?: []) : [];
    return array_merge([
        'site_title' => ucfirst($sub),
        'site_tagline' => '',
        'active_theme' => 'bisnis_agency',
        'primary_color' => '#2563eb',
        'accent_color' => '#0f172a',
        'font_family' => 'system',
        'logo_url' => '/static/img/alates-logo.png',
        'homepage_mode' => 'page',
        'posts_per_page' => 9,
        'footer_text' => '© 2026 ' . ucfirst($sub),
        'custom_css' => '',
        'show_reading_time' => true,
        'show_sidebar' => false,
        'telemetry_disabled' => false,
    ], $s);
}

function cmsSaveSettings(PDO $pdo, string $sub, array $settings): void {
    cmsSetOption($pdo, $sub, 'settings', json_encode($settings));
    $pdo->prepare("UPDATE sites SET site_title=?, tagline=?, theme=?, primary_color=?, accent_color=?, custom_css=?, updated_at=CURRENT_TIMESTAMP WHERE subdomain=?")
        ->execute([
            (string)($settings['site_title'] ?? ''),
            (string)($settings['site_tagline'] ?? ''),
            (string)($settings['active_theme'] ?? 'bisnis_agency'),
            (string)($settings['primary_color'] ?? ''),
            (string)($settings['accent_color'] ?? ''),
            (string)($settings['custom_css'] ?? ''),
            $sub,
        ]);
}

function cmsGetSEOSettings(PDO $pdo, string $sub): array {
    $raw = cmsGetOption($pdo, $sub, 'seo_settings');
    $s = $raw ? (json_decode($raw, true) ?: []) : [];
    return array_merge([
        'default_description' => '',
        'default_og_image' => '',
        'twitter_handle' => '',
        'google_verification' => '',
        'canonical_base_url' => 'https://' . $sub . '.alates.org',
        'enable_schema_org' => true,
        'no_index_drafts' => true,
    ], $s);
}

function cmsSaveSEOSettings(PDO $pdo, string $sub, array $seo): void {
    cmsSetOption($pdo, $sub, 'seo_settings', json_encode($seo));
    $pdo->prepare("UPDATE sites SET seo_description=?, updated_at=CURRENT_TIMESTAMP WHERE subdomain=?")
        ->execute([(string)($seo['default_description'] ?? ''), $sub]);
}

function cmsGetActivePlugins(PDO $pdo, string $sub): array {
    $res = [];
    foreach (HOSTED_NATIVE_PLUGINS as $slug => $meta) {
        $res[$slug] = (bool)$meta['default'];
    }
    $raw = cmsGetOption($pdo, $sub, 'active_plugins');
    if ($raw) {
        $dec = json_decode($raw, true);
        if (is_array($dec)) {
            foreach ($dec as $k => $v) {
                $res[(string)$k] = (bool)$v;
            }
        }
    }
    return $res;
}

function cmsListPlugins(PDO $pdo, string $sub): array {
    $states = cmsGetActivePlugins($pdo, $sub);
    $out = [];
    foreach (HOSTED_NATIVE_PLUGINS as $slug => $meta) {
        $out[] = [
            'slug' => $slug,
            'name' => $meta['name'],
            'version' => $meta['version'],
            'author' => $meta['author'],
            'description' => $meta['description'],
            'active' => !empty($states[$slug]),
        ];
    }
    return $out;
}

function cmsSaveActivePlugins(PDO $pdo, string $sub, array $states): void {
    $j = json_encode($states);
    cmsSetOption($pdo, $sub, 'active_plugins', $j);
    $pdo->prepare("UPDATE sites SET active_plugins=?, updated_at=CURRENT_TIMESTAMP WHERE subdomain=?")->execute([$j, $sub]);
}

function cmsFormatContentRow(?array $row): ?array {
    if (!$row) return null;
    $blocks = json_decode((string)($row['blocks_json'] ?? '[]'), true);
    if (!is_array($blocks)) $blocks = [];
    return [
        'id' => (int)$row['id'],
        'type' => (string)$row['type'],
        'status' => (string)$row['status'],
        'title' => (string)$row['title'],
        'slug' => (string)$row['slug'],
        'excerpt' => (string)$row['excerpt'],
        'blocks_json' => (string)$row['blocks_json'],
        'blocks' => $blocks,
        'featured_image' => (string)$row['featured_image'],
        'category_id' => (int)$row['category_id'],
        'category_name' => (string)($row['category_name'] ?? ''),
        'category_slug' => (string)($row['category_slug'] ?? ''),
        'author_id' => (int)$row['author_id'],
        'author_name' => (string)($row['author_name'] ?? ''),
        'seo_title' => (string)$row['seo_title'],
        'seo_description' => (string)$row['seo_description'],
        'is_homepage' => ((int)$row['is_homepage']) === 1,
        'created_at' => gmdate('c', strtotime((string)$row['created_at']) ?: time()),
        'updated_at' => gmdate('c', strtotime((string)$row['updated_at']) ?: time()),
    ];
}

function cmsListContents(PDO $pdo, string $sub, string $type = '', string $status = '', string $catSlug = '', int $limit = 0): array {
    $sql = "SELECT c.*, COALESCE(cat.name,'') AS category_name, COALESCE(cat.slug,'') AS category_slug, COALESCE(u.display_name,'') AS author_name
            FROM cms_contents c
            LEFT JOIN cms_categories cat ON cat.id = c.category_id AND cat.subdomain = c.subdomain
            LEFT JOIN cms_users u ON u.id = c.author_id AND u.subdomain = c.subdomain
            WHERE c.subdomain = ?";
    $args = [$sub];
    if ($type !== '') { $sql .= " AND c.type = ?"; $args[] = $type; }
    if ($status !== '') { $sql .= " AND c.status = ?"; $args[] = $status; }
    if ($catSlug !== '') { $sql .= " AND cat.slug = ?"; $args[] = $catSlug; }
    $sql .= " ORDER BY c.is_homepage DESC, c.id DESC";
    if ($limit > 0) { $sql .= " LIMIT " . (int)$limit; }
    $st = $pdo->prepare($sql);
    $st->execute($args);
    $out = [];
    foreach ($st->fetchAll(PDO::FETCH_ASSOC) as $r) {
        $out[] = cmsFormatContentRow($r);
    }
    return $out;
}

function cmsGetContentByID(PDO $pdo, string $sub, int $id): ?array {
    $st = $pdo->prepare("SELECT c.*, COALESCE(cat.name,'') AS category_name, COALESCE(cat.slug,'') AS category_slug, COALESCE(u.display_name,'') AS author_name FROM cms_contents c LEFT JOIN cms_categories cat ON cat.id=c.category_id AND cat.subdomain=c.subdomain LEFT JOIN cms_users u ON u.id=c.author_id AND u.subdomain=c.subdomain WHERE c.subdomain=? AND c.id=?");
    $st->execute([$sub, $id]);
    $r = $st->fetch(PDO::FETCH_ASSOC);
    return cmsFormatContentRow($r ?: null);
}

function cmsGetContentBySlug(PDO $pdo, string $sub, string $slug, string $type = ''): ?array {
    $sql = "SELECT c.*, COALESCE(cat.name,'') AS category_name, COALESCE(cat.slug,'') AS category_slug, COALESCE(u.display_name,'') AS author_name FROM cms_contents c LEFT JOIN cms_categories cat ON cat.id=c.category_id AND cat.subdomain=c.subdomain LEFT JOIN cms_users u ON u.id=c.author_id AND u.subdomain=c.subdomain WHERE c.subdomain=? AND c.slug=?";
    $args = [$sub, $slug];
    if ($type !== '') { $sql .= " AND c.type=?"; $args[] = $type; }
    $st = $pdo->prepare($sql . " LIMIT 1");
    $st->execute($args);
    $r = $st->fetch(PDO::FETCH_ASSOC);
    return cmsFormatContentRow($r ?: null);
}

function cmsGetHomepage(PDO $pdo, string $sub): ?array {
    $st = $pdo->prepare("SELECT c.*, COALESCE(cat.name,'') AS category_name, COALESCE(cat.slug,'') AS category_slug, COALESCE(u.display_name,'') AS author_name FROM cms_contents c LEFT JOIN cms_categories cat ON cat.id=c.category_id AND cat.subdomain=c.subdomain LEFT JOIN cms_users u ON u.id=c.author_id AND u.subdomain=c.subdomain WHERE c.subdomain=? AND c.type='page' AND c.is_homepage=1 LIMIT 1");
    $st->execute([$sub]);
    $r = $st->fetch(PDO::FETCH_ASSOC);
    return cmsFormatContentRow($r ?: null);
}

function cmsSaveContent(PDO $pdo, string $sub, array $item): array {
    $id = (int)($item['id'] ?? 0);
    $type = ($item['type'] ?? 'post') === 'page' ? 'page' : 'post';
    $status = ($item['status'] ?? 'draft') === 'published' ? 'published' : 'draft';
    $title = trim((string)($item['title'] ?? '')) ?: 'Untitled';
    $slug = cmsSlugify(trim((string)($item['slug'] ?? '')) ?: $title);

    $blocks = $item['blocks'] ?? null;
    $blocksJSON = (string)($item['blocks_json'] ?? '');
    if (is_array($blocks)) {
        $blocksJSON = json_encode($blocks);
    } elseif ($blocksJSON === '') {
        $blocksJSON = '[]';
    }

    $catId = (int)($item['category_id'] ?? 0);
    if ($catId <= 0) {
        $f = $pdo->prepare("SELECT id FROM cms_categories WHERE subdomain = ? ORDER BY id ASC LIMIT 1");
        $f->execute([$sub]);
        $catId = (int)$f->fetchColumn() ?: 1;
    }
    $authorId = (int)($item['author_id'] ?? 1);
    $isHome = !empty($item['is_homepage']) ? 1 : 0;
    if ($isHome) {
        $pdo->prepare("UPDATE cms_contents SET is_homepage = 0 WHERE subdomain = ?")->execute([$sub]);
    }

    // Ensure unique slug on insert/change
    $chk = $pdo->prepare("SELECT id FROM cms_contents WHERE subdomain = ? AND slug = ? AND id != ?");
    $chk->execute([$sub, $slug, $id]);
    if ($chk->fetchColumn()) {
        $slug .= '-' . substr(bin2hex(random_bytes(3)), 0, 5);
    }

    if ($id > 0) {
        $pdo->prepare("UPDATE cms_contents SET type=?, status=?, title=?, slug=?, excerpt=?, blocks_json=?, featured_image=?, category_id=?, seo_title=?, seo_description=?, is_homepage=?, updated_at=CURRENT_TIMESTAMP WHERE subdomain=? AND id=?")
            ->execute([$type, $status, $title, $slug, (string)($item['excerpt'] ?? ''), $blocksJSON, (string)($item['featured_image'] ?? ''), $catId, (string)($item['seo_title'] ?? ''), (string)($item['seo_description'] ?? ''), $isHome, $sub, $id]);
    } else {
        $pdo->prepare("INSERT INTO cms_contents (subdomain, type, status, title, slug, excerpt, blocks_json, featured_image, category_id, author_id, seo_title, seo_description, is_homepage) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)")
            ->execute([$sub, $type, $status, $title, $slug, (string)($item['excerpt'] ?? ''), $blocksJSON, (string)($item['featured_image'] ?? ''), $catId, $authorId, (string)($item['seo_title'] ?? ''), (string)($item['seo_description'] ?? ''), $isHome]);
        $id = (int)$pdo->lastInsertId();
    }
    return cmsGetContentByID($pdo, $sub, $id) ?? [];
}

function cmsListCategories(PDO $pdo, string $sub): array {
    $st = $pdo->prepare("SELECT c.*, (SELECT COUNT(*) FROM cms_contents x WHERE x.subdomain=c.subdomain AND x.category_id=c.id AND x.type='post') AS post_count FROM cms_categories c WHERE c.subdomain=? ORDER BY c.id ASC");
    $st->execute([$sub]);
    $out = [];
    foreach ($st->fetchAll(PDO::FETCH_ASSOC) as $r) {
        $out[] = [
            'id' => (int)$r['id'],
            'name' => (string)$r['name'],
            'slug' => (string)$r['slug'],
            'description' => (string)$r['description'],
            'post_count' => (int)$r['post_count'],
        ];
    }
    return $out;
}

function cmsListMenu(PDO $pdo, string $sub, string $loc): array {
    $st = $pdo->prepare("SELECT * FROM cms_menus WHERE subdomain=? AND location=? ORDER BY sort_order ASC, id ASC");
    $st->execute([$sub, $loc]);
    $out = [];
    foreach ($st->fetchAll(PDO::FETCH_ASSOC) as $r) {
        $out[] = [
            'id' => (int)$r['id'],
            'location' => (string)$r['location'],
            'label' => (string)$r['label'],
            'url' => (string)$r['url'],
            'target' => (string)$r['target'],
            'sort_order' => (int)$r['sort_order'],
        ];
    }
    return $out;
}

function cmsListWidgets(PDO $pdo, string $sub, string $area, bool $activeOnly = false): array {
    $sql = "SELECT * FROM cms_widgets WHERE subdomain=? AND area=?";
    if ($activeOnly) $sql .= " AND active=1";
    $sql .= " ORDER BY sort_order ASC, id ASC";
    $st = $pdo->prepare($sql);
    $st->execute([$sub, $area]);
    $out = [];
    foreach ($st->fetchAll(PDO::FETCH_ASSOC) as $r) {
        $props = json_decode((string)$r['props_json'], true);
        if (!is_array($props)) $props = new stdClass();
        $out[] = [
            'id' => (int)$r['id'],
            'area' => (string)$r['area'],
            'type' => (string)$r['type'],
            'title' => (string)$r['title'],
            'props' => $props,
            'sort_order' => (int)$r['sort_order'],
            'active' => ((int)$r['active']) === 1,
        ];
    }
    return $out;
}

function cmsGetStats(PDO $pdo, string $sub): array {
    $cnt = function (string $sql, array $args) use ($pdo): int {
        $s = $pdo->prepare($sql);
        $s->execute($args);
        return (int)$s->fetchColumn();
    };
    return [
        'posts_count' => $cnt("SELECT COUNT(*) FROM cms_contents WHERE subdomain=? AND type='post'", [$sub]),
        'pages_count' => $cnt("SELECT COUNT(*) FROM cms_contents WHERE subdomain=? AND type='page'", [$sub]),
        'media_count' => $cnt("SELECT COUNT(*) FROM cms_media WHERE subdomain=?", [$sub]),
        'users_count' => $cnt("SELECT COUNT(*) FROM cms_users WHERE subdomain=?", [$sub]),
        'categories_count' => $cnt("SELECT COUNT(*) FROM cms_categories WHERE subdomain=?", [$sub]),
        'submissions_count' => $cnt("SELECT COUNT(*) FROM site_messages WHERE subdomain=?", [$sub]),
    ];
}
