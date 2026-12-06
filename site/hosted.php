<?php
declare(strict_types=1);

$isHttpsReq = (!empty($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off') || (($_SERVER['HTTP_X_FORWARDED_PROTO'] ?? '') === 'https');
$reqHost = strtolower(preg_replace('/:\d+$/', '', $_SERVER['HTTP_HOST'] ?? 'alates.org'));
$sessOpts = ['cookie_httponly' => true, 'cookie_samesite' => 'Lax'];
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
        active_plugins TEXT NOT NULL DEFAULT '',
        custom_css TEXT NOT NULL DEFAULT '',
        seo_description TEXT NOT NULL DEFAULT '',
        claude_api_key TEXT NOT NULL DEFAULT '',
        claude_model TEXT NOT NULL DEFAULT 'claude-sonnet-4-20250514',
        mcp_token TEXT NOT NULL DEFAULT '',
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
    CREATE TABLE IF NOT EXISTS site_messages (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        subdomain TEXT NOT NULL,
        sender_name TEXT NOT NULL,
        sender_email TEXT NOT NULL,
        message TEXT NOT NULL,
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
    );
");

$existingCols = [];
foreach ($pdo->query("PRAGMA table_info(sites)")->fetchAll(PDO::FETCH_ASSOC) as $colInfo) {
    $existingCols[(string)$colInfo['name']] = true;
}
foreach ([
    'primary_color' => "ALTER TABLE sites ADD COLUMN primary_color TEXT NOT NULL DEFAULT ''",
    'accent_color' => "ALTER TABLE sites ADD COLUMN accent_color TEXT NOT NULL DEFAULT ''",
    'sections_html' => "ALTER TABLE sites ADD COLUMN sections_html TEXT NOT NULL DEFAULT ''",
    'active_plugins' => "ALTER TABLE sites ADD COLUMN active_plugins TEXT NOT NULL DEFAULT ''",
    'custom_css' => "ALTER TABLE sites ADD COLUMN custom_css TEXT NOT NULL DEFAULT ''",
    'seo_description' => "ALTER TABLE sites ADD COLUMN seo_description TEXT NOT NULL DEFAULT ''",
    'claude_api_key' => "ALTER TABLE sites ADD COLUMN claude_api_key TEXT NOT NULL DEFAULT ''",
    'claude_model' => "ALTER TABLE sites ADD COLUMN claude_model TEXT NOT NULL DEFAULT 'claude-sonnet-4-20250514'",
    'mcp_token' => "ALTER TABLE sites ADD COLUMN mcp_token TEXT NOT NULL DEFAULT ''",
    'ai_last_prompt' => "ALTER TABLE sites ADD COLUMN ai_last_prompt TEXT NOT NULL DEFAULT ''",
] as $col => $sql) {
    if (!isset($existingCols[$col])) {
        $pdo->exec($sql);
    }
}

// Seed example showcase site triandi.alates.org if absent
$chk = $pdo->prepare("SELECT COUNT(*) FROM sites WHERE subdomain = 'triandi'");
$chk->execute();
if ((int)$chk->fetchColumn() === 0) {
    $seedPass = bin2hex(random_bytes(16));
    $pdo->prepare("
        INSERT INTO sites (subdomain, site_title, tagline, theme, hero_badge, hero_title, hero_subtitle, cta_text, cta_url, about_html, contact_email, owner_email, password_hash)
        VALUES ('triandi', 'Triandi Studio', 'Independent Digital Strategy & Software Craft', 'bisnis_agency', 'HOSTED FREE ON ALATES.ORG  •  TRIANDI.ALATES.ORG', 'Independent Digital Architecture & Product Advisory', 'Built and hosted free on Alates Cloud Subdomains with Sayap Visual Builder, Claude Studio AI, and 12 native plugins.', 'Contact Studio', '#contact', '<p>Welcome to <strong>triandi.alates.org</strong> — powered by full Alates CMS on a free subdomain.</p>', 'hello@alates.org', 'owner@alates.org', ?)
    ")->execute([password_hash($seedPass, PASSWORD_DEFAULT)]);
}

const RESERVED_SUBS = ['www', 'api', 'mail', 'ftp', 'cpanel', 'webmail', 'webdisk', 'whm', 'cpcalendars', 'cpcontacts', 'autodiscover', 'autoconfig', 'admin', 'root', 'demo', 'docs', 'blog', 'cdn', 'static', 'assets', 'downloads', 'hosted_uploads', 'register', 'telemetry', 'ns1', 'ns2', 'localhost'];

const THEMES = [
    'bisnis_agency' => ['name' => 'Conseil BizPro', 'cat' => 'Business & Advisory', 'primary' => '#c84b31', 'accent' => '#0f2421', 'bg' => '#0f2421', 'hero_img' => '/assets/demos/hero-conseil.jpg', 'font' => 'system'],
    'conference_pro' => ['name' => 'Eventix Summit Pro', 'cat' => 'Conference & Events', 'primary' => '#5b21b6', 'accent' => '#0a0a12', 'bg' => '#0a0a12', 'hero_img' => '/assets/demos/hero-conference.jpg', 'font' => 'system'],
    'berita_news' => ['name' => 'WartaPress Magazine', 'cat' => 'News & Magazine', 'primary' => '#b91c1c', 'accent' => '#111827', 'bg' => '#111827', 'hero_img' => '/assets/demos/hero-news.jpg', 'font' => 'serif'],
    'perusahaan_corp' => ['name' => 'Korpora Enterprise', 'cat' => 'Corporate Profile', 'primary' => '#0369a1', 'accent' => '#0a192f', 'bg' => '#0a192f', 'hero_img' => '/assets/demos/hero-corporate.jpg', 'font' => 'system'],
    'pendidikan_edu' => ['name' => 'Akademika Edu Pro', 'cat' => 'Education & Academy', 'primary' => '#b4832c', 'accent' => '#0c3532', 'bg' => '#0c3532', 'hero_img' => '/assets/demos/hero-campus.jpg', 'font' => 'serif'],
    'modern_saas' => ['name' => 'Modern SaaS', 'cat' => 'Startup & Product', 'primary' => '#ea580c', 'accent' => '#111827', 'bg' => '#111827', 'hero_img' => '/assets/demos/article-tech.jpg', 'font' => 'system'],
];

require_once __DIR__ . '/hosted_lib/themes.php';
require_once __DIR__ . '/hosted_lib/store.php';
require_once __DIR__ . '/hosted_lib/renderer.php';
require_once __DIR__ . '/hosted_lib/api.php';

function e(string $s): string { return htmlspecialchars($s, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8'); }
function cleanHexColor(string $hex): string { $hex = trim($hex); return preg_match('/^#[0-9a-fA-F]{6}$/', $hex) ? strtolower($hex) : ''; }
function extractClaudeJSON(string $raw): ?array {
    $raw = trim($raw);
    if (preg_match('/```(?:json)?\s*(\{.*\})\s*```/is', $raw, $m)) $raw = $m[1];
    elseif (($f = strpos($raw, '{')) !== false && ($l = strrpos($raw, '}')) !== false && $l > $f) $raw = substr($raw, $f, $l - $f + 1);
    $dec = json_decode($raw, true);
    return is_array($dec) ? $dec : null;
}
function resolvePlatformClaudeKey(string $storeDir, string $siteKey): string {
    if (trim($siteKey) !== '') return trim($siteKey);
    $envKey = trim((string)(getenv('ANTHROPIC_API_KEY') ?: ''));
    if ($envKey !== '') return $envKey;
    return is_file($storeDir . '/.claude_key') ? trim((string)@file_get_contents($storeDir . '/.claude_key')) : '';
}
function validSubdomain(string $s): bool {
    $s = strtolower(trim($s));
    return !in_array($s, RESERVED_SUBS, true) && (bool)preg_match('/^[a-z0-9](?:[a-z0-9-]{1,28}[a-z0-9])?$/', $s);
}

$host = strtolower(preg_replace('/:\d+$/', '', $_SERVER['HTTP_HOST'] ?? 'alates.org'));
$reqUri = parse_url($_SERVER['REQUEST_URI'] ?? '/', PHP_URL_PATH) ?: '/';
$method = $_SERVER['REQUEST_METHOD'] ?? 'GET';
$action = $_GET['action'] ?? '';

$activeSub = '';
if (preg_match('/^([a-z0-9-]+)\.alates\.org$/', $host, $m) && $m[1] !== 'www') {
    $activeSub = $m[1];
}

// Subdomain Availability Check
if (isset($_GET['check'])) {
    header('Content-Type: application/json; charset=utf-8');
    $cand = strtolower(trim((string)$_GET['check']));
    if (!validSubdomain($cand)) {
        echo json_encode(['available' => false, 'reason' => 'Use 3–30 lowercase letters, numbers, or hyphens.']);
        exit;
    }
    $st = $pdo->prepare("SELECT 1 FROM sites WHERE subdomain = ?");
    $st->execute([$cand]);
    $exists = (bool)$st->fetchColumn();
    echo json_encode(['available' => !$exists, 'reason' => $exists ? 'Subdomain already taken.' : ($cand . '.alates.org is available!')]);
    exit;
}

// =========================================================================
// ROUTE 0: REMOTE CLAUDE MCP SERVER ON ALATES.ORG (/mcp)
// =========================================================================
if ($activeSub === '' && ($action === 'mcp' || preg_match('#^/mcp/?$#', $reqUri))) {
    header('Content-Type: application/json; charset=utf-8');
    if ($method === 'GET') {
        echo json_encode(['name' => 'alates-studio-mcp', 'version' => '1.0.0', 'protocol' => '2024-11-05', 'plugin_download' => 'https://alates.org/downloads/alates-studio-plugin.zip']);
        exit;
    }
    $req = json_decode((string)file_get_contents('php://input'), true);
    if (!is_array($req) || empty($req['method'])) apiJsonErr(400, 'Parse error');
    $id = $req['id'] ?? null;
    $rpcMethod = (string)$req['method'];
    $params = is_array($req['params'] ?? null) ? $req['params'] : [];

    if ($rpcMethod === 'initialize') {
        echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['protocolVersion' => '2024-11-05', 'capabilities' => ['tools' => new stdClass()], 'serverInfo' => ['name' => 'alates-studio-mcp', 'version' => '1.0.0']]]);
        exit;
    }
    if ($rpcMethod === 'notifications/initialized') {
        echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => new stdClass()]);
        exit;
    }
    if ($rpcMethod === 'tools/list') {
        echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['tools' => [
            ['name' => 'alates_list_plugins', 'description' => 'List all 12 native free Alates CMS plugins and their slugs.', 'inputSchema' => ['type' => 'object', 'properties' => new stdClass()]],
            ['name' => 'alates_list_themes', 'description' => 'List available Alates visual themes.', 'inputSchema' => ['type' => 'object', 'properties' => new stdClass()]],
            ['name' => 'alates_apply_site_design', 'description' => 'Publish a full Sayap or hosted site design directly to *.alates.org.', 'inputSchema' => ['type' => 'object', 'required' => ['subdomain', 'mcp_token', 'design'], 'properties' => ['subdomain' => ['type' => 'string'], 'mcp_token' => ['type' => 'string'], 'design' => ['type' => 'object']]]],
            ['name' => 'alates_toggle_plugin', 'description' => 'Enable or disable any of the 12 native Alates plugins on a hosted subdomain.', 'inputSchema' => ['type' => 'object', 'required' => ['subdomain', 'mcp_token', 'slug', 'active'], 'properties' => ['subdomain' => ['type' => 'string'], 'mcp_token' => ['type' => 'string'], 'slug' => ['type' => 'string'], 'active' => ['type' => 'boolean']]]],
        ]]]);
        exit;
    }
    if ($rpcMethod === 'tools/call') {
        $tool = (string)($params['name'] ?? '');
        $args = is_array($params['arguments'] ?? null) ? $params['arguments'] : [];
        if ($tool === 'alates_list_plugins') {
            echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['content' => [['type' => 'text', 'text' => json_encode(HOSTED_NATIVE_PLUGINS, JSON_PRETTY_PRINT)]]]]);
            exit;
        }
        if ($tool === 'alates_list_themes') {
            echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['content' => [['type' => 'text', 'text' => json_encode(hostedAvailableThemes(''), JSON_PRETTY_PRINT)]]]]);
            exit;
        }
        if ($tool === 'alates_apply_site_design' || $tool === 'alates_toggle_plugin') {
            $sub = strtolower(trim((string)($args['subdomain'] ?? '')));
            $tok = trim((string)($args['mcp_token'] ?? ''));
            $st = $pdo->prepare("SELECT * FROM sites WHERE subdomain=?");
            $st->execute([$sub]);
            $tSite = $st->fetch(PDO::FETCH_ASSOC);
            if (!$tSite || trim((string)($tSite['mcp_token'] ?? '')) === '' || !hash_equals((string)$tSite['mcp_token'], $tok)) {
                echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['isError' => true, 'content' => [['type' => 'text', 'text' => 'Unauthorized: invalid subdomain or mcp_token']]]]);
                exit;
            }
            cmsEnsureInitialized($pdo, $tSite);
            if ($tool === 'alates_toggle_plugin') {
                $slug = trim((string)($args['slug'] ?? ''));
                if (!isset(HOSTED_NATIVE_PLUGINS[$slug])) {
                    echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['isError' => true, 'content' => [['type' => 'text', 'text' => 'Unknown plugin: ' . $slug]]]]);
                    exit;
                }
                $ps = cmsGetActivePlugins($pdo, $sub);
                $ps[$slug] = !empty($args['active']);
                cmsSaveActivePlugins($pdo, $sub, $ps);
                echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['content' => [['type' => 'text', 'text' => $slug . ' is now ' . ($ps[$slug] ? 'active' : 'inactive') . ' on ' . $sub . '.alates.org']]]]);
                exit;
            }
            $design = is_array($args['design'] ?? null) ? $args['design'] : [];
            if (!empty($design['blocks']) && is_array($design['blocks'])) {
                $saved = cmsSaveGeneratedSayap($pdo, $sub, 1, $design, 'page', 'published');
                echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['content' => [['type' => 'text', 'text' => 'Published Sayap page "' . ($saved['title'] ?? 'Page') . '" at https://' . $sub . '.alates.org/' . ($saved['slug'] ?? '')]]]]);
                exit;
            }
            $set = cmsGetSettings($pdo, $sub);
            if (!empty($design['site_title'])) $set['site_title'] = (string)$design['site_title'];
            if (!empty($design['tagline'])) $set['site_tagline'] = (string)$design['tagline'];
            if (!empty($design['theme'])) $set['active_theme'] = (string)$design['theme'];
            if (!empty($design['primary_color'])) $set['primary_color'] = (string)$design['primary_color'];
            if (!empty($design['accent_color'])) $set['accent_color'] = (string)$design['accent_color'];
            cmsSaveSettings($pdo, $sub, $set);
            $home = cmsGetHomepage($pdo, $sub);
            $blocks = [
                ['id' => 'mcp_hero', 'type' => 'hero', 'props' => ['badge' => (string)($design['hero_badge'] ?? 'ALATES'), 'title' => (string)($design['hero_title'] ?? $set['site_title']), 'subtitle' => (string)($design['hero_subtitle'] ?? $set['site_tagline']), 'buttonText' => (string)($design['cta_text'] ?? 'Get Started'), 'buttonUrl' => '#contact', 'bgColor' => $set['accent_color'], 'textColor' => '#ffffff', 'align' => 'left']],
            ];
            if (!empty($design['sections_html'])) $blocks[] = ['id' => 'mcp_sec', 'type' => 'html', 'props' => ['html' => (string)$design['sections_html']]];
            if (!empty($design['about_html'])) $blocks[] = ['id' => 'mcp_ab', 'type' => 'paragraph', 'props' => ['html' => (string)$design['about_html'], 'align' => 'left']];
            $blocks[] = ['id' => 'mcp_feed', 'type' => 'posts_feed', 'props' => ['heading' => 'Latest Articles', 'limit' => 3]];
            $blocks[] = ['id' => 'mcp_ct', 'type' => 'contact_form', 'props' => ['heading' => 'Contact Us', 'buttonText' => 'Send Message']];
            cmsSaveContent($pdo, $sub, ['id' => $home['id'] ?? 0, 'type' => 'page', 'status' => 'published', 'title' => 'Home', 'slug' => 'home', 'blocks' => $blocks, 'is_homepage' => true]);
            echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'result' => ['content' => [['type' => 'text', 'text' => 'Updated live homepage on https://' . $sub . '.alates.org/']]]]);
            exit;
        }
    }
    echo json_encode(['jsonrpc' => '2.0', 'id' => $id, 'error' => ['code' => -32601, 'message' => 'Method not found']]);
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

    if ($method === 'POST') {
        $sub = $old['subdomain'];
        $title = $old['site_title'];
        $tag = $old['tagline'] ?: 'Published free on Alates';
        $theme = isset(THEMES[$old['theme']]) ? $old['theme'] : 'bisnis_agency';
        $email = $old['owner_email'];
        $pass = (string)($_POST['password'] ?? '');

        if (!validSubdomain($sub)) {
            $err = 'Invalid or reserved subdomain. Choose 3–30 lowercase letters, digits, or hyphens.';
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
                $err = e($sub) . '.alates.org is already registered. Pick another subdomain.';
            } else {
                $tMeta = THEMES[$theme];
                $hash = password_hash($pass, PASSWORD_DEFAULT);
                $pdo->prepare("
                    INSERT INTO sites (subdomain, site_title, tagline, theme, hero_badge, hero_title, hero_subtitle, cta_text, cta_url, about_html, contact_email, owner_email, password_hash)
                    VALUES (:sub, :title, :tag, :theme, :badge, :htitle, :hsub, 'Explore Blog', '#contact', :about, :cemail, :oemail, :phash)
                ")->execute([
                    ':sub' => $sub, ':title' => $title, ':tag' => $tag, ':theme' => $theme,
                    ':badge' => strtoupper($tMeta['cat']) . '  •  HOSTED ON ALATES',
                    ':htitle' => $title, ':hsub' => $tag,
                    ':about' => '<p>Welcome to <strong>' . htmlspecialchars($title) . '</strong>. Open <a href="/admin">/admin</a> anytime to edit visually with Sayap Visual Builder + TinyMCE 6.</p>',
                    ':cemail' => $email, ':oemail' => $email, ':phash' => $hash,
                ]);
                $sRow = $pdo->prepare("SELECT * FROM sites WHERE subdomain=?");
                $sRow->execute([$sub]);
                $newSite = $sRow->fetch(PDO::FETCH_ASSOC);
                if ($newSite) {
                    cmsEnsureInitialized($pdo, $newSite);
                }
                $_SESSION['alates_site_auth'] = $sub;
                $_SESSION['site_auth_' . $sub] = $sub;
                header('Location: https://' . $sub . '.alates.org/admin#ai-designer');
                exit;
            }
        }
    }
    ?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Create Your Free Website — Alates Cloud Hosting</title>
  <link rel="icon" href="/assets/alates-logo.png">
  <link rel="stylesheet" href="/styles.css">
  <style>
    .reg-wrap { padding: 54px 0 80px; background: var(--wp-surface); min-height: calc(100vh - 140px); }
    .reg-grid { display: grid; grid-template-columns: 1.05fr 0.95fr; gap: 40px; align-items: start; }
    .reg-card { background: #fff; border: 1px solid var(--wp-border); border-radius: 10px; padding: 32px; box-shadow: 0 12px 32px rgba(16,21,23,0.06); }
    .reg-field { margin-bottom: 18px; }
    .reg-field label { display: block; font-size: 13px; font-weight: 700; margin-bottom: 6px; color: var(--wp-ink); }
    .reg-input, .reg-select { width: 100%; padding: 10px 12px; border: 1px solid #cbd5e1; border-radius: 6px; font-size: 14.5px; font-family: inherit; }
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
      <nav class="al-nav"><a href="/#features">Features</a><a href="/#themes">Themes</a><a href="https://triandi.alates.org" target="_blank">Example: triandi.alates.org</a></nav>
      <div class="al-header-cta"><a href="/" class="al-btn al-btn-outline al-btn-sm">&larr; Back to Home</a></div>
    </div>
  </header>
  <main class="reg-wrap">
    <div class="al-container reg-grid">
      <div class="reg-card">
        <span class="al-eyebrow">FREE COMMUNITY HOSTING</span>
        <h1 style="font-size:32px;margin-bottom:8px;">Launch your own <code>.alates.org</code> website</h1>
        <p style="color:var(--wp-muted);margin:0 0 24px;font-size:14.5px;">Full Alates CMS Dashboard, Sayap Visual Builder + TinyMCE 6, 12 Native Plugins, and Claude Studio AI — 100% free with HTTPS SSL.</p>
        <?php if ($err !== ''): ?><div class="reg-err"><?= $err ?></div><?php endif; ?>
        <form method="POST" action="/register">
          <div class="reg-field">
            <label for="subInput">Choose Your Free Subdomain</label>
            <div class="sub-group"><input class="reg-input" id="subInput" name="subdomain" value="<?= e($old['subdomain']) ?>" placeholder="yourname" pattern="[a-z0-9-]{3,30}" required><span class="sub-suffix">.alates.org</span></div>
            <div class="sub-hint" id="subHint" style="color:var(--wp-muted);">Example: <strong>triandi.alates.org</strong></div>
          </div>
          <div class="reg-field"><label for="siteTitle">Site Title</label><input class="reg-input" id="siteTitle" name="site_title" value="<?= e($old['site_title']) ?>" placeholder="e.g. Budi Digital Studio" required></div>
          <div class="reg-field"><label for="siteTagline">Tagline / Short Description</label><input class="reg-input" id="siteTagline" name="tagline" value="<?= e($old['tagline']) ?>" placeholder="Portfolio, consulting, or journal"></div>
          <div class="reg-field"><label for="siteTheme">Starter Theme</label>
            <select class="reg-select" id="siteTheme" name="theme">
              <?php foreach (THEMES as $slug => $meta): ?><option value="<?= e($slug) ?>" <?= $old['theme'] === $slug ? 'selected' : '' ?>><?= e($meta['name']) ?> (<?= e($meta['cat']) ?>)</option><?php endforeach; ?>
            </select>
          </div>
          <div class="reg-field"><label for="ownerEmail">Admin Email</label><input class="reg-input" id="ownerEmail" type="email" name="owner_email" value="<?= e($old['owner_email']) ?>" placeholder="you@example.com" required></div>
          <div class="reg-field"><label for="ownerPass">Admin Password (min. 6 characters)</label><input class="reg-input" id="ownerPass" type="password" name="password" minlength="6" required></div>
          <button type="submit" class="al-btn al-btn-primary" style="width:100%;">Create Free Website Now</button>
        </form>
      </div>
      <div>
        <div class="reg-card" style="margin-bottom:20px;">
          <h3 style="margin-bottom:10px;">Same Full CMS as the Open-Source Download</h3>
          <p style="font-size:14px;color:var(--wp-muted);margin:0 0 16px;">Every free site gets the exact same Alates Dashboard, Sayap Visual Builder (20+ blocks + TinyMCE 6), Media Library, Menus, Widgets, 12 Native Plugins, and Claude Studio AI.</p>
          <a href="https://triandi.alates.org/" target="_blank" class="al-btn al-btn-dark al-btn-sm">Visit triandi.alates.org &nearr;</a>
        </div>
        <div class="reg-card">
          <h3 style="margin-bottom:10px;">Included For Free</h3>
          <ul style="margin:0;padding-left:18px;font-size:14px;color:var(--wp-muted);line-height:1.8;">
            <li>Instant subdomain <code>yourname.alates.org</code> + HTTPS SSL</li>
            <li>Full <strong>Sayap Visual Page Builder</strong> + <strong>TinyMCE 6</strong></li>
            <li><strong>Claude Studio AI Plugin</strong> &amp; 11 other built-in plugins</li>
            <li>Media Library, Menus, Widgets &amp; Ad Slots, Customizer</li>
            <li>Switchable 8 flagship themes with 1-click Demo Import</li>
          </ul>
        </div>
      </div>
    </div>
  </main>
  <script>
    const subInput = document.getElementById('subInput'), subHint = document.getElementById('subHint'); let timer;
    subInput.addEventListener('input', () => {
      subInput.value = subInput.value.toLowerCase().replace(/[^a-z0-9-]/g, '');
      const val = subInput.value.trim(); clearTimeout(timer);
      if (val.length < 3) { subHint.textContent = 'Enter at least 3 characters.'; return; }
      timer = setTimeout(async () => {
        try { const r = await fetch('/register?check=' + encodeURIComponent(val)); const d = await r.json(); subHint.textContent = d.reason; subHint.style.color = d.available ? '#15803d' : '#b91c1c'; } catch (_) {}
      }, 280);
    });
  </script>
</body>
</html>
<?php
    exit;
}

// =========================================================================
// ROUTE 2: HOSTED SUBDOMAIN SITE (*.alates.org) — FULL ALATES CMS PARITY
// =========================================================================
if ($activeSub === '') { http_response_code(404); echo 'Not found'; exit; }

$stmt = $pdo->prepare("SELECT * FROM sites WHERE subdomain = ?");
$stmt->execute([$activeSub]);
$site = $stmt->fetch(PDO::FETCH_ASSOC);

if (!$site) {
    http_response_code(404);
    echo '<!DOCTYPE html><html><head><meta charset="utf-8"><title>' . e($activeSub) . '.alates.org — Available</title><link rel="stylesheet" href="/styles.css"></head><body style="background:#f6f7f7;display:grid;place-items:center;min-height:100vh;padding:24px;"><div style="background:#fff;border:1px solid #dcdcde;border-radius:10px;padding:36px;max-width:480px;text-align:center;"><img src="/assets/alates-logo.png" alt="Alates" style="height:44px;margin-bottom:14px;"><h1 style="font-size:24px;margin-bottom:8px;"><code>' . e($activeSub) . '.alates.org</code> is available!</h1><p style="color:#50575e;font-size:14.5px;margin-bottom:22px;">Claim it free and get the full Alates CMS dashboard + Sayap Builder.</p><a href="https://alates.org/register" class="al-btn al-btn-primary">Claim ' . e($activeSub) . '.alates.org</a></div></body></html>';
    exit;
}

cmsEnsureInitialized($pdo, $site);
$pluginsState = cmsGetActivePlugins($pdo, $activeSub);
$settings = cmsGetSettings($pdo, $activeSub);
$seoSettings = cmsGetSEOSettings($pdo, $activeSub);

if (!empty($pluginsState['security-headers'])) {
    header('X-Content-Type-Options: nosniff');
    header('X-Frame-Options: SAMEORIGIN');
    header('Referrer-Policy: strict-origin-when-cross-origin');
    header('Permissions-Policy: camera=(), microphone=(), geolocation=()');
}

// API Dispatch (/api/*)
if (strpos($reqUri, '/api/') === 0) {
    dispatchHostedAPI($pdo, $site, $activeSub, $reqUri, $method, $storeDir);
    exit;
}

// RSS 2.0 Feed (/feed, /rss.xml)
if (preg_match('#^/(?:feed|rss\.xml)/?$#', $reqUri)) {
    if (empty($pluginsState['rss-feed'])) { http_response_code(404); exit('Feed disabled'); }
    $posts = cmsListContents($pdo, $activeSub, 'post', 'published', '', 30);
    $base = rtrim((string)($seoSettings['canonical_base_url'] ?: 'https://' . $activeSub . '.alates.org'), '/');
    header('Content-Type: application/rss+xml; charset=utf-8');
    echo "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<rss version=\"2.0\"><channel>\n";
    echo "<title>" . htmlspecialchars($settings['site_title'], ENT_XML1, 'UTF-8') . "</title>\n<link>{$base}/</link>\n";
    echo "<description>" . htmlspecialchars((string)($seoSettings['default_description'] ?: $settings['site_tagline']), ENT_XML1, 'UTF-8') . "</description>\n";
    foreach ($posts as $p) {
        $lnk = $base . '/post/' . $p['slug'];
        echo "<item><title>" . htmlspecialchars($p['title'], ENT_XML1, 'UTF-8') . "</title><link>{$lnk}</link><guid>{$lnk}</guid><pubDate>" . gmdate('D, d M Y H:i:s +0000', strtotime($p['created_at']) ?: time()) . "</pubDate><description>" . htmlspecialchars(strip_tags($p['excerpt'] ?: $p['title']), ENT_XML1, 'UTF-8') . "</description></item>\n";
    }
    echo "</channel></rss>";
    exit;
}

// XML Sitemap & Robots.txt
if (preg_match('#^/sitemap\.xml$#', $reqUri)) {
    if (empty($pluginsState['seo-sitemap'])) { http_response_code(404); exit; }
    $base = 'https://' . $activeSub . '.alates.org';
    header('Content-Type: application/xml; charset=utf-8');
    echo "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n";
    echo "  <url><loc>{$base}/</loc><priority>1.0</priority></url>\n  <url><loc>{$base}/blog</loc><priority>0.8</priority></url>\n";
    foreach (cmsListContents($pdo, $activeSub, 'page', 'published') as $pg) {
        if (!$pg['is_homepage']) echo "  <url><loc>{$base}/" . e($pg['slug']) . "</loc></url>\n";
    }
    foreach (cmsListContents($pdo, $activeSub, 'post', 'published') as $pt) {
        echo "  <url><loc>{$base}/post/" . e($pt['slug']) . "</loc></url>\n";
    }
    echo "</urlset>";
    exit;
}
if (preg_match('#^/robots\.txt$#', $reqUri)) {
    header('Content-Type: text/plain; charset=utf-8');
    echo "User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /al-admin\n";
    if (!empty($pluginsState['seo-sitemap'])) echo "Sitemap: https://{$activeSub}.alates.org/sitemap.xml\n";
    exit;
}

// Logout
if (preg_match('#^/(?:al-logout|admin\?logout=1)/?$#', $reqUri) || isset($_GET['logout'])) {
    unset($_SESSION['site_auth_' . $activeSub], $_SESSION['site_uid_' . $activeSub]);
    if (($_SESSION['alates_site_auth'] ?? '') === $activeSub) unset($_SESSION['alates_site_auth']);
    header('Location: /admin');
    exit;
}

// Unified Admin / Login (/admin, /al-admin, /al-login)
if (preg_match('#^/(?:admin|al-admin|al-login)/?$#', $reqUri)) {
    $authErr = '';
    $user = apiCurrentUser($pdo, $activeSub);
    if (!$user && $method === 'POST') {
        $ident = trim((string)($_POST['login_email'] ?? $_POST['username'] ?? ''));
        $pw = (string)($_POST['login_pass'] ?? $_POST['password'] ?? '');
        $uSt = $pdo->prepare("SELECT * FROM cms_users WHERE subdomain=? AND (lower(email)=lower(?) OR lower(username)=lower(?)) LIMIT 1");
        $uSt->execute([$activeSub, $ident, $ident]);
        $matched = $uSt->fetch(PDO::FETCH_ASSOC);
        if ($matched && password_verify($pw, (string)$matched['password_hash'])) {
            $_SESSION['site_auth_' . $activeSub] = $activeSub;
            $_SESSION['site_uid_' . $activeSub] = (int)$matched['id'];
            $user = apiCurrentUser($pdo, $activeSub);
        } else {
            $authErr = 'Invalid username/email or password.';
        }
    }

    if (!$user) {
        ?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Log In &lsaquo; <?= e($settings['site_title']) ?> — Alates</title>
  <link rel="icon" href="/static/img/alates-logo.png">
  <link rel="stylesheet" href="/static/css/admin.css">
</head>
<body class="gp-auth-body">
  <div class="gp-auth-card">
    <div class="gp-auth-logo"><img src="/static/img/alates-logo.png" alt="Alates" style="height:42px;margin-bottom:8px;"></div>
    <h1><?= e($settings['site_title']) ?></h1>
    <p class="gp-auth-sub">Sign in to Alates Admin (<code><?= e($activeSub) ?>.alates.org</code>)</p>
    <?php if ($authErr): ?><div class="gp-alert gp-alert-error"><?= e($authErr) ?></div><?php endif; ?>
    <form method="POST" action="/admin" class="gp-form">
      <label>Username or Email<input type="text" name="login_email" required autofocus placeholder="<?= e($activeSub) ?> or email"></label>
      <label>Password<input type="password" name="login_pass" required placeholder="••••••••"></label>
      <button type="submit" class="gp-btn gp-btn-primary gp-btn-full">Log In</button>
    </form>
    <p class="gp-auth-foot"><a href="/">&larr; Back to <?= e($settings['site_title']) ?></a></p>
  </div>
</body>
</html>
<?php
        exit;
    }

    // Serve EXACT same Alates Admin SPA template structure
    ?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Alates Admin &lsaquo; <?= e($settings['site_title']) ?></title>
  <link rel="icon" href="/static/img/alates-logo.png">
  <link rel="stylesheet" href="/static/css/admin.css">
</head>
<body>
  <div class="gp-shell" id="gpShell">
    <header class="gp-topbar">
      <div class="gp-topbar-left">
        <a href="#dashboard" class="gp-topbar-logo">
          <img src="/static/img/alates-logo.png" alt="Alates" style="height:28px;width:auto;">
          <span id="topSiteTitle"><?= e($settings['site_title']) ?></span>
        </a>
        <a href="/" target="_blank" class="gp-topbar-visit">Visit Site &#8599;</a>
      </div>
      <div class="gp-topbar-right">
        <button class="gp-btn gp-btn-sm gp-btn-primary" onclick="GP.openNewEditor('page')">+ New Page</button>
        <button class="gp-btn gp-btn-sm gp-btn-ghost" onclick="GP.openNewEditor('post')">+ New Post</button>
        <span class="gp-user-pill">Hi, <?= e((string)$user['display_name']) ?></span>
        <form method="POST" action="/al-logout" style="display:inline;"><button type="submit" class="gp-btn gp-btn-sm gp-btn-ghost">Log Out</button></form>
      </div>
    </header>
    <div class="gp-body">
      <aside class="gp-sidebar" id="gpSidebar">
        <nav class="gp-menu">
          <a href="#dashboard" data-route="dashboard" class="gp-menu-item active"><span class="gp-ico">🏠</span> Dashboard</a>
          <div class="gp-menu-sep">Content</div>
          <a href="#posts" data-route="posts" class="gp-menu-item"><span class="gp-ico">📝</span> Posts</a>
          <a href="#categories" data-route="categories" class="gp-menu-item"><span class="gp-ico">🏷️</span> Categories</a>
          <a href="#pages" data-route="pages" class="gp-menu-item"><span class="gp-ico">📄</span> Pages</a>
          <a href="#media" data-route="media" class="gp-menu-item"><span class="gp-ico">🖼️</span> Media Library</a>
          <div class="gp-menu-sep">Design &amp; Extend</div>
          <a href="#themes" data-route="themes" class="gp-menu-item"><span class="gp-ico">🎨</span> Themes &amp; Customizer</a>
          <a href="#widgets" data-route="widgets" class="gp-menu-item"><span class="gp-ico">🧩</span> Widgets &amp; Ads</a>
          <a href="#menus" data-route="menus" class="gp-menu-item"><span class="gp-ico">🧭</span> Menus</a>
          <a href="#plugins" data-route="plugins" class="gp-menu-item"><span class="gp-ico">🔌</span> Plugins</a>
          <a href="#seo" data-route="seo" class="gp-menu-item"><span class="gp-ico">🔍</span> SEO Pro</a>
          <a href="#ai-designer" data-route="ai-designer" class="gp-menu-item"><span class="gp-ico">✨</span> Claude AI Designer</a>
          <div class="gp-menu-sep">System</div>
          <a href="#inbox" data-route="inbox" class="gp-menu-item"><span class="gp-ico">✉️</span> Form Inbox</a>
          <a href="#users" data-route="users" class="gp-menu-item"><span class="gp-ico">👥</span> Users</a>
          <a href="#settings" data-route="settings" class="gp-menu-item"><span class="gp-ico">⚙️</span> Settings</a>
        </nav>
      </aside>
      <main class="gp-workspace" id="gpWorkspace"><div class="gp-loading">Loading Alates...</div></main>
    </div>
  </div>
  <div class="gp-builder-overlay" id="gpBuilderOverlay" hidden>
    <div class="el-workspace">
      <aside class="el-panel">
        <div class="el-panel-header">
          <button class="el-icon-btn" onclick="GPBuilder.close()" title="Exit to Dashboard">☰</button>
          <div class="el-panel-title"><span class="el-logo-badge">S</span><span>Alates Sayap</span></div>
          <button class="el-icon-btn" onclick="GPBuilder.showWidgets()" title="All Widgets">⊞</button>
        </div>
        <div class="el-doc-bar"><input id="bTitleInput" class="el-title-input" type="text" placeholder="Page or Post Title..." oninput="GPBuilder.updateSEOCheck()"><span id="bTypeBadge" class="gp-badge">PAGE</span></div>
        <div class="el-panel-body" id="elPanelBody"></div>
        <div class="el-panel-footer">
          <div class="el-footer-tools">
            <button type="button" id="elBtnSettings" onclick="GPBuilder.showDocSettings()" title="Page &amp; SEO Settings">⚙️</button>
            <button type="button" id="elBtnNav" onclick="GPBuilder.toggleNavigator()" title="Navigator Layer Tree">🧭</button>
            <button type="button" id="elBtnUndo" onclick="GPBuilder.undo()" title="Undo">↶</button>
            <button type="button" id="elBtnRedo" onclick="GPBuilder.redo()" title="Redo">↷</button>
            <button type="button" data-vp="desktop" class="vp-btn active" onclick="GPBuilder.setViewport('desktop', this)">🖥️</button>
            <button type="button" data-vp="tablet" class="vp-btn" onclick="GPBuilder.setViewport('tablet', this)">📱</button>
            <button type="button" data-vp="mobile" class="vp-btn" onclick="GPBuilder.setViewport('mobile', this)">📲</button>
            <a id="bPreviewLink" href="#" target="_blank" title="Preview Live" hidden>👁️</a>
          </div>
          <div class="el-footer-save"><select id="bStatusSelect" class="el-status-select"><option value="draft">Draft</option><option value="published">Published</option></select><button class="el-publish-btn" id="bSaveBtn" onclick="GPBuilder.save()">PUBLISH</button></div>
        </div>
      </aside>
      <section class="gp-builder-canvas-wrap"><div class="gp-builder-canvas vp-desktop" id="bCanvas"></div></section>
      <aside class="el-navigator" id="elNavigator" hidden><div class="el-nav-head"><span>🧭 Navigator</span><button type="button" onclick="GPBuilder.toggleNavigator()">✕</button></div><div class="el-nav-body" id="elNavigatorBody"></div></aside>
    </div>
  </div>
  <div class="gp-modal-backdrop" id="elTemplatesModal" hidden><div class="gp-modal"><div class="gp-modal-head"><h3>📁 Sayap Templates Library</h3><button class="gp-btn gp-btn-sm gp-btn-secondary" onclick="GPBuilder.closeTemplates()">✕</button></div><div class="gp-modal-body" id="elTemplatesBody"></div></div></div>
  <div class="gp-modal-backdrop" id="gpThemeDetailsModal" hidden><div class="gp-modal"><div class="gp-modal-head"><h3 id="themeDetailsTitle">Theme Details</h3><button class="gp-btn gp-btn-sm gp-btn-secondary" onclick="GP.closeThemeDetails()">✕</button></div><div class="gp-modal-body" id="themeDetailsBody"></div></div></div>
  <div class="gp-modal-backdrop" id="gpThemeDemoModal" hidden>
    <div class="gp-modal gp-demo-modal">
      <div class="gp-modal-head" style="background:#1d2327;color:#fff;">
        <div style="display:flex;align-items:center;gap:12px;flex-wrap:wrap;"><h3 id="demoModalTitle" style="margin:0;font-size:15px;">Theme Live Demo</h3><div class="gp-viewport-switch"><button type="button" class="demo-vp active" onclick="GP.setDemoViewport('100%', this)">🖥️</button><button type="button" class="demo-vp" onclick="GP.setDemoViewport('768px', this)">📱</button><button type="button" class="demo-vp" onclick="GP.setDemoViewport('390px', this)">📲</button></div></div>
        <div style="display:flex;align-items:center;gap:8px;flex-wrap:wrap;"><a id="demoOpenTab" href="#" target="_blank" class="gp-btn gp-btn-sm gp-btn-ghost">Open in New Tab &#8599;</a><button id="demoActivateBtn" type="button" class="gp-btn gp-btn-sm gp-btn-primary">Activate Theme</button><button id="demoImportBtn" type="button" class="gp-btn gp-btn-sm" style="background:#39b54a;color:#fff;">Activate + Demo Layout</button><button type="button" class="gp-btn gp-btn-sm gp-btn-ghost" onclick="GP.closeThemeDemo()">✕ Close</button></div>
      </div>
      <div class="gp-demo-frame-wrap"><iframe id="demoIframe" class="gp-demo-iframe" src="about:blank" title="Theme Live Demo"></iframe></div>
    </div>
  </div>
  <div class="gp-modal-backdrop" id="gpMediaModal" hidden><div class="gp-modal"><div class="gp-modal-head"><h3>Select or Upload Media</h3><button class="gp-btn gp-btn-sm gp-btn-ghost" onclick="GP.closeMediaModal()">✕</button></div><div class="gp-modal-body" id="gpMediaModalBody"></div></div></div>
  <div class="gp-toast" id="gpToast"></div>
  <script src="/static/vendor/tinymce/tinymce.min.js"></script>
  <script src="/static/js/builder.js"></script>
  <script src="/static/js/admin.js"></script>
</body>
</html>
<?php
    exit;
}

// =========================================================================
// ROUTE 3: PUBLIC WEBSITE RENDERING (SAME TEMPLATES + SAYAP + 12 PLUGINS)
// =========================================================================
$loggedInUser = apiCurrentUser($pdo, $activeSub);
if (!empty($pluginsState['maintenance-mode']) && !$loggedInUser) {
    http_response_code(503);
    header('Retry-After: 3600');
    echo '<!DOCTYPE html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>' . e($settings['site_title']) . ' — Maintenance</title><style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#f8fafc;font-family:system-ui,sans-serif}.card{max-width:460px;background:#fff;border:1px solid #e2e8f0;border-radius:12px;padding:32px;text-align:center}a{color:#2563eb;font-weight:600;text-decoration:none}</style></head><body><div class="card"><h1>' . e($settings['site_title']) . ' is under maintenance</h1><p>Please check back shortly.</p><a href="/admin">Administrator Sign In</a></div></body></html>';
    exit;
}

$isDemoPreview = false;
$demoThemeName = '';
$isBlogArchive = false;
$activeCat = '';
$singlePost = null;
$contentItem = null;
$posts = [];
$bodyHTML = '';
$pageTitle = $settings['site_title'] . ($settings['site_tagline'] ? ' — ' . $settings['site_tagline'] : '');

if (preg_match('#^/theme-demo/([a-z0-9_]+)/?$#', $reqUri, $m)) {
    $isDemoPreview = true;
    [$demoSet, $demoTitle, $demoBlocks] = hostedBuildThemeDemo($m[1], $settings);
    $settings = $demoSet;
    $demoThemeName = $demoTitle;
    $pageTitle = $settings['site_title'] . ' — ' . $demoTitle . ' Demo';
    $bodyHTML = rRenderBlocks($demoBlocks, $pdo, $activeSub, 'demo', !empty($pluginsState['contact-form']));
} elseif ($reqUri === '/blog' || preg_match('#^/category/([a-z0-9-]+)/?$#', $reqUri, $m)) {
    $isBlogArchive = true;
    $activeCat = $m[1] ?? '';
    $posts = cmsListContents($pdo, $activeSub, 'post', 'published', $activeCat, (int)$settings['posts_per_page']);
    $pageTitle = ($activeCat ? ucfirst($activeCat) . ' — ' : 'Blog — ') . $settings['site_title'];
} elseif (preg_match('#^/post/([a-z0-9-]+)/?$#', $reqUri, $m)) {
    $singlePost = cmsGetContentBySlug($pdo, $activeSub, $m[1], 'post');
    if (!$singlePost || ($singlePost['status'] !== 'published' && !$loggedInUser)) {
        http_response_code(404); echo 'Post not found'; exit;
    }
    $contentItem = $singlePost;
    $pageTitle = ($singlePost['seo_title'] ?: $singlePost['title']) . ' — ' . $settings['site_title'];
    $bodyHTML = rRenderBlocks($singlePost['blocks'], $pdo, $activeSub, $singlePost['slug'], !empty($pluginsState['contact-form']));
    if (!empty($pluginsState['table-of-contents'])) $bodyHTML = injectTOCForHTML($bodyHTML);
    if (!empty($pluginsState['reading-time']) && !empty($settings['show_reading_time'])) {
        $mins = max(1, (int)ceil(str_word_count(strip_tags($bodyHTML)) / 200));
        $bodyHTML = '<div class="gp-reading-time"><svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" style="vertical-align:-2px;margin-right:4px"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>' . $mins . ' min read</div>' . $bodyHTML;
    }
    if (!empty($pluginsState['social-share'])) {
        $pUrl = 'https://' . $activeSub . '.alates.org/post/' . $singlePost['slug'];
        $bodyHTML .= '<div class="gp-share-bar"><span class="gp-share-label">Share:</span><a class="gp-share-btn" target="_blank" href="https://twitter.com/intent/tweet?url=' . rawurlencode($pUrl) . '&text=' . rawurlencode($singlePost['title']) . '">X</a><a class="gp-share-btn" target="_blank" href="https://www.linkedin.com/sharing/share-offsite/?url=' . rawurlencode($pUrl) . '">LinkedIn</a><a class="gp-share-btn" target="_blank" href="https://wa.me/?text=' . rawurlencode($singlePost['title'] . ' ' . $pUrl) . '">WhatsApp</a><button type="button" class="gp-share-btn" onclick="navigator.clipboard&&navigator.clipboard.writeText(\'' . e($pUrl) . '\');this.textContent=\'Copied\'">Copy Link</button></div>';
    }
} elseif ($reqUri === '/' || $reqUri === '') {
    if (($settings['homepage_mode'] ?? 'page') === 'posts') {
        $isBlogArchive = true;
        $posts = cmsListContents($pdo, $activeSub, 'post', 'published', '', (int)$settings['posts_per_page']);
    } else {
        $home = cmsGetHomepage($pdo, $activeSub);
        $contentItem = $home;
        if ($home) {
            $bodyHTML = rRenderBlocks($home['blocks'], $pdo, $activeSub, $home['slug'], !empty($pluginsState['contact-form']));
            if ($home['seo_title']) $pageTitle = $home['seo_title'];
        }
    }
} else {
    $slug = trim($reqUri, '/');
    $pg = cmsGetContentBySlug($pdo, $activeSub, $slug, 'page');
    if (!$pg || ($pg['status'] !== 'published' && !$loggedInUser)) {
        http_response_code(404); echo 'Page not found'; exit;
    }
    $contentItem = $pg;
    $pageTitle = ($pg['seo_title'] ?: $pg['title']) . ' — ' . $settings['site_title'];
    $bodyHTML = rRenderBlocks($pg['blocks'], $pdo, $activeSub, $pg['slug'], !empty($pluginsState['contact-form']));
}

$headerMenu = cmsListMenu($pdo, $activeSub, 'header');
$footerMenu = cmsListMenu($pdo, $activeSub, 'footer');
$categories = cmsListCategories($pdo, $activeSub);
$headerAdHTML = rRenderWidgets('header_ad', cmsListWidgets($pdo, $activeSub, 'header_ad', true), $pdo, $activeSub);
$sidebarHTML = rRenderWidgets('sidebar', cmsListWidgets($pdo, $activeSub, 'sidebar', true), $pdo, $activeSub);
$postBottomAdHTML = rRenderWidgets('post_bottom_ad', cmsListWidgets($pdo, $activeSub, 'post_bottom_ad', true), $pdo, $activeSub);
$hasSidebar = !$isDemoPreview && !empty($settings['show_sidebar']) && trim($sidebarHTML) !== '';

// Head hooks from active plugins
$headHooks = '';
$metaDesc = ($contentItem['seo_description'] ?? '') ?: (($seoSettings['default_description'] ?? '') ?: $settings['site_tagline']);
$canonURL = 'https://' . $activeSub . '.alates.org' . ($reqUri === '/' ? '/' : $reqUri);
if (!empty($pluginsState['seo-sitemap'])) {
    $headHooks .= "<link rel=\"canonical\" href=\"" . e($canonURL) . "\">\n";
    $headHooks .= "<meta name=\"description\" content=\"" . e((string)$metaDesc) . "\">\n";
    $headHooks .= "<meta property=\"og:title\" content=\"" . e($pageTitle) . "\">\n";
    $headHooks .= "<meta property=\"og:description\" content=\"" . e((string)$metaDesc) . "\">\n";
    $headHooks .= "<meta property=\"og:url\" content=\"" . e($canonURL) . "\">\n";
    if (!empty($seoSettings['enable_schema_org'])) {
        $headHooks .= '<script type="application/ld+json">' . json_encode(['@context' => 'https://schema.org', '@type' => $singlePost ? 'Article' : 'WebSite', 'name' => $settings['site_title'], 'headline' => $pageTitle, 'url' => $canonURL], JSON_UNESCAPED_SLASHES) . "</script>\n";
    }
}
if (!empty($pluginsState['rss-feed'])) {
    $headHooks .= "<link rel=\"alternate\" type=\"application/rss+xml\" title=\"RSS Feed\" href=\"/feed\">\n";
}
if (!empty($pluginsState['code-highlight'])) {
    $headHooks .= "<style id=\"gp-code-highlight\">pre{background:#0f172a;color:#e2e8f0;padding:18px 20px;border-radius:10px;overflow-x:auto;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-size:.9rem;line-height:1.6}pre code{background:transparent;color:inherit;padding:0}:not(pre)>code{background:#f1f5f9;color:#0f172a;padding:2px 6px;border-radius:5px;font-family:ui-monospace,monospace;font-size:.88em}</style>\n";
}
if (!empty($pluginsState['custom-css']) && trim((string)$settings['custom_css']) !== '') {
    $headHooks .= "<style id=\"gp-custom-css\">\n" . str_ireplace('</style', '', (string)$settings['custom_css']) . "\n</style>\n";
}
?>
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title><?= e($pageTitle) ?></title>
  <link rel="icon" href="/static/img/alates-logo.png">
  <?= $headHooks ?>
  <link rel="preconnect" href="https://fonts.googleapis.com"><link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
  <link href="https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;500;600;700&family=Instrument+Serif:ital@0;1&family=Newsreader:ital,opsz,wght@0,6..72,500;0,6..72,700;1,6..72,400&family=Playfair+Display:ital,wght@0,600;0,700;1,500&family=Plus+Jakarta+Sans:wght@400;500;600;700;800&family=Space+Grotesk:wght@500;600;700&display=swap" rel="stylesheet">
  <link rel="stylesheet" href="/static/css/themes.css">
  <style>:root{--gp-primary:<?= e($settings['primary_color']) ?>;--gp-accent:<?= e($settings['accent_color']) ?>;<?= $settings['font_family'] === 'serif' ? '--gp-font:"Newsreader",Georgia,serif;' : ($settings['font_family'] === 'mono' ? '--gp-font:ui-monospace,Menlo,monospace;' : '--gp-font:"Plus Jakarta Sans",-apple-system,sans-serif;') ?>}</style>
</head>
<body class="theme-<?= e($settings['active_theme']) ?>">
  <?php if ($isDemoPreview): ?>
  <div class="gp-demo-ribbon"><div class="gp-container gp-demo-ribbon-inner"><div class="gp-demo-ribbon-meta"><span class="gp-demo-dot"></span><span>Theme Preview: <strong><?= e($demoThemeName) ?></strong></span></div><span class="gp-demo-ribbon-note">Interactive Live Preview</span></div></div>
  <?php elseif ($loggedInUser): ?>
  <div class="gp-admin-bar"><div class="gp-admin-bar-inner"><a href="/admin" class="gp-ab-brand"><img src="/static/img/alates-logo.png" alt="Alates" style="height:20px;vertical-align:middle;margin-right:6px;">Alates Dashboard</a><div class="gp-ab-links"><a href="/admin#pages">Edit with Sayap</a><a href="/admin#posts">+ New Post</a><a href="/admin#widgets">Widgets &amp; Ads</a><a href="/admin#themes">Themes</a></div></div></div>
  <?php endif; ?>

  <?php if ($settings['active_theme'] === 'berita_news'): ?>
  <div class="gp-news-utility"><div class="gp-container gp-news-utility-inner"><span>INTERNATIONAL EDITION &bull; GLOBAL DESK</span><span>MARKETS &bull; TECHNOLOGY &bull; POLICY</span></div></div>
  <?php endif; ?>

  <header class="gp-site-header">
    <div class="gp-container gp-header-inner">
      <a href="/" class="gp-brand"><?php if ($settings['logo_url']): ?><img src="<?= e($settings['logo_url']) ?>" alt="<?= e($settings['site_title']) ?>" class="gp-brand-logo"><?php endif; ?><span><?= e($settings['site_title']) ?></span></a>
      <button class="gp-mobile-toggle" onclick="document.querySelector('.gp-nav').classList.toggle('open')" aria-label="Toggle Menu">&#9776;</button>
      <nav class="gp-nav"><?php foreach ($headerMenu as $m): ?><a href="<?= e($m['url']) ?>" target="<?= e($m['target']) ?>"><?= e($m['label']) ?></a><?php endforeach; ?></nav>
    </div>
  </header>

  <main class="gp-main">
    <?php if (trim($headerAdHTML) !== ''): ?><div class="gp-container gp-header-ad-wrap"><?= $headerAdHTML ?></div><?php endif; ?>
    <?php if ($isBlogArchive): ?>
      <div class="gp-container <?= $hasSidebar ? 'gp-layout-with-sidebar' : '' ?>">
        <div class="gp-blog-wrap">
          <div class="gp-blog-header">
            <h1><?= $activeCat ? 'Category: ' . e($activeCat) : 'Blog' ?></h1>
            <p class="gp-muted"><?= e($settings['site_tagline']) ?></p>
            <div class="gp-cat-pills"><a href="/blog" class="gp-pill <?= $activeCat === '' ? 'active' : '' ?>">All</a><?php foreach ($categories as $c): ?><a href="/category/<?= e($c['slug']) ?>" class="gp-pill <?= $activeCat === $c['slug'] ? 'active' : '' ?>"><?= e($c['name']) ?> (<?= (int)$c['post_count'] ?>)</a><?php endforeach; ?></div>
          </div>
          <?php if ($posts): ?><div class="gp-posts-grid"><?php foreach ($posts as $p): ?><article class="gp-post-card"><?php if ($p['featured_image']): ?><a href="/post/<?= e($p['slug']) ?>" class="gp-post-thumb"><img src="<?= e($p['featured_image']) ?>" alt="<?= e($p['title']) ?>" loading="lazy"></a><?php endif; ?><div class="gp-post-body"><span class="gp-post-cat"><?= e($p['category_name'] ?: 'Journal') ?></span><h3><a href="/post/<?= e($p['slug']) ?>"><?= e($p['title']) ?></a></h3><?php if ($p['excerpt']): ?><p><?= e(strip_tags($p['excerpt'])) ?></p><?php endif; ?><div class="gp-post-meta"><?= e($p['author_name'] ?: ucfirst($activeSub)) ?> &bull; <?= e(substr($p['created_at'], 0, 10)) ?></div></div></article><?php endforeach; ?></div><?php else: ?><p class="gp-muted">No posts found yet.</p><?php endif; ?>
        </div>
        <?php if ($hasSidebar): ?><aside class="gp-sidebar-area"><?= $sidebarHTML ?></aside><?php endif; ?>
      </div>
    <?php elseif ($singlePost): ?>
      <div class="gp-container <?= $hasSidebar ? 'gp-layout-with-sidebar' : '' ?>">
        <article class="gp-single-post">
          <header class="gp-article-header"><a href="/category/<?= e($singlePost['category_slug']) ?>" class="gp-post-cat"><?= e($singlePost['category_name'] ?: 'Journal') ?></a><h1><?= e($singlePost['title']) ?></h1><div class="gp-post-meta">By <?= e($singlePost['author_name'] ?: ucfirst($activeSub)) ?> &bull; <?= e(substr($singlePost['created_at'], 0, 10)) ?></div><?php if ($singlePost['featured_image']): ?><img class="gp-featured-img" src="<?= e($singlePost['featured_image']) ?>" alt="<?= e($singlePost['title']) ?>"><?php endif; ?></header>
          <div class="gp-article-content"><?= $bodyHTML ?></div>
          <?php if (trim($postBottomAdHTML) !== ''): ?><div class="gp-post-bottom-ad-wrap"><?= $postBottomAdHTML ?></div><?php endif; ?>
        </article>
        <?php if ($hasSidebar): ?><aside class="gp-sidebar-area"><?= $sidebarHTML ?></aside><?php endif; ?>
      </div>
    <?php else: ?>
      <?php if ($hasSidebar): ?>
      <div class="gp-container gp-layout-with-sidebar"><div class="gp-page-content"><?= $bodyHTML ?></div><aside class="gp-sidebar-area"><?= $sidebarHTML ?></aside></div>
      <?php else: ?>
      <div class="gp-page-full"><?= $bodyHTML ?></div>
      <?php endif; ?>
    <?php endif; ?>
  </main>

  <footer class="gp-site-footer">
    <div class="gp-container gp-footer-grid">
      <div class="gp-footer-brand-col"><a href="/" class="gp-brand gp-footer-brand"><?php if ($settings['logo_url']): ?><img src="<?= e($settings['logo_url']) ?>" alt="<?= e($settings['site_title']) ?>" class="gp-brand-logo"><?php endif; ?><span><?= e($settings['site_title']) ?></span></a><p class="gp-footer-desc"><?= e($settings['site_tagline']) ?></p></div>
      <div class="gp-footer-links-col"><h4>Navigation</h4><nav class="gp-footer-nav"><?php foreach ($footerMenu as $m): ?><a href="<?= e($m['url']) ?>" target="<?= e($m['target']) ?>"><?= e($m['label']) ?></a><?php endforeach; ?></nav></div>
      <div class="gp-footer-links-col"><h4>Publications</h4><nav class="gp-footer-nav"><a href="/blog">Journal &amp; Articles</a><a href="/about">About</a><a href="/sitemap.xml">XML Sitemap</a></nav></div>
      <div class="gp-footer-meta-col"><h4>Alates Hosted</h4><p class="gp-footer-desc">Published free on <strong><?= e($activeSub) ?>.alates.org</strong> with Sayap Visual Builder.</p></div>
    </div>
    <div class="gp-footer-bottom"><div class="gp-container gp-footer-bottom-inner"><div class="gp-footer-copy"><?= e($settings['footer_text']) ?></div><div class="gp-footer-badge">Published with Alates</div></div></div>
  </footer>
  <script>
    async function gpSubmitContact(e, form) {
      e.preventDefault();
      const status = form.querySelector('.gp-contact-status');
      status.textContent = 'Sending...';
      try {
        const res = await fetch('/api/contact', { method: 'POST', headers: {'Content-Type': 'application/json'}, body: JSON.stringify({ name: form.name.value, email: form.email.value, message: form.message.value, page_slug: form.dataset.page || '' }) });
        const out = await res.json();
        if (!res.ok) throw new Error(out.error || 'Failed to send');
        status.textContent = out.message || 'Sent!'; status.className = 'gp-contact-status ok'; form.reset();
      } catch (err) { status.textContent = err.message; status.className = 'gp-contact-status err'; }
      return false;
    }
  </script>
</body>
</html>
