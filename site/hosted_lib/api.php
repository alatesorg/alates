<?php
declare(strict_types=1);

function apiJsonOut(int $status, $data): void {
    http_response_code($status);
    header('Content-Type: application/json; charset=utf-8');
    echo json_encode($data, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
    exit;
}

function apiJsonErr(int $status, string $msg): void {
    apiJsonOut($status, ['error' => $msg]);
}

function apiDecodeBody(): array {
    $raw = file_get_contents('php://input');
    $d = json_decode((string)$raw, true);
    return is_array($d) ? $d : [];
}

function apiCurrentUser(PDO $pdo, string $sub): ?array {
    $authed = ($_SESSION['site_auth_' . $sub] ?? '') === $sub || ($_SESSION['alates_site_auth'] ?? '') === $sub;
    if (!$authed) return null;
    $uid = (int)($_SESSION['site_uid_' . $sub] ?? 0);
    if ($uid > 0) {
        $st = $pdo->prepare("SELECT id, username, email, display_name, role, created_at FROM cms_users WHERE subdomain=? AND id=?");
        $st->execute([$sub, $uid]);
        $r = $st->fetch(PDO::FETCH_ASSOC);
        if ($r) {
            $r['id'] = (int)$r['id'];
            return $r;
        }
    }
    $st = $pdo->prepare("SELECT id, username, email, display_name, role, created_at FROM cms_users WHERE subdomain=? ORDER BY id ASC LIMIT 1");
    $st->execute([$sub]);
    $r = $st->fetch(PDO::FETCH_ASSOC);
    if ($r) {
        $r['id'] = (int)$r['id'];
        return $r;
    }
    return ['id' => 1, 'username' => $sub, 'email' => '', 'display_name' => ucfirst($sub), 'role' => 'admin', 'created_at' => gmdate('c')];
}

function dispatchHostedAPI(PDO $pdo, array $site, string $sub, string $reqUri, string $method, string $storeDir): void {
    $plugins = cmsGetActivePlugins($pdo, $sub);

    // Public API endpoints (no auth needed)
    if ($reqUri === '/api/contact' && $method === 'POST') {
        if (empty($plugins['contact-form'])) apiJsonErr(403, 'Relay Forms plugin is disabled');
        $b = apiDecodeBody();
        $name = trim((string)($b['name'] ?? ''));
        $email = trim((string)($b['email'] ?? ''));
        $msg = trim((string)($b['message'] ?? ''));
        if ($name === '' || $email === '' || $msg === '') apiJsonErr(400, 'All fields are required');
        $pdo->prepare("INSERT INTO site_messages (subdomain, sender_name, sender_email, message) VALUES (?, ?, ?, ?)")
            ->execute([$sub, $name, $email, $msg]);
        apiJsonOut(201, ['message' => 'Thank you! Your message has been received.']);
    }
    if ($reqUri === '/api/v1/site' && $method === 'GET') {
        $settings = cmsGetSettings($pdo, $sub);
        apiJsonOut(200, [
            'name' => $settings['site_title'],
            'description' => $settings['site_tagline'],
            'theme' => $settings['active_theme'],
            'menus' => ['header' => cmsListMenu($pdo, $sub, 'header'), 'footer' => cmsListMenu($pdo, $sub, 'footer')],
        ]);
    }
    if ($reqUri === '/api/v1/posts' && $method === 'GET') {
        apiJsonOut(200, cmsListContents($pdo, $sub, 'post', 'published', (string)($_GET['category'] ?? ''), 50));
    }
    if ($reqUri === '/api/v1/pages' && $method === 'GET') {
        apiJsonOut(200, cmsListContents($pdo, $sub, 'page', 'published', '', 50));
    }

    // Authenticated Admin APIs
    $user = apiCurrentUser($pdo, $sub);
    if (!$user) apiJsonErr(401, 'Unauthorized');

    if ($reqUri === '/api/me' && $method === 'GET') {
        apiJsonOut(200, ['user' => $user, 'stats' => cmsGetStats($pdo, $sub), 'settings' => cmsGetSettings($pdo, $sub)]);
    }

    // Contents CRUD
    if ($reqUri === '/api/contents' && $method === 'GET') {
        apiJsonOut(200, cmsListContents($pdo, $sub, (string)($_GET['type'] ?? ''), (string)($_GET['status'] ?? ''), (string)($_GET['category'] ?? ''), 0));
    }
    if ($reqUri === '/api/contents' && $method === 'POST') {
        $b = apiDecodeBody();
        $b['id'] = 0;
        $b['author_id'] = $user['id'];
        apiJsonOut(201, cmsSaveContent($pdo, $sub, $b));
    }
    if (preg_match('#^/api/contents/(\d+)$#', $reqUri, $m)) {
        $cid = (int)$m[1];
        if ($method === 'GET') {
            $item = cmsGetContentByID($pdo, $sub, $cid);
            if (!$item) apiJsonErr(404, 'Content not found');
            apiJsonOut(200, $item);
        }
        if ($method === 'PUT') {
            $existing = cmsGetContentByID($pdo, $sub, $cid);
            if (!$existing) apiJsonErr(404, 'Content not found');
            $b = apiDecodeBody();
            $b['id'] = $cid;
            if (empty($b['type'])) $b['type'] = $existing['type'];
            $b['author_id'] = $existing['author_id'];
            apiJsonOut(200, cmsSaveContent($pdo, $sub, $b));
        }
        if ($method === 'DELETE') {
            $pdo->prepare("DELETE FROM cms_contents WHERE subdomain=? AND id=?")->execute([$sub, $cid]);
            apiJsonOut(200, ['deleted' => true]);
        }
    }

    // Categories
    if ($reqUri === '/api/categories' && $method === 'GET') {
        apiJsonOut(200, cmsListCategories($pdo, $sub));
    }
    if ($reqUri === '/api/categories' && $method === 'POST') {
        $b = apiDecodeBody();
        $name = trim((string)($b['name'] ?? ''));
        if ($name === '') apiJsonErr(400, 'Category name is required');
        $slug = cmsSlugify(trim((string)($b['slug'] ?? '')) ?: $name);
        $pdo->prepare("INSERT INTO cms_categories (subdomain, name, slug, description) VALUES (?, ?, ?, ?)")
            ->execute([$sub, $name, $slug, (string)($b['description'] ?? '')]);
        $id = (int)$pdo->lastInsertId();
        apiJsonOut(201, ['id' => $id, 'name' => $name, 'slug' => $slug, 'description' => (string)($b['description'] ?? ''), 'post_count' => 0]);
    }
    if (preg_match('#^/api/categories/(\d+)$#', $reqUri, $m) && $method === 'DELETE') {
        $pdo->prepare("DELETE FROM cms_categories WHERE subdomain=? AND id=?")->execute([$sub, (int)$m[1]]);
        apiJsonOut(200, ['deleted' => true]);
    }

    // Media Library
    if ($reqUri === '/api/media' && $method === 'GET') {
        $st = $pdo->prepare("SELECT * FROM cms_media WHERE subdomain=? ORDER BY id DESC");
        $st->execute([$sub]);
        $out = [];
        foreach ($st->fetchAll(PDO::FETCH_ASSOC) as $r) {
            $r['id'] = (int)$r['id'];
            $r['size_bytes'] = (int)$r['size_bytes'];
            $r['uploaded_by'] = (int)$r['uploaded_by'];
            $out[] = $r;
        }
        apiJsonOut(200, $out);
    }
    if ($reqUri === '/api/media' && $method === 'POST') {
        if (empty($_FILES['file']) || ($_FILES['file']['error'] ?? UPLOAD_ERR_NO_FILE) !== UPLOAD_ERR_OK) {
            apiJsonErr(400, 'Missing or failed upload file');
        }
        $orig = (string)$_FILES['file']['name'];
        $ext = strtolower(pathinfo($orig, PATHINFO_EXTENSION));
        $allowed = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'pdf'];
        if (!in_array($ext, $allowed, true)) apiJsonErr(400, 'Unsupported file type');
        $upDir = dirname(__DIR__) . '/hosted_uploads/' . $sub;
        if (!is_dir($upDir)) @mkdir($upDir, 0755, true);
        $safe = time() . '_' . cmsSlugify(pathinfo($orig, PATHINFO_FILENAME)) . '.' . $ext;
        $dst = $upDir . '/' . $safe;
        if (!move_uploaded_file((string)$_FILES['file']['tmp_name'], $dst)) {
            apiJsonErr(500, 'Could not save uploaded file');
        }
        $url = '/hosted_uploads/' . $sub . '/' . $safe;
        $mime = (string)($_FILES['file']['type'] ?? 'application/octet-stream');
        $sz = (int)filesize($dst);
        $pdo->prepare("INSERT INTO cms_media (subdomain, filename, orig_name, url, mime_type, size_bytes, alt_text, uploaded_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?)")
            ->execute([$sub, $safe, $orig, $url, $mime, $sz, pathinfo($orig, PATHINFO_FILENAME), $user['id']]);
        $id = (int)$pdo->lastInsertId();
        apiJsonOut(201, ['id' => $id, 'filename' => $safe, 'orig_name' => $orig, 'url' => $url, 'mime_type' => $mime, 'size_bytes' => $sz, 'alt_text' => pathinfo($orig, PATHINFO_FILENAME), 'uploaded_by' => $user['id'], 'created_at' => gmdate('c')]);
    }
    if (preg_match('#^/api/media/(\d+)$#', $reqUri, $m) && $method === 'DELETE') {
        $mid = (int)$m[1];
        $st = $pdo->prepare("SELECT filename FROM cms_media WHERE subdomain=? AND id=?");
        $st->execute([$sub, $mid]);
        $fn = $st->fetchColumn();
        if ($fn) @unlink(dirname(__DIR__) . '/hosted_uploads/' . $sub . '/' . $fn);
        $pdo->prepare("DELETE FROM cms_media WHERE subdomain=? AND id=?")->execute([$sub, $mid]);
        apiJsonOut(200, ['deleted' => true]);
    }

    // Menus
    if ($reqUri === '/api/menus' && $method === 'GET') {
        apiJsonOut(200, ['header' => cmsListMenu($pdo, $sub, 'header'), 'sidebar' => cmsListMenu($pdo, $sub, 'sidebar'), 'footer' => cmsListMenu($pdo, $sub, 'footer')]);
    }
    if (preg_match('#^/api/menus/(header|sidebar|footer)$#', $reqUri, $m) && $method === 'PUT') {
        $loc = $m[1];
        $items = apiDecodeBody();
        $pdo->prepare("DELETE FROM cms_menus WHERE subdomain=? AND location=?")->execute([$sub, $loc]);
        $ins = $pdo->prepare("INSERT INTO cms_menus (subdomain, location, label, url, target, sort_order) VALUES (?, ?, ?, ?, ?, ?)");
        foreach (array_values($items) as $i => $it) {
            if (!is_array($it) || trim((string)($it['label'] ?? '')) === '') continue;
            $ins->execute([$sub, $loc, trim((string)$it['label']), trim((string)($it['url'] ?? '/')), (($it['target'] ?? '') === '_blank' ? '_blank' : '_self'), $i + 1]);
        }
        apiJsonOut(200, cmsListMenu($pdo, $sub, $loc));
    }

    // Widgets
    if ($reqUri === '/api/widgets' && $method === 'GET') {
        apiJsonOut(200, ['sidebar' => cmsListWidgets($pdo, $sub, 'sidebar'), 'header_ad' => cmsListWidgets($pdo, $sub, 'header_ad'), 'post_bottom_ad' => cmsListWidgets($pdo, $sub, 'post_bottom_ad')]);
    }
    if (preg_match('#^/api/widgets/(sidebar|header_ad|post_bottom_ad)$#', $reqUri, $m) && $method === 'PUT') {
        $area = $m[1];
        $items = apiDecodeBody();
        $pdo->prepare("DELETE FROM cms_widgets WHERE subdomain=? AND area=?")->execute([$sub, $area]);
        $ins = $pdo->prepare("INSERT INTO cms_widgets (subdomain, area, type, title, props_json, sort_order, active) VALUES (?, ?, ?, ?, ?, ?, ?)");
        foreach (array_values($items) as $i => $w) {
            if (!is_array($w)) continue;
            $ins->execute([$sub, $area, (string)($w['type'] ?? 'text_html'), (string)($w['title'] ?? ''), json_encode($w['props'] ?? new stdClass()), $i + 1, !empty($w['active']) ? 1 : 0]);
        }
        apiJsonOut(200, cmsListWidgets($pdo, $sub, $area));
    }

    // Themes
    if ($reqUri === '/api/themes' && $method === 'GET') {
        $st = cmsGetSettings($pdo, $sub);
        apiJsonOut(200, hostedAvailableThemes($st['active_theme']));
    }
    if ($reqUri === '/api/themes/activate' && $method === 'POST') {
        $b = apiDecodeBody();
        $slug = (string)($b['slug'] ?? '');
        $st = cmsGetSettings($pdo, $sub);
        $st['active_theme'] = $slug;
        foreach (hostedAvailableThemes($slug) as $t) {
            if ($t['slug'] === $slug) {
                $st['primary_color'] = $t['primary_color'];
                $st['accent_color'] = $t['accent'];
                break;
            }
        }
        cmsSaveSettings($pdo, $sub, $st);
        apiJsonOut(200, hostedAvailableThemes($slug));
    }
    if ($reqUri === '/api/themes/demo' && $method === 'POST') {
        $b = apiDecodeBody();
        $slug = (string)($b['slug'] ?? '');
        if ($slug === '') apiJsonErr(400, 'Theme slug required');
        $cur = cmsGetSettings($pdo, $sub);
        [$nextSet, $title, $blocks] = hostedBuildThemeDemo($slug, $cur);
        cmsSaveSettings($pdo, $sub, $nextSet);
        $existingHome = cmsGetHomepage($pdo, $sub);
        $saved = cmsSaveContent($pdo, $sub, [
            'id' => $existingHome['id'] ?? 0,
            'type' => 'page',
            'status' => 'published',
            'title' => $title,
            'slug' => $existingHome['slug'] ?? 'home',
            'excerpt' => 'Starter layout for ' . $slug,
            'blocks' => $blocks,
            'author_id' => $user['id'],
            'is_homepage' => true,
            'seo_title' => $nextSet['site_title'] . ' — ' . $title,
            'seo_description' => $nextSet['site_tagline'],
        ]);
        apiJsonOut(200, ['themes' => hostedAvailableThemes($slug), 'page' => $saved]);
    }

    // SEO & Settings & Plugins
    if ($reqUri === '/api/seo' && $method === 'GET') apiJsonOut(200, cmsGetSEOSettings($pdo, $sub));
    if ($reqUri === '/api/seo' && $method === 'PUT') {
        $seo = array_merge(cmsGetSEOSettings($pdo, $sub), apiDecodeBody());
        cmsSaveSEOSettings($pdo, $sub, $seo);
        apiJsonOut(200, $seo);
    }
    if ($reqUri === '/api/plugins' && $method === 'GET') apiJsonOut(200, cmsListPlugins($pdo, $sub));
    if ($reqUri === '/api/plugins/toggle' && $method === 'POST') {
        $b = apiDecodeBody();
        $states = cmsGetActivePlugins($pdo, $sub);
        $states[(string)($b['slug'] ?? '')] = !empty($b['active']);
        cmsSaveActivePlugins($pdo, $sub, $states);
        apiJsonOut(200, cmsListPlugins($pdo, $sub));
    }
    if ($reqUri === '/api/settings' && $method === 'GET') apiJsonOut(200, cmsGetSettings($pdo, $sub));
    if ($reqUri === '/api/settings' && $method === 'PUT') {
        $st = array_merge(cmsGetSettings($pdo, $sub), apiDecodeBody());
        cmsSaveSettings($pdo, $sub, $st);
        apiJsonOut(200, $st);
    }

    // Users
    if ($reqUri === '/api/users' && $method === 'GET') {
        $st = $pdo->prepare("SELECT id, username, email, display_name, role, created_at FROM cms_users WHERE subdomain=? ORDER BY id ASC");
        $st->execute([$sub]);
        $rows = [];
        foreach ($st->fetchAll(PDO::FETCH_ASSOC) as $r) { $r['id'] = (int)$r['id']; $rows[] = $r; }
        apiJsonOut(200, $rows);
    }
    if ($reqUri === '/api/users' && $method === 'POST') {
        $b = apiDecodeBody();
        $un = trim((string)($b['username'] ?? ''));
        $em = trim((string)($b['email'] ?? ''));
        $pw = (string)($b['password'] ?? '');
        if ($un === '' || $em === '' || strlen($pw) < 6) apiJsonErr(400, 'Username, email, and 6+ char password required');
        $role = in_array(($b['role'] ?? 'editor'), ['admin', 'editor', 'author'], true) ? $b['role'] : 'editor';
        $dn = trim((string)($b['display_name'] ?? '')) ?: $un;
        $pdo->prepare("INSERT INTO cms_users (subdomain, username, email, display_name, role, password_hash) VALUES (?, ?, ?, ?, ?, ?)")
            ->execute([$sub, $un, $em, $dn, $role, password_hash($pw, PASSWORD_DEFAULT)]);
        $uid = (int)$pdo->lastInsertId();
        apiJsonOut(201, ['id' => $uid, 'username' => $un, 'email' => $em, 'display_name' => $dn, 'role' => $role, 'created_at' => gmdate('c')]);
    }
    if (preg_match('#^/api/users/(\d+)$#', $reqUri, $m) && $method === 'DELETE') {
        $uid = (int)$m[1];
        $cnt = $pdo->prepare("SELECT COUNT(*) FROM cms_users WHERE subdomain=?");
        $cnt->execute([$sub]);
        if ((int)$cnt->fetchColumn() <= 1) apiJsonErr(400, 'Cannot delete last admin user');
        $pdo->prepare("DELETE FROM cms_users WHERE subdomain=? AND id=?")->execute([$sub, $uid]);
        apiJsonOut(200, ['deleted' => true]);
    }

    // Contact Inbox
    if ($reqUri === '/api/contact' && $method === 'GET') {
        $st = $pdo->prepare("SELECT id, sender_name AS name, sender_email AS email, message, '' AS page_slug, created_at FROM site_messages WHERE subdomain=? ORDER BY id DESC LIMIT 100");
        $st->execute([$sub]);
        $rows = [];
        foreach ($st->fetchAll(PDO::FETCH_ASSOC) as $r) { $r['id'] = (int)$r['id']; $rows[] = $r; }
        apiJsonOut(200, $rows);
    }

    // Claude AI Designer REST API (Sayap Blocks parity)
    if ($reqUri === '/api/ai/claude/config' && $method === 'GET') {
        $savedKey = trim((string)(cmsGetOption($pdo, $sub, 'claude_api_key') ?? $site['claude_api_key'] ?? ''));
        $envKey = trim((string)(getenv('ANTHROPIC_API_KEY') ?: (is_file($storeDir . '/.claude_key') ? @file_get_contents($storeDir . '/.claude_key') : '')));
        $model = trim((string)(cmsGetOption($pdo, $sub, 'claude_model') ?? $site['claude_model'] ?? 'claude-sonnet-4-20250514'));
        $mcpTok = trim((string)(cmsGetOption($pdo, $sub, 'mcp_token') ?? $site['mcp_token'] ?? ''));
        apiJsonOut(200, [
            'plugin_active' => !empty($plugins['claude-ai']),
            'configured' => ($savedKey !== '' || $envKey !== ''),
            'has_saved_key' => $savedKey !== '',
            'has_env_key' => $envKey !== '',
            'model' => $model ?: 'claude-sonnet-4-20250514',
            'mcp_token' => $mcpTok,
        ]);
    }
    if ($reqUri === '/api/ai/claude/config' && $method === 'POST') {
        $b = apiDecodeBody();
        if (!empty($b['clear_key'])) cmsSetOption($pdo, $sub, 'claude_api_key', '');
        elseif (trim((string)($b['api_key'] ?? '')) !== '') cmsSetOption($pdo, $sub, 'claude_api_key', trim((string)$b['api_key']));
        cmsSetOption($pdo, $sub, 'claude_model', trim((string)($b['model'] ?? '')) ?: 'claude-sonnet-4-20250514');
        apiJsonOut(200, ['ok' => true]);
    }
    if ($reqUri === '/api/ai/claude/design' && $method === 'POST') {
        if (empty($plugins['claude-ai'])) apiJsonErr(403, 'Claude Studio AI plugin is inactive');
        $b = apiDecodeBody();
        $prompt = trim((string)($b['prompt'] ?? ''));
        if ($prompt === '') apiJsonErr(400, 'Prompt is required');
        $copyPrompt = "Act as Claude Studio AI inside Alates CMS (Sayap Page Builder + 12 Native Plugins).\nReturn ONLY a single valid JSON object implementing:\n" . json_encode($prompt) . "\n\nJSON schema:\n{\n  \"title\": \"Page or post title\",\n  \"excerpt\": \"Short summary\",\n  \"seo_title\": \"SEO title\",\n  \"seo_description\": \"SEO meta description\",\n  \"enable_plugins\": [\"claude-ai\",\"sayap\",\"seo-sitemap\",\"rss-feed\",\"social-share\",\"table-of-contents\",\"code-highlight\",\"contact-form\",\"reading-time\",\"custom-css\",\"security-headers\"],\n  \"custom_css\": \"\",\n  \"blocks\": [\n    {\"id\":\"blk_hero_1\",\"type\":\"hero\",\"props\":{\"badge\":\"BADGE\",\"title\":\"Headline\",\"subtitle\":\"Subtitle\",\"buttonText\":\"Get Started\",\"buttonUrl\":\"#contact\",\"align\":\"left\",\"bgColor\":\"#0f172a\",\"textColor\":\"#ffffff\"}},\n    {\"id\":\"blk_cards_1\",\"type\":\"cards\",\"props\":{\"heading\":\"Highlights\",\"items\":[{\"icon\":\"zap\",\"title\":\"Feature 1\",\"desc\":\"Desc\"},{\"icon\":\"layers\",\"title\":\"Feature 2\",\"desc\":\"Desc\"},{\"icon\":\"globe\",\"title\":\"Feature 3\",\"desc\":\"Desc\"}]}},\n    {\"id\":\"blk_para_1\",\"type\":\"paragraph\",\"props\":{\"html\":\"<h2>Overview</h2><p>Rich editorial copy.</p><h2>Details</h2><p>More copy.</p>\",\"align\":\"left\"}},\n    {\"id\":\"blk_contact_1\",\"type\":\"contact_form\",\"props\":{\"heading\":\"Contact Us\",\"buttonText\":\"Send Message\"}}\n  ]\n}";
        if (!empty($b['prompt_only'])) apiJsonOut(200, ['copy_prompt' => $copyPrompt]);
        $apiKey = trim((string)($b['api_key'] ?? '')) ?: resolvePlatformClaudeKey($storeDir, (string)(cmsGetOption($pdo, $sub, 'claude_api_key') ?? $site['claude_api_key'] ?? ''));
        if ($apiKey === '') apiJsonOut(200, ['needs_key' => true, 'copy_prompt' => $copyPrompt]);
        $model = trim((string)($b['model'] ?? '')) ?: (string)(cmsGetOption($pdo, $sub, 'claude_model') ?? 'claude-sonnet-4-20250514');
        $res = callClaudeSayapAPI($apiKey, $model, $copyPrompt);
        if (!empty($res['error'])) apiJsonErr(502, (string)$res['error']);
        $design = $res['design'];
        $saved = cmsSaveGeneratedSayap($pdo, $sub, $user['id'], $design, (string)($b['target_type'] ?? 'page'), (string)($b['status'] ?? 'published'));
        apiJsonOut(200, ['saved' => true, 'item' => $saved, 'design' => $design]);
    }
    if ($reqUri === '/api/ai/claude/apply-json' && $method === 'POST') {
        if (empty($plugins['claude-ai'])) apiJsonErr(403, 'Claude Studio AI plugin is inactive');
        $b = apiDecodeBody();
        $parsed = extractClaudeJSON((string)($b['raw_json'] ?? ''));
        if (!$parsed || empty($parsed['blocks']) || !is_array($parsed['blocks'])) apiJsonErr(400, 'Design JSON must include a non-empty "blocks" array');
        $saved = cmsSaveGeneratedSayap($pdo, $sub, $user['id'], $parsed, (string)($b['target_type'] ?? 'page'), (string)($b['status'] ?? 'published'));
        apiJsonOut(200, ['saved' => true, 'item' => $saved, 'design' => $parsed]);
    }

    apiJsonErr(404, 'Unknown API endpoint: ' . $reqUri);
}

