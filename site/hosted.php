<?php
declare(strict_types=1);

$isHttpsReq = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') || (($_SERVER['HTTP_X_FORWARDED_PROTO'] ?? '') === 'https');
$reqHost = strtolower(preg_replace('/:\d+$/', '', $_SERVER['HTTP_HOST'] ?? 'alates.org'));
$sessOpts = [
    'cookie_httponly' => true,
    'cookie_samesite' => 'Lax',
];
if ($reqHost === 'alates.org' || preg_match('/\.alates\.org$/', $reqHost)) {
    $sessOpts['cookie_domain'] = '.alates.org';
}
if ($isHttpsReq) {
    $sessOpts['cookie_secure'] = true;
}
session_start($sessOpts);

$storeDir = __DIR__ . '/telemetry_store';
if (!is_dir($storeDir)) {
    @mkdir($storeDir, 0750, true);
}

$pdo = new PDO('sqlite:' . $storeDir . '/sites.sqlite');
$pdo->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
$pdo->exec("
    CREATE TABLE IF NOT EXISTS sites (
        subdomain TEXT PRIMARY KEY,
        site_title TEXT NOT NULL,
        tagline TEXT NOT NULL DEFAULT '',
        theme TEXT NOT NULL DEFAULT 'bisnis_agency',
        primary_color TEXT NOT NULL DEFAULT '',
        accent_color TEXT NOT NULL DEFAULT '',
        hero_badge TEXT NOT NULL DEFAULT '',
        hero_title TEXT NOT NULL DEFAULT '',
        hero_subtitle TEXT NOT NULL DEFAULT '',
        cta_text TEXT NOT NULL DEFAULT 'Get Started',
        cta_url TEXT NOT NULL DEFAULT '#contact',
        about_html TEXT NOT NULL DEFAULT '',
        sections_html TEXT NOT NULL DEFAULT '',
        claude_api_key TEXT NOT NULL DEFAULT '',
        claude_model TEXT NOT NULL DEFAULT 'claude-sonnet-4-20250514',
        ai_last_prompt TEXT NOT NULL DEFAULT '',
        contact_email TEXT NOT NULL DEFAULT '',
        owner_email TEXT NOT NULL,
        password_hash TEXT NOT NULL,
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
        updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
    );
    CREATE TABLE IF NOT EXISTS site_posts (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        subdomain TEXT NOT NULL,
        title TEXT NOT NULL,
        category TEXT NOT NULL DEFAULT 'Updates',
        excerpt TEXT NOT NULL DEFAULT '',
        content_html TEXT NOT NULL DEFAULT '',
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
    );
");

// Safe schema upgrades for existing hosted SQLite databases
$existingCols = [];
foreach ($pdo->query("PRAGMA table_info(sites)")->fetchAll(PDO::FETCH_ASSOC) as $colInfo) {
    $existingCols[(string)$colInfo['name']] = true;
}
$migrations = [
    'primary_color' => "ALTER TABLE sites ADD COLUMN primary_color TEXT NOT NULL DEFAULT ''",
    'accent_color' => "ALTER TABLE sites ADD COLUMN accent_color TEXT NOT NULL DEFAULT ''",
    'sections_html' => "ALTER TABLE sites ADD COLUMN sections_html TEXT NOT NULL DEFAULT ''",
    'claude_api_key' => "ALTER TABLE sites ADD COLUMN claude_api_key TEXT NOT NULL DEFAULT ''",
    'claude_model' => "ALTER TABLE sites ADD COLUMN claude_model TEXT NOT NULL DEFAULT 'claude-sonnet-4-20250514'",
    'ai_last_prompt' => "ALTER TABLE sites ADD COLUMN ai_last_prompt TEXT NOT NULL DEFAULT ''",
];
foreach ($migrations as $col => $sql) {
    if (!isset($existingCols[$col])) {
        $pdo->exec($sql);
    }
}

// Ensure example showcase site triandi.alates.org exists
$chk = $pdo->prepare("SELECT COUNT(*) FROM sites WHERE subdomain = 'triandi'");
$chk->execute();
if ((int)$chk->fetchColumn() === 0) {
    $seedPass = bin2hex(random_bytes(16));
    $ins = $pdo->prepare("
        INSERT INTO sites (subdomain, site_title, tagline, theme, hero_badge, hero_title, hero_subtitle, cta_text, cta_url, about_html, contact_email, owner_email, password_hash)
        VALUES (:sub, :title, :tag, :theme, :badge, :htitle, :hsub, :cta, :curl, :about, :cemail, :oemail, :phash)
    ");
    $ins->execute([
        ':sub' => 'triandi',
        ':title' => 'Triandi Studio',
        ':tag' => 'Independent Digital Strategy & Software Craft',
        ':theme' => 'bisnis_agency',
        ':badge' => 'HOSTED FREE ON ALATES.ORG  •  TRIANDI.ALATES.ORG',
        ':htitle' => 'Independent Digital Architecture & Product Advisory',
        ':hsub' => 'Built and hosted free on Alates Cloud Subdomains with full HTTPS wildcard SSL, editorial typography, and instant publishing.',
        ':cta' => 'Contact Studio',
        ':curl' => '#contact',
        ':about' => '<p>Welcome to <strong>triandi.alates.org</strong> — an example site created via Alates Free Hosting for creators, builders, and small organizations without external hosting costs.</p><p>You can register your own custom <code>yourname.alates.org</code> site in seconds and switch between any of our 6 flagship themes anytime.</p>',
        ':cemail' => 'hello@alates.org',
        ':oemail' => 'owner@alates.org',
        ':phash' => password_hash($seedPass, PASSWORD_DEFAULT),
    ]);
    $pIns = $pdo->prepare("INSERT INTO site_posts (subdomain, title, category, excerpt, content_html) VALUES (?, ?, ?, ?, ?)");
    $pIns->execute([
        'triandi',
        'Launching My First Website on triandi.alates.org',
        'Journal',
        'How Alates free subdomain hosting lets anyone publish with custom themes and HTTPS in under a minute.',
        '<p>This site runs on Alates free subdomain hosting at <strong>triandi.alates.org</strong> with automatic wildcard TLS.</p>'
    ]);
    $pIns->execute([
        'triandi',
        'Designing Clean Editorial Web Experiences Without Bloat',
        'Craft',
        'Focused typography, structured spacing, and purposeful imagery elevate independent websites.',
        '<p>Good digital craft starts with clarity and speed.</p>'
    ]);
}

const RESERVED_SUBS = [
    'www', 'api', 'mail', 'ftp', 'cpanel', 'webmail', 'webdisk', 'whm',
    'cpcalendars', 'cpcontacts', 'autodiscover', 'autoconfig', 'admin',
    'root', 'demo', 'docs', 'blog', 'cdn', 'static', 'assets', 'register',
    'telemetry', 'ns1', 'ns2', 'localhost'
];

const THEMES = [
    'bisnis_agency' => [
        'name' => 'Conseil BizPro',
        'cat' => 'Business & Advisory',
        'primary' => '#c84b31',
        'accent' => '#0f2421',
        'bg' => '#0f2421',
        'hero_img' => '/assets/demos/hero-conseil.jpg',
        'font' => 'system',
    ],
    'conference_pro' => [
        'name' => 'Eventix Summit Pro',
        'cat' => 'Conference & Events',
        'primary' => '#5b21b6',
        'accent' => '#0a0a12',
        'bg' => '#0a0a12',
        'hero_img' => '/assets/demos/hero-conference.jpg',
        'font' => 'system',
    ],
    'berita_news' => [
        'name' => 'WartaPress Magazine',
        'cat' => 'News & Magazine',
        'primary' => '#b91c1c',
        'accent' => '#111827',
        'bg' => '#111827',
        'hero_img' => '/assets/demos/hero-news.jpg',
        'font' => 'serif',
    ],
    'perusahaan_corp' => [
        'name' => 'Korpora Enterprise',
        'cat' => 'Corporate Profile',
        'primary' => '#0369a1',
        'accent' => '#0a192f',
        'bg' => '#0a192f',
        'hero_img' => '/assets/demos/hero-corporate.jpg',
        'font' => 'system',
    ],
    'pendidikan_edu' => [
        'name' => 'Akademika Edu Pro',
        'cat' => 'Education & Academy',
        'primary' => '#b4832c',
        'accent' => '#0c3532',
        'bg' => '#0c3532',
        'hero_img' => '/assets/demos/hero-campus.jpg',
        'font' => 'serif',
    ],
    'modern_saas' => [
        'name' => 'Modern SaaS',
        'cat' => 'Startup & Product',
        'primary' => '#ea580c',
        'accent' => '#111827',
        'bg' => '#111827',
        'hero_img' => '/assets/demos/article-tech.jpg',
        'font' => 'system',
    ],
];

function e(string $s): string {
    return htmlspecialchars($s, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
}

function cleanSafeHTML(string $html): string {
    $html = preg_replace('#<script\b[^>]*>.*?</script>#is', '', $html) ?? '';
    $html = preg_replace('#<style\b[^>]*>.*?</style>#is', '', $html) ?? '';
    $html = preg_replace('#\son[a-z]+\s*=\s*(?:"[^"]*"|\'[^\']*\'|[^\s>]+)#i', '', $html) ?? '';
    $html = preg_replace('#javascript\s*:#i', 'blocked:', $html) ?? '';
    return strip_tags($html, '<section><div><span><p><br><strong><em><b><i><u><ul><ol><li><a><h2><h3><h4><blockquote><code><article>');
}

function cleanHexColor(string $hex): string {
    $hex = trim($hex);
    if (preg_match('/^#[0-9a-fA-F]{6}$/', $hex)) {
        return strtolower($hex);
    }
    return '';
}

function extractClaudeJSON(string $raw): ?array {
    $raw = trim($raw);
    if (preg_match('/```(?:json)?\s*(\{.*\})\s*```/is', $raw, $m)) {
        $raw = $m[1];
    } elseif (($first = strpos($raw, '{')) !== false && ($last = strrpos($raw, '}')) !== false && $last > $first) {
        $raw = substr($raw, $first, $last - $first + 1);
    }
    $decoded = json_decode($raw, true);
    return is_array($decoded) ? $decoded : null;
}

function resolvePlatformClaudeKey(string $storeDir, string $siteKey): string {
    if (trim($siteKey) !== '') {
        return trim($siteKey);
    }
    $envKey = trim((string)(getenv('ANTHROPIC_API_KEY') ?: ''));
    if ($envKey !== '') {
        return $envKey;
    }
    $keyFile = $storeDir . '/.claude_key';
    if (is_file($keyFile)) {
        return trim((string)@file_get_contents($keyFile));
    }
    return '';
}

function callClaudeDesignAPI(string $apiKey, string $model, string $userPrompt, string $sub, string $currentTitle): array {
    $allowedModels = [
        'claude-sonnet-4-20250514' => true,
        'claude-3-7-sonnet-20250219' => true,
        'claude-3-5-haiku-20241022' => true,
    ];
    if (!isset($allowedModels[$model])) {
        $model = 'claude-sonnet-4-20250514';
    }
    $sys = "You are Alates AI Website Designer powered by Claude. Return ONLY valid JSON (no markdown commentary outside JSON) representing a complete website design for {$sub}.alates.org (current name: {$currentTitle}). Match the user's requested language (Indonesian or English) for all visible copy.\n"
        . "JSON schema:\n"
        . "{\n"
        . "  \"theme\": \"one of: bisnis_agency, conference_pro, berita_news, perusahaan_corp, pendidikan_edu, modern_saas\",\n"
        . "  \"primary_color\": \"#RRGGBB hex brand color\",\n"
        . "  \"accent_color\": \"#RRGGBB hex dark accent color\",\n"
        . "  \"site_title\": \"Short brand name\",\n"
        . "  \"tagline\": \"Concise tagline\",\n"
        . "  \"hero_badge\": \"Uppercase short eyebrow badge\",\n"
        . "  \"hero_title\": \"Compelling main headline\",\n"
        . "  \"hero_subtitle\": \"1-2 sentence value proposition\",\n"
        . "  \"cta_text\": \"Button label (2-3 words)\",\n"
        . "  \"about_html\": \"2 rich <p> paragraphs about the brand using <strong> and cleanly written copy\",\n"
        . "  \"sections_html\": \"HTML using <div class='al-ai-grid'><article class='al-ai-card'><h3>Title</h3><p>Description</p></article>...</div> with 3 feature/service cards + 1 callout <blockquote class='al-ai-quote'>...</blockquote>\",\n"
        . "  \"posts\": [{\"title\":\"...\",\"category\":\"...\",\"excerpt\":\"...\",\"content_html\":\"<p>...</p>\"}]\n"
        . "}";

    $payload = json_encode([
        'model' => $model,
        'max_tokens' => 2400,
        'system' => $sys,
        'messages' => [
            ['role' => 'user', 'content' => $userPrompt],
        ],
    ]);

    if (!function_exists('curl_init')) {
        return ['error' => 'Server PHP cURL extension is unavailable. Use the free Claude.ai JSON Bridge below instead.'];
    }
    $ch = curl_init('https://api.anthropic.com/v1/messages');
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => $payload,
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_TIMEOUT => 45,
        CURLOPT_HTTPHEADER => [
            'Content-Type: application/json',
            'x-api-key: ' . $apiKey,
            'anthropic-version: 2023-06-01',
        ],
    ]);
    $respBody = curl_exec($ch);
    $curlErr = curl_error($ch);
    $httpCode = (int)curl_getinfo($ch, CURLINFO_HTTP_CODE);
    curl_close($ch);

    if ($respBody === false || $curlErr !== '') {
        return ['error' => 'Connection to Claude API failed: ' . $curlErr];
    }
    $data = json_decode((string)$respBody, true);
    if ($httpCode >= 400 || !is_array($data)) {
        $msg = $data['error']['message'] ?? ('HTTP ' . $httpCode);
        return ['error' => 'Claude API error: ' . $msg];
    }
    $text = '';
    foreach (($data['content'] ?? []) as $block) {
        if (($block['type'] ?? '') === 'text') {
            $text .= (string)($block['text'] ?? '');
        }
    }
    $parsed = extractClaudeJSON($text);
    if (!$parsed) {
        return ['error' => 'Claude returned text that could not be parsed as JSON design.'];
    }
    return ['design' => $parsed];
}

function applyAIDesignToSite(PDO $pdo, string $sub, array $currentSite, array $design, string $promptUsed): void {
    $newTheme = isset(THEMES[(string)($design['theme'] ?? '')]) ? (string)$design['theme'] : $currentSite['theme'];
    $pCol = cleanHexColor((string)($design['primary_color'] ?? ''));
    $aCol = cleanHexColor((string)($design['accent_color'] ?? ''));
    $upd = $pdo->prepare("
        UPDATE sites SET
            site_title = ?, tagline = ?, theme = ?, primary_color = ?, accent_color = ?,
            hero_badge = ?, hero_title = ?, hero_subtitle = ?, cta_text = ?,
            about_html = ?, sections_html = ?, ai_last_prompt = ?, updated_at = CURRENT_TIMESTAMP
        WHERE subdomain = ?
    ");
    $upd->execute([
        trim((string)($design['site_title'] ?? '')) ?: $currentSite['site_title'],
        trim((string)($design['tagline'] ?? '')) ?: $currentSite['tagline'],
        $newTheme,
        $pCol ?: (string)($currentSite['primary_color'] ?? ''),
        $aCol ?: (string)($currentSite['accent_color'] ?? ''),
        trim((string)($design['hero_badge'] ?? '')) ?: $currentSite['hero_badge'],
        trim((string)($design['hero_title'] ?? '')) ?: $currentSite['hero_title'],
        trim((string)($design['hero_subtitle'] ?? '')) ?: $currentSite['hero_subtitle'],
        trim((string)($design['cta_text'] ?? '')) ?: $currentSite['cta_text'],
        cleanSafeHTML((string)($design['about_html'] ?? '')) ?: $currentSite['about_html'],
        cleanSafeHTML((string)($design['sections_html'] ?? '')),
        $promptUsed,
        $sub,
    ]);
    if (!empty($design['posts']) && is_array($design['posts'])) {
        $pIns = $pdo->prepare("INSERT INTO site_posts (subdomain, title, category, excerpt, content_html) VALUES (?, ?, ?, ?, ?)");
        $added = 0;
        foreach ($design['posts'] as $post) {
            if (!is_array($post)) continue;
            $pt = trim((string)($post['title'] ?? ''));
            if ($pt === '') continue;
            $pIns->execute([
                $sub,
                $pt,
                trim((string)($post['category'] ?? 'AI Draft')) ?: 'AI Draft',
                trim((string)($post['excerpt'] ?? '')),
                cleanSafeHTML((string)($post['content_html'] ?? '<p>' . htmlspecialchars($pt) . '</p>')),
            ]);
            $added++;
            if ($added >= 3) break;
        }
    }
}

function validSubdomain(string $s): bool {
    $s = strtolower(trim($s));
    if (in_array($s, RESERVED_SUBS, true)) {
        return false;
    }
    return (bool)preg_match('/^[a-z0-9](?:[a-z0-9-]{1,28}[a-z0-9])?$/', $s);
}

$host = strtolower(preg_replace('/:\d+$/', '', $_SERVER['HTTP_HOST'] ?? 'alates.org'));
$reqUri = parse_url($_SERVER['REQUEST_URI'] ?? '/', PHP_URL_PATH) ?: '/';
$action = $_GET['action'] ?? '';

$activeSub = '';
if (preg_match('/^([a-z0-9-]+)\.alates\.org$/', $host, $m) && $m[1] !== 'www') {
    $activeSub = $m[1];
}

// JSON Availability Check Endpoint: /register?check=slug
if (isset($_GET['check'])) {
    header('Content-Type: application/json; charset=utf-8');
    $cand = strtolower(trim((string)$_GET['check']));
    if (!validSubdomain($cand)) {
        echo json_encode(['available' => false, 'reason' => 'Use 3–30 lowercase letters, numbers, or hyphens (non-reserved).']);
        exit;
    }
    $st = $pdo->prepare("SELECT 1 FROM sites WHERE subdomain = ?");
    $st->execute([$cand]);
    $exists = (bool)$st->fetchColumn();
    echo json_encode([
        'available' => !$exists,
        'reason' => $exists ? 'Subdomain already taken.' : ($cand . '.alates.org is available!'),
    ]);
    exit;
}

// =========================================================================
// ROUTE 1: REGISTRATION PORTAL ON ALATES.ORG (/register)
// =========================================================================
if ($activeSub === '' && ($action === 'register' || preg_match('#^/register/?$#', $reqUri))) {
    $err = '';
    $old = [
        'subdomain' => strtolower(trim((string)($_POST['subdomain'] ?? ''))),
        'site_title' => trim((string)($_POST['site_title'] ?? '')),
        'tagline' => trim((string)($_POST['tagline'] ?? '')),
        'theme' => (string)($_POST['theme'] ?? 'bisnis_agency'),
        'owner_email' => trim((string)($_POST['owner_email'] ?? '')),
    ];

    if ($_SERVER['REQUEST_METHOD'] === 'POST') {
        $sub = $old['subdomain'];
        $title = $old['site_title'];
        $tag = $old['tagline'] ?: 'Published free on Alates';
        $theme = isset(THEMES[$old['theme']]) ? $old['theme'] : 'bisnis_agency';
        $email = $old['owner_email'];
        $pass = (string)($_POST['password'] ?? '');

        if (!validSubdomain($sub)) {
            $err = 'Invalid or reserved subdomain. Choose 3–30 lowercase letters, digits, or hyphens (e.g. triandi).';
        } elseif ($title === '') {
            $err = 'Please enter a site title.';
        } elseif (!filter_var($email, FILTER_VALIDATE_EMAIL)) {
            $err = 'Please enter a valid email address.';
        } elseif (strlen($pass) < 6) {
            $err = 'Password must be at least 6 characters.';
        } else {
            $st = $pdo->prepare("SELECT 1 FROM sites WHERE subdomain = ?");
            $st->execute([$sub]);
            if ($st->fetchColumn()) {
                $err = htmlspecialchars($sub) . '.alates.org is already registered. Pick another subdomain.';
            } else {
                $tMeta = THEMES[$theme];
                $stmt = $pdo->prepare("
                    INSERT INTO sites (subdomain, site_title, tagline, theme, hero_badge, hero_title, hero_subtitle, cta_text, cta_url, about_html, contact_email, owner_email, password_hash)
                    VALUES (:sub, :title, :tag, :theme, :badge, :htitle, :hsub, 'Learn More', '#about', :about, :cemail, :oemail, :phash)
                ");
                $stmt->execute([
                    ':sub' => $sub,
                    ':title' => $title,
                    ':tag' => $tag,
                    ':theme' => $theme,
                    ':badge' => strtoupper($tMeta['cat']) . '  •  HOSTED ON ALATES',
                    ':htitle' => $title,
                    ':hsub' => $tag,
                    ':about' => '<p>Welcome to <strong>' . htmlspecialchars($title) . '</strong>. Log into <a href="/admin">/admin</a> anytime to customize your headline, narrative, theme, and articles.</p>',
                    ':cemail' => $email,
                    ':oemail' => $email,
                    ':phash' => password_hash($pass, PASSWORD_DEFAULT),
                ]);
                $pIns = $pdo->prepare("INSERT INTO site_posts (subdomain, title, category, excerpt, content_html) VALUES (?, ?, ?, ?, ?)");
                $pIns->execute([
                    $sub,
                    'Hello World — Welcome to ' . $title,
                    'Announcement',
                    'Your new website is live with automatic HTTPS SSL at ' . $sub . '.alates.org.',
                    '<p>Manage this site anytime from your dashboard at <strong>/admin</strong>.</p>'
                ]);
                $_SESSION['alates_site_auth'] = $sub;
                $_SESSION['site_auth_' . $sub] = $sub;
                header('Location: https://' . $sub . '.alates.org/admin?welcome=1');
                exit;
            }
        }
    }
    ?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Create Your Free Website — Alates Cloud Hosting</title>
  <link rel="icon" href="/assets/alates-logo.png">
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=Instrument+Serif:ital@0;1&family=Plus+Jakarta+Sans:wght@400;500;600;700;800&display=swap" rel="stylesheet">
  <link rel="stylesheet" href="/styles.css">
  <style>
    .reg-wrap { padding: 54px 0 80px; background: var(--wp-surface); min-height: calc(100vh - 140px); }
    .reg-grid { display: grid; grid-template-columns: 1.05fr 0.95fr; gap: 40px; align-items: start; }
    .reg-card { background: #fff; border: 1px solid var(--wp-border); border-radius: 10px; padding: 32px; box-shadow: 0 12px 32px rgba(16,21,23,0.06); }
    .reg-field { margin-bottom: 18px; }
    .reg-field label { display: block; font-size: 13px; font-weight: 700; margin-bottom: 6px; color: var(--wp-ink); }
    .reg-input, .reg-select { width: 100%; padding: 10px 12px; border: 1px solid #cbd5e1; border-radius: 6px; font-size: 14.5px; font-family: inherit; }
    .reg-input:focus, .reg-select:focus { outline: none; border-color: var(--wp-blue); box-shadow: 0 0 0 2px rgba(56,88,233,0.14); }
    .sub-group { display: flex; align-items: stretch; }
    .sub-group input { border-top-right-radius: 0; border-bottom-right-radius: 0; flex: 1; }
    .sub-suffix { background: #f1f5f9; border: 1px solid #cbd5e1; border-left: 0; padding: 10px 14px; font-weight: 700; font-size: 14px; color: var(--wp-muted); border-radius: 0 6px 6px 0; display: flex; align-items: center; }
    .sub-hint { font-size: 12.5px; margin-top: 6px; min-height: 18px; }
    .reg-err { background: #fef2f2; border-left: 4px solid #dc2626; color: #991b1b; padding: 12px 14px; border-radius: 4px; font-size: 13.5px; margin-bottom: 18px; }
    @media (max-width: 900px) { .reg-grid { grid-template-columns: 1fr; } }
  </style>
</head>
<body>
  <header class="al-header">
    <div class="al-container al-header-inner">
      <a href="/" class="al-brand"><img src="/assets/alates-logo.png" alt="Alates"><span>Alates</span></a>
      <nav class="al-nav">
        <a href="/#features">Features</a>
        <a href="/#themes">Themes</a>
        <a href="https://triandi.alates.org" target="_blank">Example: triandi.alates.org</a>
      </nav>
      <div class="al-header-cta">
        <a href="/" class="al-btn al-btn-outline al-btn-sm">&larr; Back to Home</a>
      </div>
    </div>
  </header>

  <main class="reg-wrap">
    <div class="al-container reg-grid">
      <div class="reg-card">
        <span class="al-eyebrow">FREE COMMUNITY HOSTING</span>
        <h1 style="font-size:32px;margin-bottom:8px;">Launch your own <code>.alates.org</code> website</h1>
        <p style="color:var(--wp-muted);margin:0 0 24px;font-size:14.5px;">No hosting bill required. Pick your subdomain, select a theme, and go live immediately with HTTPS SSL.</p>
        <?php if ($err !== ''): ?><div class="reg-err"><?= $err ?></div><?php endif; ?>
        <form method="POST" action="/register">
          <div class="reg-field">
            <label for="subInput">Choose Your Free Subdomain</label>
            <div class="sub-group">
              <input class="reg-input" id="subInput" name="subdomain" value="<?= e($old['subdomain']) ?>" placeholder="yourname" pattern="[a-z0-9-]{3,30}" required>
              <span class="sub-suffix">.alates.org</span>
            </div>
            <div class="sub-hint" id="subHint" style="color:var(--wp-muted);">Example: <strong>triandi.alates.org</strong></div>
          </div>
          <div class="reg-field">
            <label for="siteTitle">Site Title</label>
            <input class="reg-input" id="siteTitle" name="site_title" value="<?= e($old['site_title']) ?>" placeholder="e.g. Budi Digital Studio" required>
          </div>
          <div class="reg-field">
            <label for="siteTagline">Tagline / Short Description</label>
            <input class="reg-input" id="siteTagline" name="tagline" value="<?= e($old['tagline']) ?>" placeholder="Portfolio, consulting, or journal">
          </div>
          <div class="reg-field">
            <label for="siteTheme">Starter Theme</label>
            <select class="reg-select" id="siteTheme" name="theme">
              <?php foreach (THEMES as $slug => $meta): ?>
                <option value="<?= e($slug) ?>" <?= $old['theme'] === $slug ? 'selected' : '' ?>><?= e($meta['name']) ?> (<?= e($meta['cat']) ?>)</option>
              <?php endforeach; ?>
            </select>
          </div>
          <div class="reg-field">
            <label for="ownerEmail">Admin Email</label>
            <input class="reg-input" id="ownerEmail" type="email" name="owner_email" value="<?= e($old['owner_email']) ?>" placeholder="you@example.com" required>
          </div>
          <div class="reg-field">
            <label for="ownerPass">Admin Password (min. 6 characters)</label>
            <input class="reg-input" id="ownerPass" type="password" name="password" minlength="6" required>
          </div>
          <button type="submit" class="al-btn al-btn-primary" style="width:100%;">Create Free Website Now</button>
        </form>
      </div>

      <div>
        <div class="reg-card" style="margin-bottom:20px;">
          <h3 style="margin-bottom:10px;">See a Live Example Site</h3>
          <p style="font-size:14px;color:var(--wp-muted);margin:0 0 16px;">Every free site gets an isolated subdomain with instant wildcard HTTPS SSL and a built-in editor at <code>https://yourname.alates.org/admin</code>.</p>
          <a href="https://triandi.alates.org/" target="_blank" class="al-btn al-btn-dark al-btn-sm">Visit triandi.alates.org &nearr;</a>
        </div>
        <div class="reg-card">
          <h3 style="margin-bottom:10px;">Included For Free</h3>
          <ul style="margin:0;padding-left:18px;font-size:14px;color:var(--wp-muted);line-height:1.8;">
            <li>Instant subdomain <code>yourname.alates.org</code></li>
            <li>Automatic Let's Encrypt Wildcard HTTPS SSL</li>
            <li>6 switchable themes (Conseil, Eventix, WartaPress, Korpora, Akademika, Modern SaaS)</li>
            <li><strong>Claude AI Designer Plugin</strong> — describe your site &amp; let Claude design it</li>
            <li>Built-in site editor &amp; article publishing at <code>/admin</code></li>
            <li>Export or self-host anytime with Alates Go Open Source</li>
          </ul>
        </div>
      </div>
    </div>
  </main>

  <script>
    const subInput = document.getElementById('subInput');
    const subHint = document.getElementById('subHint');
    let timer;
    subInput.addEventListener('input', () => {
      subInput.value = subInput.value.toLowerCase().replace(/[^a-z0-9-]/g, '');
      const val = subInput.value.trim();
      clearTimeout(timer);
      if (val.length < 3) {
        subHint.textContent = 'Enter at least 3 characters.';
        subHint.style.color = '#64748b';
        return;
      }
      timer = setTimeout(async () => {
        try {
          const r = await fetch('/register?check=' + encodeURIComponent(val));
          const d = await r.json();
          subHint.textContent = d.reason;
          subHint.style.color = d.available ? '#15803d' : '#b91c1c';
        } catch (_) {}
      }, 280);
    });
  </script>
</body>
</html>
<?php
    exit;
}

// =========================================================================
// ROUTE 2: HOSTED SUBDOMAIN SITE (*.alates.org)
// =========================================================================
if ($activeSub === '') {
    http_response_code(404);
    echo 'Not found';
    exit;
}

$stmt = $pdo->prepare("SELECT * FROM sites WHERE subdomain = ?");
$stmt->execute([$activeSub]);
$site = $stmt->fetch(PDO::FETCH_ASSOC);

if (!$site) {
    http_response_code(404);
    ?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title><?= e($activeSub) ?>.alates.org — Available on Alates</title>
  <link rel="stylesheet" href="/styles.css">
</head>
<body style="background:#f6f7f7;display:flex;align-items:center;justify-content:center;min-height:100vh;padding:24px;">
  <div style="background:#fff;border:1px solid #dcdcde;border-radius:10px;padding:36px;max-width:480px;text-align:center;">
    <img src="/assets/alates-logo.png" alt="Alates" style="height:44px;margin-bottom:14px;">
    <h1 style="font-size:24px;margin-bottom:8px;"><code><?= e($activeSub) ?>.alates.org</code> is available!</h1>
    <p style="color:#50575e;font-size:14.5px;margin-bottom:22px;">No website has been claimed at this subdomain yet. Register it for free and publish in seconds.</p>
    <a href="https://alates.org/register" class="al-btn al-btn-primary">Claim <?= e($activeSub) ?>.alates.org</a>
  </div>
</body>
</html>
<?php
    exit;
}

// Subdomain Admin Dashboard (/admin)
if (preg_match('#^/admin/?$#', $reqUri)) {
    if (isset($_GET['logout'])) {
        unset($_SESSION['site_auth_' . $activeSub]);
        header('Location: /admin');
        exit;
    }

    $authErr = '';
    $authed = ($_SESSION['site_auth_' . $activeSub] ?? '') === $activeSub || ($_SESSION['alates_site_auth'] ?? '') === $activeSub;

    if (!$authed && $_SERVER['REQUEST_METHOD'] === 'POST' && isset($_POST['login_pass'])) {
        $loginEmail = trim((string)($_POST['login_email'] ?? ''));
        $loginPass = (string)($_POST['login_pass'] ?? '');
        if (strcasecmp($loginEmail, $site['owner_email']) === 0 && password_verify($loginPass, $site['password_hash'])) {
            $_SESSION['site_auth_' . $activeSub] = $activeSub;
            $authed = true;
        } else {
            $authErr = 'Invalid email or password.';
        }
    }

    if (!$authed) {
        ?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Site Admin — <?= e($site['site_title']) ?></title>
  <link rel="icon" href="/assets/alates-logo.png"><link rel="stylesheet" href="/styles.css">
</head>
<body style="background:#f6f7f7;display:flex;align-items:center;justify-content:center;min-height:100vh;padding:24px;">
  <div style="background:#fff;border:1px solid #dcdcde;border-radius:10px;padding:32px;width:100%;max-width:400px;">
    <div style="text-align:center;margin-bottom:18px;">
      <img src="/assets/alates-logo.png" alt="Alates" style="height:40px;margin-bottom:8px;">
      <h1 style="font-size:20px;margin:0;"><?= e($site['site_title']) ?> Admin</h1>
      <div style="font-size:12.5px;color:#50575e;"><?= e($activeSub) ?>.alates.org</div>
    </div>
    <?php if ($authErr): ?><div style="background:#fef2f2;border-left:4px solid #dc2626;color:#991b1b;padding:10px;font-size:13px;margin-bottom:14px;"><?= e($authErr) ?></div><?php endif; ?>
    <form method="POST" action="/admin">
      <div style="margin-bottom:12px;"><label style="display:block;font-size:13px;font-weight:700;margin-bottom:5px;">Owner Email</label><input name="login_email" type="email" required style="width:100%;padding:9px 11px;border:1px solid #cbd5e1;border-radius:6px;"></div>
      <div style="margin-bottom:16px;"><label style="display:block;font-size:13px;font-weight:700;margin-bottom:5px;">Password</label><input name="login_pass" type="password" required style="width:100%;padding:9px 11px;border:1px solid #cbd5e1;border-radius:6px;"></div>
      <button type="submit" class="al-btn al-btn-primary" style="width:100%;">Log In to Editor</button>
    </form>
    <a href="/" style="display:block;text-align:center;margin-top:14px;font-size:13px;color:#50575e;text-decoration:none;">&larr; Back to <?= e($activeSub) ?>.alates.org</a>
  </div>
</body>
</html>
<?php
        exit;
    }

    $notice = '';
    $aiErr = '';
    $hasSiteKey = trim((string)($site['claude_api_key'] ?? '')) !== '';
    $effectiveKey = resolvePlatformClaudeKey($storeDir, (string)($site['claude_api_key'] ?? ''));

    if ($_SERVER['REQUEST_METHOD'] === 'POST' && isset($_POST['save_claude_config'])) {
        $newKey = trim((string)($_POST['claude_api_key'] ?? ''));
        $newModel = trim((string)($_POST['claude_model'] ?? 'claude-sonnet-4-20250514'));
        if ($newKey !== '') {
            $upd = $pdo->prepare("UPDATE sites SET claude_api_key = ?, claude_model = ?, updated_at = CURRENT_TIMESTAMP WHERE subdomain = ?");
            $upd->execute([$newKey, $newModel, $activeSub]);
            $notice = 'Claude AI API key saved privately for ' . $activeSub . '.alates.org!';
        } elseif (isset($_POST['clear_claude_key'])) {
            $upd = $pdo->prepare("UPDATE sites SET claude_api_key = '', claude_model = ?, updated_at = CURRENT_TIMESTAMP WHERE subdomain = ?");
            $upd->execute([$newModel, $activeSub]);
            $notice = 'Cleared saved Claude API key.';
        } else {
            $upd = $pdo->prepare("UPDATE sites SET claude_model = ?, updated_at = CURRENT_TIMESTAMP WHERE subdomain = ?");
            $upd->execute([$newModel, $activeSub]);
            $notice = 'Claude model preference updated.';
        }
        $stmt->execute([$activeSub]);
        $site = $stmt->fetch(PDO::FETCH_ASSOC);
        $hasSiteKey = trim((string)($site['claude_api_key'] ?? '')) !== '';
        $effectiveKey = resolvePlatformClaudeKey($storeDir, (string)($site['claude_api_key'] ?? ''));
    }

    if ($_SERVER['REQUEST_METHOD'] === 'POST' && isset($_POST['claude_design'])) {
        $prompt = trim((string)($_POST['ai_prompt'] ?? ''));
        $model = trim((string)($_POST['claude_model'] ?? ($site['claude_model'] ?? 'claude-sonnet-4-20250514')));
        $inlineKey = trim((string)($_POST['inline_claude_key'] ?? ''));
        if ($inlineKey !== '') {
            $pdo->prepare("UPDATE sites SET claude_api_key = ?, claude_model = ? WHERE subdomain = ?")->execute([$inlineKey, $model, $activeSub]);
            $effectiveKey = $inlineKey;
            $hasSiteKey = true;
        }
        if ($prompt === '') {
            $aiErr = 'Please describe the website you want Claude AI to design.';
        } elseif ($effectiveKey === '') {
            $aiErr = 'No Claude API key connected yet. Paste your Anthropic API key (sk-ant-...) OR use the free Claude.ai Chat Bridge tab below.';
        } else {
            $res = callClaudeDesignAPI($effectiveKey, $model, $prompt, $activeSub, (string)$site['site_title']);
            if (!empty($res['error'])) {
                $aiErr = (string)$res['error'];
            } else {
                applyAIDesignToSite($pdo, $activeSub, $site, $res['design'], $prompt);
                $stmt->execute([$activeSub]);
                $site = $stmt->fetch(PDO::FETCH_ASSOC);
                $notice = 'Claude AI designed and published your website! Click "View Live Site" to preview.';
            }
        }
    }

    if ($_SERVER['REQUEST_METHOD'] === 'POST' && isset($_POST['claude_apply_json'])) {
        $rawJson = (string)($_POST['claude_json_payload'] ?? '');
        $parsed = extractClaudeJSON($rawJson);
        if (!$parsed) {
            $aiErr = 'Could not parse valid JSON design. Make sure you copied the full JSON block from Claude.ai.';
        } else {
            applyAIDesignToSite($pdo, $activeSub, $site, $parsed, trim((string)($_POST['ai_prompt'] ?? 'Applied via Claude.ai JSON Bridge')));
            $stmt->execute([$activeSub]);
            $site = $stmt->fetch(PDO::FETCH_ASSOC);
            $notice = 'Claude.ai JSON design applied to ' . $activeSub . '.alates.org!';
        }
    }

    if ($_SERVER['REQUEST_METHOD'] === 'POST' && isset($_POST['save_site'])) {
        $newTheme = isset(THEMES[(string)($_POST['theme'] ?? '')]) ? (string)$_POST['theme'] : $site['theme'];
        $upd = $pdo->prepare("
            UPDATE sites SET
                site_title = ?, tagline = ?, theme = ?, primary_color = ?, accent_color = ?, hero_badge = ?,
                hero_title = ?, hero_subtitle = ?, cta_text = ?, about_html = ?, sections_html = ?, contact_email = ?,
                updated_at = CURRENT_TIMESTAMP
            WHERE subdomain = ?
        ");
        $upd->execute([
            trim((string)$_POST['site_title']) ?: $site['site_title'],
            trim((string)$_POST['tagline']),
            $newTheme,
            cleanHexColor((string)($_POST['primary_color'] ?? '')),
            cleanHexColor((string)($_POST['accent_color'] ?? '')),
            trim((string)$_POST['hero_badge']),
            trim((string)$_POST['hero_title']) ?: $site['hero_title'],
            trim((string)$_POST['hero_subtitle']),
            trim((string)$_POST['cta_text']) ?: 'Get Started',
            cleanSafeHTML((string)$_POST['about_html']),
            cleanSafeHTML((string)($_POST['sections_html'] ?? '')),
            trim((string)$_POST['contact_email']),
            $activeSub,
        ]);
        $stmt->execute([$activeSub]);
        $site = $stmt->fetch(PDO::FETCH_ASSOC);
        $notice = 'Site settings and layout updated!';
    }
    if ($_SERVER['REQUEST_METHOD'] === 'POST' && isset($_POST['add_post'])) {
        $pt = trim((string)($_POST['post_title'] ?? ''));
        if ($pt !== '') {
            $pIns = $pdo->prepare("INSERT INTO site_posts (subdomain, title, category, excerpt, content_html) VALUES (?, ?, ?, ?, ?)");
            $pIns->execute([
                $activeSub,
                $pt,
                trim((string)($_POST['post_category'] ?? 'Updates')) ?: 'Updates',
                trim((string)($_POST['post_excerpt'] ?? '')),
                cleanSafeHTML((string)($_POST['post_content'] ?? '')),
            ]);
            $notice = 'New article published!';
        }
    }
    if (isset($_GET['del_post'])) {
        $d = $pdo->prepare("DELETE FROM site_posts WHERE id = ? AND subdomain = ?");
        $d->execute([(int)$_GET['del_post'], $activeSub]);
        header('Location: /admin');
        exit;
    }

    $postsStmt = $pdo->prepare("SELECT * FROM site_posts WHERE subdomain = ? ORDER BY id DESC");
    $postsStmt->execute([$activeSub]);
    $posts = $postsStmt->fetchAll(PDO::FETCH_ASSOC);
    ?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Manage <?= e($site['site_title']) ?> — Alates</title>
  <link rel="icon" href="/assets/alates-logo.png"><link rel="stylesheet" href="/styles.css">
  <style>
    .adm-bar { background: #101517; color: #fff; padding: 12px 0; }
    .adm-bar-inner { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
    .adm-grid { display: grid; grid-template-columns: 1.2fr 0.8fr; gap: 28px; padding: 32px 0; }
    .adm-card { background: #fff; border: 1px solid #dcdcde; border-radius: 8px; padding: 24px; margin-bottom: 20px; }
    .adm-f { margin-bottom: 14px; }
    .adm-f label { display: block; font-size: 12.5px; font-weight: 700; margin-bottom: 5px; }
    .adm-in { width: 100%; padding: 9px 11px; border: 1px solid #cbd5e1; border-radius: 6px; font-family: inherit; font-size: 14px; }
    @media (max-width: 900px) { .adm-grid { grid-template-columns: 1fr; } }
  </style>
</head>
<body style="background:#f6f7f7;">
  <div class="adm-bar">
    <div class="al-container adm-bar-inner">
      <div style="display:flex;align-items:center;gap:10px;"><img src="/assets/alates-logo.png" alt="Alates" style="height:26px;"><strong><?= e($activeSub) ?>.alates.org</strong></div>
      <div style="display:flex;gap:10px;">
        <a href="/" target="_blank" class="al-btn al-btn-outline al-btn-sm" style="background:transparent;color:#fff;border-color:rgba(255,255,255,0.25);">View Live Site &nearr;</a>
        <a href="/admin?logout=1" class="al-btn al-btn-primary al-btn-sm">Log Out</a>
      </div>
    </div>
  </div>
  <main class="al-container">
    <?php if (isset($_GET['welcome'])): ?>
      <div style="margin-top:20px;background:#eff6ff;border:1px solid #bfdbfe;border-left:4px solid #2563eb;color:#1e3a8a;padding:16px 20px;border-radius:8px;display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:12px;">
        <div><strong>Welcome! Your free site <code><?= e($activeSub) ?>.alates.org</code> is live!</strong><div style="font-size:13.5px;margin-top:3px;">Describe your dream website below so <strong>Claude AI Designer</strong> can build your layout, copy, colors, and starter articles automatically.</div></div>
        <a href="/" target="_blank" class="al-btn al-btn-primary al-btn-sm">Preview <?= e($activeSub) ?>.alates.org &nearr;</a>
      </div>
    <?php endif; ?>
    <?php if ($notice): ?><div style="margin-top:20px;background:#dcfce7;border-left:4px solid #16a34a;color:#166534;padding:12px 16px;border-radius:6px;font-weight:600;"><?= e($notice) ?></div><?php endif; ?>
    <?php if ($aiErr): ?><div style="margin-top:20px;background:#fef2f2;border-left:4px solid #dc2626;color:#991b1b;padding:12px 16px;border-radius:6px;font-weight:600;"><?= e($aiErr) ?></div><?php endif; ?>

    <!-- Claude AI Website Designer Studio -->
    <section class="adm-card" style="margin-top:24px;border-top:4px solid #d97706;">
      <div style="display:flex;justify-content:space-between;align-items:flex-start;flex-wrap:wrap;gap:12px;margin-bottom:14px;">
        <div>
          <span style="font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:.08em;color:#b45309;">Free Built-In AI Plugin &bull; Anthropic Claude</span>
          <h2 style="font-size:22px;margin:4px 0;">Claude AI Website Designer</h2>
          <p style="margin:0;color:#50575e;font-size:13.5px;">No coding needed — tell Claude what kind of site you want, and it designs your hero, cards, palette, and starter articles.</p>
        </div>
        <span style="padding:5px 12px;border-radius:999px;font-size:12px;font-weight:700;<?= $effectiveKey ? 'background:#ecfdf5;color:#047857;border:1px solid #a7f3d0;' : 'background:#fff7ed;color:#9a3412;border:1px solid #fed7aa;' ?>">
          <?= $effectiveKey ? ($hasSiteKey ? 'Claude API Connected (Private Key)' : 'Claude API Ready (Platform Key)') : 'Free Mode: Add Key or Use Claude.ai Chat Bridge' ?>
        </span>
      </div>

      <div style="display:flex;gap:8px;flex-wrap:wrap;margin-bottom:12px;">
        <button type="button" class="al-btn al-btn-outline al-btn-sm" onclick="fillAIPrompt('Create a warm specialty coffee shop and roastery website in Indonesian with signature drinks menu, story, and reservation CTA.')">☕ Café &amp; Culinary</button>
        <button type="button" class="al-btn al-btn-outline al-btn-sm" onclick="fillAIPrompt('Design a clean personal portfolio website for a freelance UI/UX designer showcasing services, process, and client contact.')">💼 Freelance Portfolio</button>
        <button type="button" class="al-btn al-btn-outline al-btn-sm" onclick="fillAIPrompt('Buatkan website company profile bisnis konsultasi digital & UMKM dengan 3 layanan utama dan ajakan konsultasi gratis.')">🏢 Bisnis &amp; Konsultan</button>
        <button type="button" class="al-btn al-btn-outline al-btn-sm" onclick="fillAIPrompt('Design a modern educational academy and workshop landing page with curriculum highlights and enrollment CTA.')">🎓 Academy &amp; Course</button>
      </div>

      <form method="POST" action="/admin" id="claudeDirectForm">
        <input type="hidden" name="claude_design" value="1">
        <div class="adm-f">
          <label for="aiPromptBox">Describe Your Website Idea (Indonesian or English)</label>
          <textarea class="adm-in" id="aiPromptBox" name="ai_prompt" rows="3" placeholder="Example: Buatkan website toko kue artisan modern di Jakarta dengan 3 produk unggulan, cerita dapur kami, warna hangat, dan tombol pesan via WhatsApp."><?= e((string)($site['ai_last_prompt'] ?? '')) ?></textarea>
        </div>
        <div style="display:grid;grid-template-columns:1fr 1fr auto;gap:12px;align-items:end;flex-wrap:wrap;">
          <div>
            <label style="display:block;font-size:12px;font-weight:700;margin-bottom:4px;">Claude Model</label>
            <select class="adm-in" name="claude_model">
              <?php $curMod = (string)($site['claude_model'] ?? 'claude-sonnet-4-20250514'); ?>
              <option value="claude-sonnet-4-20250514" <?= $curMod === 'claude-sonnet-4-20250514' ? 'selected' : '' ?>>Claude Sonnet 4 (Recommended)</option>
              <option value="claude-3-7-sonnet-20250219" <?= $curMod === 'claude-3-7-sonnet-20250219' ? 'selected' : '' ?>>Claude 3.7 Sonnet</option>
              <option value="claude-3-5-haiku-20241022" <?= $curMod === 'claude-3-5-haiku-20241022' ? 'selected' : '' ?>>Claude 3.5 Haiku (Fastest)</option>
            </select>
          </div>
          <div>
            <label style="display:block;font-size:12px;font-weight:700;margin-bottom:4px;">Anthropic API Key <?= $hasSiteKey ? '(Saved — leave blank to reuse)' : '(sk-ant-...)' ?></label>
            <input class="adm-in" type="password" name="inline_claude_key" placeholder="<?= $hasSiteKey ? '•••••••••••••••••••• (Saved)' : 'sk-ant-api03-...' ?>" autocomplete="off">
          </div>
          <button type="submit" class="al-btn al-btn-primary">✨ Generate Design with Claude API</button>
        </div>
      </form>

      <details style="margin-top:16px;padding-top:14px;border-top:1px solid #e5e7eb;" <?= $effectiveKey ? '' : 'open' ?>>
        <summary style="cursor:pointer;font-weight:700;font-size:13.5px;color:#1e293b;">Don&rsquo;t have an Anthropic API Key? Use Free Claude.ai Web Chat (2-Step Bridge)</summary>
        <div style="margin-top:12px;display:grid;grid-template-columns:1fr 1fr;gap:16px;">
          <div style="background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;padding:14px;">
            <div style="font-weight:700;font-size:13px;margin-bottom:6px;">Step 1: Copy Prompt &amp; Ask Free Claude.ai</div>
            <p style="font-size:12.5px;color:#50575e;margin:0 0 10px;">Type your idea above, click below to copy the structured Alates design prompt, then paste it into <a href="https://claude.ai/new" target="_blank" style="color:#2563eb;font-weight:600;">claude.ai</a>.</p>
            <button type="button" class="al-btn al-btn-dark al-btn-sm" onclick="copyClaudeBridgePrompt()">📋 Copy Prompt &amp; Open Claude.ai &nearr;</button>
            <span id="bridgeCopyMsg" style="font-size:12px;color:#15803d;margin-left:8px;font-weight:600;"></span>
          </div>
          <form method="POST" action="/admin" style="background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;padding:14px;">
            <input type="hidden" name="claude_apply_json" value="1">
            <div style="font-weight:700;font-size:13px;margin-bottom:6px;">Step 2: Paste Claude&rsquo;s JSON Reply Here</div>
            <textarea class="adm-in" name="claude_json_payload" rows="3" placeholder='{"theme":"bisnis_agency","site_title":"...","hero_title":"...","sections_html":"..."}' required></textarea>
            <button type="submit" class="al-btn al-btn-primary al-btn-sm" style="margin-top:8px;">🚀 Apply Claude Design</button>
          </form>
        </div>
      </details>
    </section>

    <div class="adm-grid">
      <div class="adm-card">
        <h2 style="font-size:20px;margin-bottom:16px;">Customize Website &amp; Theme</h2>
        <form method="POST" action="/admin">
          <input type="hidden" name="save_site" value="1">
          <div class="adm-f"><label>Site Title</label><input class="adm-in" name="site_title" value="<?= e($site['site_title']) ?>" required></div>
          <div class="adm-f"><label>Tagline</label><input class="adm-in" name="tagline" value="<?= e($site['tagline']) ?>"></div>
          <div class="adm-f"><label>Active Theme</label>
            <select class="adm-in" name="theme">
              <?php foreach (THEMES as $slug => $meta): ?>
                <option value="<?= e($slug) ?>" <?= $site['theme'] === $slug ? 'selected' : '' ?>><?= e($meta['name']) ?> (<?= e($meta['cat']) ?>)</option>
              <?php endforeach; ?>
            </select>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;">
            <div class="adm-f"><label>Primary Color Override (hex, optional)</label><input class="adm-in" name="primary_color" value="<?= e((string)($site['primary_color'] ?? '')) ?>" placeholder="#c84b31"></div>
            <div class="adm-f"><label>Accent / Hero Dark Color (hex, optional)</label><input class="adm-in" name="accent_color" value="<?= e((string)($site['accent_color'] ?? '')) ?>" placeholder="#0f2421"></div>
          </div>
          <div class="adm-f"><label>Hero Eyebrow</label><input class="adm-in" name="hero_badge" value="<?= e($site['hero_badge']) ?>"></div>
          <div class="adm-f"><label>Hero Headline</label><input class="adm-in" name="hero_title" value="<?= e($site['hero_title']) ?>" required></div>
          <div class="adm-f"><label>Hero Subtitle</label><textarea class="adm-in" name="hero_subtitle" rows="2"><?= e($site['hero_subtitle']) ?></textarea></div>
          <div class="adm-f"><label>Primary CTA Button Label</label><input class="adm-in" name="cta_text" value="<?= e($site['cta_text']) ?>"></div>
          <div class="adm-f"><label>AI-Designed Sections HTML</label><textarea class="adm-in" name="sections_html" rows="4" placeholder="Auto-generated by Claude AI Designer or custom cards HTML"><?= e((string)($site['sections_html'] ?? '')) ?></textarea></div>
          <div class="adm-f"><label>About Section (HTML allowed)</label><textarea class="adm-in" name="about_html" rows="5"><?= e($site['about_html']) ?></textarea></div>
          <div class="adm-f"><label>Public Contact Email</label><input class="adm-in" type="email" name="contact_email" value="<?= e($site['contact_email']) ?>"></div>
          <button type="submit" class="al-btn al-btn-primary">Save &amp; Publish Changes</button>
        </form>
      </div>

      <div>
        <div class="adm-card">
          <h2 style="font-size:18px;margin-bottom:12px;">Publish New Post</h2>
          <form method="POST" action="/admin">
            <input type="hidden" name="add_post" value="1">
            <div class="adm-f"><label>Title</label><input class="adm-in" name="post_title" required></div>
            <div class="adm-f"><label>Category</label><input class="adm-in" name="post_category" value="Journal"></div>
            <div class="adm-f"><label>Excerpt</label><textarea class="adm-in" name="post_excerpt" rows="2"></textarea></div>
            <div class="adm-f"><label>Body</label><textarea class="adm-in" name="post_content" rows="3"></textarea></div>
            <button type="submit" class="al-btn al-btn-dark al-btn-sm">Publish Article</button>
          </form>
        </div>

        <div class="adm-card">
          <h2 style="font-size:18px;margin-bottom:12px;">Published Articles (<?= count($posts) ?>)</h2>
          <?php if (!$posts): ?>
            <p style="font-size:13.5px;color:#50575e;">No posts published yet.</p>
          <?php else: foreach ($posts as $p): ?>
            <div style="display:flex;justify-content:space-between;align-items:center;padding:8px 0;border-bottom:1px solid #e5e7eb;font-size:13.5px;">
              <div><strong><?= e($p['title']) ?></strong><div style="font-size:11.5px;color:#64748b;"><?= e($p['category']) ?></div></div>
              <a href="/admin?del_post=<?= (int)$p['id'] ?>" onclick="return confirm('Delete post?')" style="color:#dc2626;text-decoration:none;font-size:12px;font-weight:600;">Delete</a>
            </div>
          <?php endforeach; endif; ?>
        </div>
      </div>
    </div>
  </main>
  <script>
    function fillAIPrompt(txt) {
      document.getElementById('aiPromptBox').value = txt;
      document.getElementById('aiPromptBox').focus();
    }
    function copyClaudeBridgePrompt() {
      var idea = (document.getElementById('aiPromptBox').value || 'Create a modern clean website for <?= e($site['site_title']) ?>').trim();
      var prompt = "Act as an Alates CMS web designer. Return ONLY a single valid JSON object (no commentary outside JSON) for subdomain <?= e($activeSub) ?>.alates.org based on this request:\n\"" + idea + "\"\n\nUse this exact JSON schema:\n{\n  \"theme\": \"one of: bisnis_agency, conference_pro, berita_news, perusahaan_corp, pendidikan_edu, modern_saas\",\n  \"primary_color\": \"#RRGGBB\",\n  \"accent_color\": \"#RRGGBB\",\n  \"site_title\": \"Short brand name\",\n  \"tagline\": \"Short tagline\",\n  \"hero_badge\": \"SHORT BADGE\",\n  \"hero_title\": \"Main headline\",\n  \"hero_subtitle\": \"2-sentence subtitle\",\n  \"cta_text\": \"Action button\",\n  \"about_html\": \"<p>2 rich paragraphs about the site</p>\",\n  \"sections_html\": \"<div class='al-ai-grid'><article class='al-ai-card'><h3>Item 1</h3><p>Desc</p></article><article class='al-ai-card'><h3>Item 2</h3><p>Desc</p></article><article class='al-ai-card'><h3>Item 3</h3><p>Desc</p></article></div><blockquote class='al-ai-quote'>Highlight quote or offer</blockquote>\",\n  \"posts\": [{\"title\":\"Sample Post Title\",\"category\":\"Journal\",\"excerpt\":\"Short summary\",\"content_html\":\"<p>Article body</p>\"}]\n}";
      if (navigator.clipboard) { navigator.clipboard.writeText(prompt); }
      document.getElementById('bridgeCopyMsg').textContent = 'Prompt copied! Paste in Claude.ai tab.';
      window.open('https://claude.ai/new', '_blank', 'noopener');
    }
  </script>
</body>
</html>
<?php
    exit;
}

// =========================================================================
// ROUTE 3: PUBLIC RENDER OF HOSTED SUBDOMAIN SITE
// =========================================================================
$themeSlug = isset(THEMES[$site['theme']]) ? $site['theme'] : 'bisnis_agency';
$tMeta = THEMES[$themeSlug];
$postsStmt = $pdo->prepare("SELECT * FROM site_posts WHERE subdomain = ? ORDER BY id DESC LIMIT 9");
$postsStmt->execute([$activeSub]);
$posts = $postsStmt->fetchAll(PDO::FETCH_ASSOC);
$justCreated = isset($_GET['created']);
?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title><?= e($site['site_title']) ?> — <?= e($site['tagline']) ?></title>
  <link rel="icon" href="/assets/alates-logo.png">
  <link rel="preconnect" href="https://fonts.googleapis.com">
  <link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;500;600;700&family=Instrument+Serif:ital@0;1&family=Newsreader:ital,opsz,wght@0,6..72,500;0,6..72,700;1,6..72,400&family=Playfair+Display:ital,wght@0,600;0,700;1,500&family=Plus+Jakarta+Sans:wght@400;500;600;700;800&family=Space+Grotesk:wght@500;600;700&display=swap" rel="stylesheet">
  <link rel="stylesheet" href="/assets/themes.css">
  <style>
    :root {
      --gp-primary: <?= e(cleanHexColor((string)($site['primary_color'] ?? '')) ?: $tMeta['primary']) ?>;
      --gp-accent: <?= e(cleanHexColor((string)($site['accent_color'] ?? '')) ?: $tMeta['accent']) ?>;
      <?= $tMeta['font'] === 'serif' ? '--gp-font: "Newsreader", Georgia, serif;' : '--gp-font: "Plus Jakarta Sans", -apple-system, sans-serif;' ?>
    }
    .al-ai-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 20px; margin-bottom: 24px; }
    .al-ai-card { background: var(--gp-bg, #fff); border: 1px solid var(--gp-border, #e2e8f0); border-top: 3px solid var(--gp-primary); border-radius: var(--gp-radius, 8px); padding: 24px; }
    .al-ai-card h3 { margin: 0 0 8px; font-size: 18px; }
    .al-ai-card p { margin: 0; font-size: 14px; color: var(--gp-muted, #475569); line-height: 1.6; }
    .al-ai-quote { margin: 0; padding: 20px 24px; background: var(--gp-surface, #f8fafc); border-left: 4px solid var(--gp-primary); border-radius: var(--gp-radius, 8px); font-size: 16px; font-style: italic; }
  </style>
</head>
<body class="theme-<?= e($themeSlug) ?>">
  <?php if ($justCreated): ?>
  <div class="gp-demo-ribbon" style="background:#0f766e;">
    <div class="gp-container gp-demo-ribbon-inner">
      <div class="gp-demo-ribbon-meta"><span class="gp-demo-dot"></span><span>Your free site <strong><?= e($activeSub) ?>.alates.org</strong> is now live with HTTPS!</span></div>
      <a href="/admin" style="color:#fff;font-weight:700;text-decoration:none;">Open Site Editor &rarr;</a>
    </div>
  </div>
  <?php endif; ?>

  <header class="gp-site-header">
    <div class="gp-container gp-header-inner">
      <a href="/" class="gp-brand">
        <img src="/assets/alates-logo.png" alt="<?= e($site['site_title']) ?>" class="gp-brand-logo">
        <span><?= e($site['site_title']) ?></span>
      </a>
      <nav class="gp-nav">
        <a href="#about">About</a>
        <a href="#articles">Articles</a>
        <a href="#contact">Contact</a>
        <a href="/admin">Manage Site</a>
      </nav>
    </div>
  </header>

  <main class="gp-main">
    <div class="gp-page-full">
      <section class="gp-block gp-hero gp-hero-split gp-align-left" style="background-color:<?= e(cleanHexColor((string)($site['accent_color'] ?? '')) ?: $tMeta['bg']) ?>;color:#ffffff;">
        <div class="gp-container gp-hero-wrap">
          <div class="gp-hero-inner">
            <?php if ($site['hero_badge']): ?><span class="gp-hero-badge"><?= e($site['hero_badge']) ?></span><?php endif; ?>
            <h1><?= e($site['hero_title']) ?></h1>
            <?php if ($site['hero_subtitle']): ?><div class="gp-hero-sub"><?= e($site['hero_subtitle']) ?></div><?php endif; ?>
            <div class="gp-hero-actions">
              <a class="gp-btn gp-btn-primary" href="#about"><?= e($site['cta_text']) ?></a>
              <a class="gp-btn gp-btn-ghost" href="/admin">Customize Site</a>
            </div>
          </div>
          <div class="gp-hero-media">
            <img src="<?= e($tMeta['hero_img']) ?>" alt="<?= e($site['site_title']) ?>">
            <div class="gp-hero-caption"><?= e($activeSub) ?>.alates.org &bull; <?= e($tMeta['name']) ?></div>
          </div>
        </div>
      </section>

      <?php if (trim((string)($site['sections_html'] ?? '')) !== ''): ?>
      <div id="highlights" class="gp-band gp-band-cards gp-band-odd">
        <div class="gp-container">
          <?= cleanSafeHTML((string)$site['sections_html']) ?>
        </div>
      </div>
      <?php endif; ?>

      <div id="about" class="gp-band gp-band-columns gp-band-even">
        <div class="gp-container">
          <div class="gp-columns gp-cols-2">
            <div class="gp-col">
              <h2 class="gp-heading">About <?= e($site['site_title']) ?></h2>
              <div class="gp-paragraph"><?= cleanSafeHTML($site['about_html']) ?></div>
            </div>
            <div class="gp-col">
              <div class="gp-contact-box" id="contact">
                <h2>Get in Touch</h2>
                <p class="gp-muted" style="margin-bottom:14px;">Hosted free on Alates Cloud Subdomains with wildcard Let's Encrypt HTTPS.</p>
                <?php if ($site['contact_email']): ?>
                  <p><strong>Email:</strong> <a href="mailto:<?= e($site['contact_email']) ?>"><?= e($site['contact_email']) ?></a></p>
                <?php endif; ?>
                <p style="margin:0;font-size:13.5px;color:var(--gp-muted);">Want your own free site like <strong><?= e($activeSub) ?>.alates.org</strong>? <a href="https://alates.org/register" style="color:var(--gp-primary);font-weight:700;">Register Free Subdomain &rarr;</a></p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div id="articles" class="gp-band gp-band-posts_feed gp-band-odd">
        <div class="gp-container">
          <section class="gp-block gp-posts-feed">
            <div class="gp-feed-header"><h2>Latest Publications</h2><a href="/admin">+ Publish Post</a></div>
            <?php if (!$posts): ?>
              <p class="gp-muted">No articles published yet. Visit <a href="/admin">/admin</a> to publish your first article.</p>
            <?php else: ?>
              <div class="gp-posts-grid">
                <?php foreach ($posts as $p): ?>
                <article class="gp-post-card">
                  <div class="gp-post-body">
                    <span class="gp-post-cat"><?= e($p['category']) ?></span>
                    <h3><a href="#articles"><?= e($p['title']) ?></a></h3>
                    <?php if ($p['excerpt']): ?><p><?= e($p['excerpt']) ?></p><?php endif; ?>
                    <div class="gp-post-meta"><?= e($site['site_title']) ?> &bull; <?= e(substr((string)$p['created_at'], 0, 10)) ?></div>
                  </div>
                </article>
                <?php endforeach; ?>
              </div>
            <?php endif; ?>
          </section>
        </div>
      </div>
    </div>
  </main>

  <footer class="gp-site-footer">
    <div class="gp-container gp-footer-grid">
      <div class="gp-footer-brand-col">
        <a href="/" class="gp-brand gp-footer-brand"><img src="/assets/alates-logo.png" alt="<?= e($site['site_title']) ?>" class="gp-brand-logo"><span><?= e($site['site_title']) ?></span></a>
        <p class="gp-footer-desc"><?= e($site['tagline']) ?></p>
      </div>
      <div class="gp-footer-links-col">
        <h4>Navigation</h4>
        <nav class="gp-footer-nav"><a href="#about">About</a><a href="#articles">Articles</a><a href="/admin">Manage Site</a></nav>
      </div>
      <div class="gp-footer-links-col">
        <h4>Alates Platform</h4>
        <nav class="gp-footer-nav"><a href="https://alates.org/">Alates Home</a><a href="https://alates.org/register">Create Free Site</a><a href="https://github.com/triandi30/alates">Open Source GitHub</a></nav>
      </div>
      <div class="gp-footer-meta-col">
        <h4>Free Hosting</h4>
        <p class="gp-footer-desc">Published on <strong><?= e($activeSub) ?>.alates.org</strong> via Alates Community Hosting.</p>
      </div>
    </div>
    <div class="gp-footer-bottom">
      <div class="gp-container gp-footer-bottom-inner">
        <div>&copy; 2026 <?= e($site['site_title']) ?></div>
        <div class="gp-footer-badge">Hosted Free with Alates CMS</div>
      </div>
    </div>
  </footer>
</body>
</html>
