<?php
declare(strict_types=1);

header('Content-Type: application/json; charset=utf-8');
header('Access-Control-Allow-Origin: *');
header('Access-Control-Allow-Methods: GET, POST, OPTIONS');
header('Access-Control-Allow-Headers: Content-Type');

if ($_SERVER['REQUEST_METHOD'] === 'OPTIONS') {
    http_response_code(204);
    exit;
}

$storeDir = __DIR__ . '/../telemetry_store';
if (!is_dir($storeDir)) {
    @mkdir($storeDir, 0750, true);
}

$dbPath = $storeDir . '/telemetry.sqlite';
try {
    $pdo = new PDO('sqlite:' . $dbPath);
    $pdo->setAttribute(PDO::ATTR_ERRMODE, PDO::ERRMODE_EXCEPTION);
    $pdo->exec("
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
        )
    ");
} catch (Throwable $e) {
    http_response_code(500);
    echo json_encode(['error' => 'Telemetry store unavailable']);
    exit;
}

$action = $_GET['action'] ?? '';
if ($action === '') {
    $uri = $_SERVER['REQUEST_URI'] ?? '';
    if (preg_match('#/api/telemetry/(ping|stats|badge)#', $uri, $m)) {
        $action = $m[1];
    }
}

if ($action === 'ping' && $_SERVER['REQUEST_METHOD'] === 'POST') {
    $raw = file_get_contents('php://input');
    $data = json_decode($raw ?: '', true);
    if (!is_array($data)) {
        http_response_code(400);
        echo json_encode(['error' => 'Invalid JSON']);
        exit;
    }
    $id = trim((string)($data['instance_id'] ?? ''));
    if (!preg_match('/^[a-zA-Z0-9_-]{8,64}$/', $id)) {
        http_response_code(400);
        echo json_encode(['error' => 'Invalid instance_id']);
        exit;
    }
    $version = substr(preg_replace('/[^a-zA-Z0-9._-]/', '', (string)($data['version'] ?? '1.0.0')), 0, 24);
    $os = substr(preg_replace('/[^a-zA-Z0-9_-]/', '', (string)($data['os'] ?? 'unknown')), 0, 24);
    $arch = substr(preg_replace('/[^a-zA-Z0-9_-]/', '', (string)($data['arch'] ?? 'unknown')), 0, 24);
    $theme = substr(preg_replace('/[^a-zA-Z0-9_-]/', '', (string)($data['active_theme'] ?? 'modern_saas')), 0, 48);
    $posts = max(0, min(100000, (int)($data['posts_count'] ?? 0)));
    $pages = max(0, min(100000, (int)($data['pages_count'] ?? 0)));

    $stmt = $pdo->prepare("
        INSERT INTO telemetry_instances (instance_id, version, os, arch, active_theme, posts_count, pages_count, pings_count, first_seen, last_seen)
        VALUES (:id, :ver, :os, :arch, :theme, :posts, :pages, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
        ON CONFLICT(instance_id) DO UPDATE SET
            version = excluded.version,
            os = excluded.os,
            arch = excluded.arch,
            active_theme = excluded.active_theme,
            posts_count = excluded.posts_count,
            pages_count = excluded.pages_count,
            pings_count = telemetry_instances.pings_count + 1,
            last_seen = CURRENT_TIMESTAMP
    ");
    $stmt->execute([
        ':id' => $id,
        ':ver' => $version,
        ':os' => $os,
        ':arch' => $arch,
        ':theme' => $theme,
        ':posts' => $posts,
        ':pages' => $pages,
    ]);
    echo json_encode(['status' => 'ok']);
    exit;
}

function fetchStats(PDO $pdo): array {
    $row = $pdo->query("SELECT COUNT(*) AS total, COALESCE(SUM(posts_count),0) AS posts, COALESCE(SUM(pages_count),0) AS pages FROM telemetry_instances")->fetch(PDO::FETCH_ASSOC);
    $a30 = (int)$pdo->query("SELECT COUNT(*) FROM telemetry_instances WHERE last_seen >= datetime('now', '-30 days')")->fetchColumn();
    $a24 = (int)$pdo->query("SELECT COUNT(*) FROM telemetry_instances WHERE last_seen >= datetime('now', '-1 day')")->fetchColumn();

    $byTheme = [];
    foreach ($pdo->query("SELECT active_theme AS label, COUNT(*) AS count FROM telemetry_instances WHERE active_theme != '' GROUP BY active_theme ORDER BY count DESC LIMIT 8") as $r) {
        $byTheme[] = ['label' => $r['label'], 'count' => (int)$r['count']];
    }
    $byOS = [];
    foreach ($pdo->query("SELECT os AS label, COUNT(*) AS count FROM telemetry_instances WHERE os != '' GROUP BY os ORDER BY count DESC LIMIT 8") as $r) {
        $byOS[] = ['label' => $r['label'], 'count' => (int)$r['count']];
    }
    return [
        'total_installations' => (int)($row['total'] ?? 0),
        'active_30d' => $a30,
        'active_24h' => $a24,
        'total_posts' => (int)($row['posts'] ?? 0),
        'total_pages' => (int)($row['pages'] ?? 0),
        'by_theme' => $byTheme,
        'by_os' => $byOS,
    ];
}

if ($action === 'badge') {
    $stats = fetchStats($pdo);
    echo json_encode([
        'schemaVersion' => 1,
        'label' => 'active sites',
        'message' => (string)$stats['total_installations'],
        'color' => 'ea580c',
    ]);
    exit;
}

echo json_encode(fetchStats($pdo));