function callClaudeSayapAPI(string $apiKey, string $model, string $fullPrompt): array {
    $ch = curl_init('https://api.anthropic.com/v1/messages');
    curl_setopt_array($ch, [
        CURLOPT_POST => true,
        CURLOPT_POSTFIELDS => json_encode([
            'model' => $model ?: 'claude-sonnet-4-20250514',
            'max_tokens' => 3000,
            'system' => 'You output strict JSON for Alates Sayap CMS blocks matching the requested schema.',
            'messages' => [['role' => 'user', 'content' => $fullPrompt]],
        ]),
        CURLOPT_RETURNTRANSFER => true,
        CURLOPT_TIMEOUT => 50,
        CURLOPT_HTTPHEADER => ['Content-Type: application/json', 'x-api-key: ' . $apiKey, 'anthropic-version: 2023-06-01'],
    ]);
    $raw = curl_exec($ch);
    $err = curl_error($ch);
    $code = (int)curl_getinfo($ch, CURLINFO_HTTP_CODE);
    curl_close($ch);
    if ($raw === false || $err !== '') return ['error' => 'Claude API connection failed: ' . $err];
    $dec = json_decode((string)$raw, true);
    if ($code >= 400 || !is_array($dec)) return ['error' => 'Claude API error: ' . ($dec['error']['message'] ?? ('HTTP ' . $code))];
    $txt = '';
    foreach (($dec['content'] ?? []) as $c) {
        if (($c['type'] ?? '') === 'text') $txt .= (string)($c['text'] ?? '');
    }
    $parsed = extractClaudeJSON($txt);
    if (!$parsed || empty($parsed['blocks']) || !is_array($parsed['blocks'])) return ['error' => 'Claude output did not contain valid Sayap blocks JSON'];
    return ['design' => $parsed];
}

function cmsSaveGeneratedSayap(PDO $pdo, string $sub, int $authorId, array $design, string $targetType, string $status): array {
    if (!empty($design['enable_plugins']) && is_array($design['enable_plugins'])) {
        $st = cmsGetActivePlugins($pdo, $sub);
        foreach ($design['enable_plugins'] as $slug) {
            if (isset(HOSTED_NATIVE_PLUGINS[(string)$slug])) $st[(string)$slug] = true;
        }
        cmsSaveActivePlugins($pdo, $sub, $st);
    }
    if (!empty($design['custom_css'])) {
        $s = cmsGetSettings($pdo, $sub);
        $s['custom_css'] = str_ireplace('</style', '', (string)$design['custom_css']);
        cmsSaveSettings($pdo, $sub, $s);
    }
    $blocks = [];
    foreach ((array)$design['blocks'] as $i => $blk) {
        if (!is_array($blk)) continue;
        if (empty($blk['id'])) $blk['id'] = 'blk_ai_' . ($i + 1);
        $blocks[] = $blk;
    }
    return cmsSaveContent($pdo, $sub, [
        'type' => $targetType === 'post' ? 'post' : 'page',
        'status' => $status === 'draft' ? 'draft' : 'published',
        'title' => trim((string)($design['title'] ?? '')) ?: 'AI Designed Page',
        'excerpt' => trim((string)($design['excerpt'] ?? '')),
        'blocks' => $blocks,
        'author_id' => $authorId,
        'seo_title' => trim((string)($design['seo_title'] ?? '')),
        'seo_description' => trim((string)($design['seo_description'] ?? '')),
    ]);
}
