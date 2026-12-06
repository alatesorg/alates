<?php
declare(strict_types=1);

function rEsc(string $s): string {
    return htmlspecialchars($s, ENT_QUOTES | ENT_SUBSTITUTE, 'UTF-8');
}

function rSafeURL(string $u): string {
    $u = trim($u);
    if ($u === '') return '';
    if (preg_match('/^\s*javascript:/i', $u)) return '#';
    return $u;
}

function rSafeColor(string $c, string $fallback = '#0f172a'): string {
    $c = trim($c);
    return preg_match('/^#[0-9a-fA-F]{3,8}$/', $c) ? $c : $fallback;
}

function rSafeAlign(string $a): string {
    return in_array($a, ['left', 'center', 'right'], true) ? $a : 'left';
}

function rSanitizeHTML(string $html): string {
    $html = preg_replace('#<script\b[^>]*>.*?</script>#is', '', $html) ?? '';
    $html = preg_replace('#<style\b[^>]*>.*?</style>#is', '', $html) ?? '';
    $html = preg_replace('#\son[a-z]+\s*=\s*(?:"[^"]*"|\'[^\']*\'|[^\s>]+)#i', '', $html) ?? '';
    $html = preg_replace('#javascript\s*:#i', 'blocked:', $html) ?? '';
    return strip_tags($html, '<section><div><span><p><br><strong><em><b><i><u><s><hr><ul><ol><li><a><h2><h3><h4><blockquote><code><pre><article><table><thead><tbody><tr><th><td><figure><figcaption><img>');
}

function rIconSVG(string $icon): string {
    $map = [
        'zap' => '<polygon points="13 2 3 14 12 14 11 22 21 10 12 10 13 2"/>',
        'layers' => '<polygon points="12 2 2 7 12 12 22 7 12 2"/><polyline points="2 17 12 22 22 17"/><polyline points="2 12 12 17 22 12"/>',
        'globe' => '<circle cx="12" cy="12" r="10"/><line x1="2" y1="12" x2="22" y2="12"/><path d="M12 2a15.3 15.3 0 0 1 4 10 15.3 15.3 0 0 1-4 10 15.3 15.3 0 0 1-4-10 15.3 15.3 0 0 1 4-10z"/>',
        'trending' => '<polyline points="23 6 13.5 15.5 8.5 10.5 1 18"/><polyline points="17 6 23 6 23 12"/>',
        'award' => '<circle cx="12" cy="8" r="7"/><polyline points="8.21 13.89 7 23 12 20 17 23 15.79 13.88"/>',
        'users' => '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
        'mic' => '<path d="M12 1a3 3 0 0 0-3 3v8a3 3 0 0 0 6 0V4a3 3 0 0 0-3-3z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><line x1="12" y1="19" x2="12" y2="23"/>',
        'book' => '<path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/>',
        'code' => '<polyline points="16 18 22 12 16 6"/><polyline points="8 6 2 12 8 18"/>',
        'check' => '<polyline points="20 6 9 17 4 12"/>',
    ];
    $body = $map[$icon] ?? $map['layers'];
    return '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' . $body . '</svg>';
}

function rWrapStyle(string $inner, array $blk): string {
    $st = is_array($blk['styles'] ?? null) ? $blk['styles'] : [];
    if (!$st) return $inner;
    $css = [];
    if (!empty($st['bgColor']) && preg_match('/^#[0-9a-fA-F]{3,8}$/', (string)$st['bgColor'])) $css[] = 'background:' . $st['bgColor'];
    if (!empty($st['textColor']) && preg_match('/^#[0-9a-fA-F]{3,8}$/', (string)$st['textColor'])) $css[] = 'color:' . $st['textColor'];
    foreach (['fontSize' => 'font-size', 'borderRadius' => 'border-radius', 'marginTop' => 'margin-top', 'marginBottom' => 'margin-bottom', 'paddingTop' => 'padding-top', 'paddingBottom' => 'padding-bottom'] as $k => $prop) {
        if (!empty($st[$k]) && preg_match('/^\d{1,3}$/', (string)$st[$k])) $css[] = $prop . ':' . $st[$k] . 'px';
    }
    $cls = 'gp-el-wrap';
    if (!empty($st['animation']) && in_array($st['animation'], ['fade', 'slide', 'zoom'], true)) {
        $cls .= ' gp-anim-' . $st['animation'];
    }
    $styleAttr = $css ? ' style="' . rEsc(implode(';', $css)) . '"' : '';
    return '<div class="' . $cls . '"' . $styleAttr . '>' . $inner . '</div>';
}

function rRenderSingleBlock(array $blk, PDO $pdo, string $sub, string $pageSlug, bool $contactActive): string {
    $type = (string)($blk['type'] ?? '');
    $p = is_array($blk['props'] ?? null) ? $blk['props'] : [];

    switch ($type) {
        case 'hero':
            $badge = (string)($p['badge'] ?? '');
            $title = (string)($p['title'] ?? 'Your Headline Here');
            $subtitle = (string)($p['subtitle'] ?? '');
            $btnText = (string)($p['buttonText'] ?? '');
            $btnUrl = rSafeURL((string)($p['buttonUrl'] ?? '#'));
            $secText = (string)($p['secText'] ?? '');
            $secUrl = rSafeURL((string)($p['secUrl'] ?? '#'));
            $sideImg = rSafeURL((string)($p['sideImage'] ?? ''));
            $bgImg = rSafeURL((string)($p['bgImage'] ?? ''));
            $caption = (string)($p['caption'] ?? '');
            $align = rSafeAlign((string)($p['align'] ?? 'center'));
            $bg = rSafeColor((string)($p['bgColor'] ?? '#0f172a'), '#0f172a');
            $fg = rSafeColor((string)($p['textColor'] ?? '#ffffff'), '#ffffff');

            $splitCls = '';
            $heroStyle = "background-color:{$bg};color:{$fg};";
            if ($sideImg !== '') {
                $splitCls = ' gp-hero-split';
                $align = 'left';
            } elseif ($bgImg !== '') {
                $splitCls = ' gp-hero-cover';
                $heroStyle = "background-color:{$bg};background-image:linear-gradient(105deg,rgba(10,15,24,0.86) 0%,rgba(10,15,24,0.68) 55%,rgba(10,15,24,0.45) 100%),url('" . rEsc($bgImg) . "');background-size:cover;background-position:center;color:{$fg};";
            }
            $out = "<section class=\"gp-block gp-hero{$splitCls} gp-align-{$align}\" style=\"{$heroStyle}\"><div class=\"gp-container gp-hero-wrap\"><div class=\"gp-hero-inner\">";
            if ($badge !== '') $out .= '<span class="gp-hero-badge">' . rEsc($badge) . '</span>';
            $out .= '<h1>' . rEsc($title) . '</h1>';
            if ($subtitle !== '') $out .= '<div class="gp-hero-sub">' . rSanitizeHTML($subtitle) . '</div>';
            if ($btnText !== '' || $secText !== '') {
                $out .= '<div class="gp-hero-actions">';
                if ($btnText !== '') $out .= '<a class="gp-btn gp-btn-primary" href="' . rEsc($btnUrl) . '">' . rEsc($btnText) . '</a>';
                if ($secText !== '') $out .= '<a class="gp-btn gp-btn-ghost" href="' . rEsc($secUrl) . '">' . rEsc($secText) . '</a>';
                $out .= '</div>';
            }
            $out .= '</div>';
            if ($sideImg !== '') {
                $out .= '<div class="gp-hero-media"><img src="' . rEsc($sideImg) . '" alt="' . rEsc($title) . '">';
                if ($caption !== '') $out .= '<div class="gp-hero-caption">' . rEsc($caption) . '</div>';
                $out .= '</div>';
            }
            $out .= '</div></section>';
            return rWrapStyle($out, $blk);

        case 'heading':
            $lvl = in_array(($p['level'] ?? 'h2'), ['h1', 'h2', 'h3', 'h4'], true) ? $p['level'] : 'h2';
            $align = rSafeAlign((string)($p['align'] ?? 'left'));
            return "<{$lvl} class=\"gp-block gp-heading gp-align-{$align}\">" . rEsc((string)($p['text'] ?? 'Heading')) . "</{$lvl}>";

        case 'paragraph':
            $raw = (string)($p['html'] ?? '');
            if ($raw === '') $raw = '<p>' . rEsc((string)($p['text'] ?? '')) . '</p>';
            $align = rSafeAlign((string)($p['align'] ?? 'left'));
            return '<div class="gp-block gp-paragraph gp-align-' . $align . '">' . rSanitizeHTML($raw) . '</div>';

        case 'image':
            $src = rSafeURL((string)($p['src'] ?? ''));
            if ($src === '') return '';
            $cap = (string)($p['caption'] ?? '');
            return '<figure class="gp-block gp-image"><img src="' . rEsc($src) . '" alt="' . rEsc((string)($p['alt'] ?? '')) . '" loading="lazy">' . ($cap !== '' ? '<figcaption>' . rEsc($cap) . '</figcaption>' : '') . '</figure>';

        case 'button':
            $style = in_array(($p['style'] ?? 'primary'), ['primary', 'outline', 'dark'], true) ? $p['style'] : 'primary';
            $align = rSafeAlign((string)($p['align'] ?? 'left'));
            return '<div class="gp-block gp-btn-wrap gp-align-' . $align . '"><a class="gp-btn gp-btn-' . $style . '" href="' . rEsc(rSafeURL((string)($p['url'] ?? '#'))) . '">' . rEsc((string)($p['text'] ?? 'Click Here')) . '</a></div>';

        case 'columns':
            $cols = max(2, min(4, (int)($p['columns'] ?? 2)));
            $children = is_array($blk['children'] ?? null) ? $blk['children'] : [];
            $out = "<div class=\"gp-block gp-columns gp-cols-{$cols}\">";
            for ($i = 0; $i < $cols; $i++) {
                $out .= '<div class="gp-col">';
                if (!empty($children[$i]) && is_array($children[$i])) {
                    foreach ($children[$i] as $ch) {
                        $out .= rRenderSingleBlock($ch, $pdo, $sub, $pageSlug, $contactActive);
                    }
                }
                $out .= '</div>';
            }
            $out .= '</div>';
            return rWrapStyle($out, $blk);

        case 'cards':
            $heading = (string)($p['heading'] ?? '');
            $subTxt = (string)($p['subheading'] ?? '');
            $variant = (string)($p['variant'] ?? 'default');
            $out = '<section class="gp-block gp-cards-section gp-cards-' . rEsc($variant) . '">';
            if ($heading !== '') $out .= '<h2 class="gp-section-title">' . rEsc($heading) . '</h2>';
            if ($subTxt !== '') $out .= '<p class="gp-section-sub">' . rEsc($subTxt) . '</p>';
            $out .= '<div class="gp-cards-grid">';
            foreach ((array)($p['items'] ?? []) as $i => $m) {
                if (!is_array($m)) continue;
                $out .= '<div class="gp-card">';
                if ($variant === 'numbered') {
                    $out .= '<div class="gp-card-num">' . rEsc((string)($m['num'] ?? sprintf('%02d', $i + 1))) . '</div>';
                } else {
                    $out .= '<div class="gp-card-icon">' . rIconSVG((string)($m['icon'] ?? 'layers')) . '</div>';
                }
                $out .= '<h3>' . rEsc((string)($m['title'] ?? 'Feature')) . '</h3>';
                $out .= '<div class="gp-card-desc">' . rSanitizeHTML((string)($m['desc'] ?? '')) . '</div></div>';
            }
            $out .= '</div></section>';
            return rWrapStyle($out, $blk);

        case 'quote':
            $author = (string)($p['author'] ?? '');
            return '<blockquote class="gp-block gp-quote"><div class="gp-quote-body">' . rSanitizeHTML((string)($p['text'] ?? '')) . '</div>' . ($author !== '' ? '<cite>— ' . rEsc($author) . '</cite>' : '') . '</blockquote>';

        case 'divider':
            $h = max(4, min(200, (int)($p['height'] ?? 24)));
            return ($p['line'] ?? true) ? "<hr class=\"gp-block gp-divider\" style=\"margin:{$h}px 0;\">" : "<div class=\"gp-block gp-spacer\" style=\"height:{$h}px;\"></div>";

        case 'spacer':
            $h = max(4, min(400, (int)($p['height'] ?? 40)));
            return "<div class=\"gp-block gp-spacer\" style=\"height:{$h}px;\"></div>";

        case 'icon_box':
            $align = rSafeAlign((string)($p['align'] ?? 'center'));
            return rWrapStyle('<div class="gp-block gp-icon-box gp-align-' . $align . '"><div class="gp-icon-circle">' . rIconSVG((string)($p['icon'] ?? 'layers')) . '</div><h3>' . rEsc((string)($p['title'] ?? 'Icon Box')) . '</h3><div class="gp-icon-desc">' . rSanitizeHTML((string)($p['description'] ?? '')) . '</div></div>', $blk);

        case 'accordion':
            $out = '<div class="gp-block gp-accordion">';
            if (!empty($p['heading'])) $out .= '<h3 class="gp-accordion-head">' . rEsc((string)$p['heading']) . '</h3>';
            foreach ((array)($p['items'] ?? []) as $i => $m) {
                if (!is_array($m)) continue;
                $open = $i === 0 ? ' open' : '';
                $out .= '<details class="gp-acc-item"' . $open . '><summary>' . rEsc((string)($m['title'] ?? 'Question')) . '</summary><div class="gp-acc-body">' . rSanitizeHTML((string)($m['content'] ?? '')) . '</div></details>';
            }
            return rWrapStyle($out . '</div>', $blk);

        case 'counter':
            $align = rSafeAlign((string)($p['align'] ?? 'center'));
            return rWrapStyle('<div class="gp-block gp-counter gp-align-' . $align . '"><div class="gp-counter-ico">' . rIconSVG((string)($p['icon'] ?? 'trending')) . '</div><div class="gp-counter-num">' . rEsc((string)($p['number'] ?? '100')) . '<span>' . rEsc((string)($p['suffix'] ?? '+')) . '</span></div><div class="gp-counter-title">' . rEsc((string)($p['title'] ?? 'Metric')) . '</div></div>', $blk);

        case 'progress':
            $pct = max(0, min(100, (int)($p['percent'] ?? 85)));
            $bc = rSafeColor((string)($p['barColor'] ?? '#2563eb'), '#2563eb');
            return rWrapStyle('<div class="gp-block gp-progress"><div class="gp-progress-top"><span>' . rEsc((string)($p['title'] ?? 'Progress')) . '</span><span>' . $pct . '%</span></div><div class="gp-progress-track"><div class="gp-progress-fill" style="width:' . $pct . '%;background:' . $bc . ';"></div></div></div>', $blk);

        case 'maps':
            $addr = (string)($p['address'] ?? 'Jakarta, Indonesia');
            $h = max(150, min(700, (int)($p['height'] ?? 320)));
            $src = 'https://maps.google.com/maps?q=' . rawurlencode($addr) . '&output=embed';
            return rWrapStyle('<div class="gp-block gp-maps"><div class="gp-maps-bar"><span>Location</span><strong>' . rEsc($addr) . '</strong></div><iframe src="' . rEsc($src) . '" style="width:100%;height:' . $h . 'px;border:0;" loading="lazy"></iframe></div>', $blk);

        case 'pricing':
            $out = '<section class="gp-block gp-pricing-sec">';
            if (!empty($p['heading'])) $out .= '<h2 class="gp-section-title">' . rEsc((string)$p['heading']) . '</h2>';
            $out .= '<div class="gp-pricing-grid">';
            $chk = rIconSVG('check');
            foreach ((array)($p['plans'] ?? []) as $m) {
                if (!is_array($m)) continue;
                $feat = !empty($m['featured']);
                $out .= '<div class="gp-price-card' . ($feat ? ' featured' : '') . '">' . ($feat ? '<span class="gp-price-pop">Recommended</span>' : '');
                $out .= '<h3>' . rEsc((string)($m['name'] ?? 'Plan')) . '</h3><div class="gp-price-val">' . rEsc((string)($m['price'] ?? '$49')) . '<span>' . rEsc((string)($m['period'] ?? '/mo')) . '</span></div><ul class="gp-price-list">';
                foreach ((array)($m['features'] ?? []) as $f) {
                    $out .= '<li><span class="gp-chk">' . $chk . '</span><span>' . rEsc((string)$f) . '</span></li>';
                }
                $btnCls = $feat ? 'gp-btn-primary' : 'gp-btn-outline';
                $out .= '</ul><a class="gp-btn ' . $btnCls . '" style="width:100%;" href="' . rEsc(rSafeURL((string)($m['buttonUrl'] ?? '#contact'))) . '">' . rEsc((string)($m['buttonText'] ?? 'Choose Plan')) . '</a></div>';
            }
            return rWrapStyle($out . '</div></section>', $blk);

        case 'team':
            $out = '<section class="gp-block gp-team-sec">';
            if (!empty($p['heading'])) $out .= '<h2 class="gp-section-title">' . rEsc((string)$p['heading']) . '</h2>';
            $out .= '<div class="gp-team-grid">';
            foreach ((array)($p['members'] ?? []) as $m) {
                if (!is_array($m)) continue;
                $av = rSafeURL((string)($m['avatar'] ?? '/static/img/demos/portrait-1.jpg'));
                $out .= '<div class="gp-team-card"><div class="gp-team-media"><img src="' . rEsc($av) . '" alt="' . rEsc((string)($m['name'] ?? '')) . '" class="gp-team-avatar" loading="lazy"></div><div class="gp-team-info"><div class="gp-team-role">' . rEsc((string)($m['role'] ?? '')) . '</div><h3>' . rEsc((string)($m['name'] ?? 'Member')) . '</h3>' . (!empty($m['bio']) ? '<p>' . rEsc((string)$m['bio']) . '</p>' : '') . '</div></div>';
            }
            return rWrapStyle($out . '</div></section>', $blk);

        case 'schedule':
            $out = '<section id="agenda" class="gp-block gp-schedule-sec">';
            if (!empty($p['heading'])) $out .= '<h2 class="gp-section-title">' . rEsc((string)$p['heading']) . '</h2>';
            $out .= '<div class="gp-schedule-grid">';
            foreach ((array)($p['days'] ?? []) as $day) {
                $out .= '<div class="gp-schedule-day"><div class="gp-schedule-day-head"><span>' . rEsc((string)($day['date'] ?? 'Day 1')) . '</span><h3>' . rEsc((string)($day['title'] ?? 'Agenda')) . '</h3></div><div class="gp-schedule-list">';
                foreach ((array)($day['sessions'] ?? []) as $s) {
                    $out .= '<div class="gp-schedule-row"><div class="gp-sch-time">' . rEsc((string)($s['time'] ?? '09:00')) . '</div><div class="gp-sch-body">' . (!empty($s['track']) ? '<span class="gp-sch-track">' . rEsc((string)$s['track']) . '</span>' : '') . '<div class="gp-sch-title">' . rEsc((string)($s['title'] ?? 'Session')) . '</div>' . (!empty($s['speaker']) ? '<div class="gp-sch-speaker">' . rEsc((string)$s['speaker']) . '</div>' : '') . '</div></div>';
                }
                $out .= '</div></div>';
            }
            return rWrapStyle($out . '</div></section>', $blk);

        case 'logos':
            $out = '<section class="gp-block gp-logos-bar">';
            if (!empty($p['title'])) $out .= '<div class="gp-logos-title">' . rEsc((string)$p['title']) . '</div>';
            $out .= '<div class="gp-logos-row">';
            foreach ((array)($p['items'] ?? []) as $name) {
                $out .= '<div class="gp-logo-item"><span>' . rEsc((string)$name) . '</span></div>';
            }
            return rWrapStyle($out . '</div></section>', $blk);

        case 'posts_feed':
            $heading = (string)($p['heading'] ?? 'Latest Posts');
            $limit = max(1, min(12, (int)($p['limit'] ?? 3)));
            $posts = cmsListContents($pdo, $sub, 'post', 'published', '', $limit);
            $out = '<section class="gp-block gp-posts-feed">';
            if ($heading !== '') $out .= '<div class="gp-feed-header"><h2>' . rEsc($heading) . '</h2><a href="/blog">View all articles →</a></div>';
            if (!$posts) {
                $out .= '<p class="gp-muted">No published posts yet.</p>';
            } else {
                $out .= '<div class="gp-posts-grid">';
                foreach ($posts as $post) {
                    $link = '/post/' . rEsc($post['slug']);
                    $out .= '<article class="gp-post-card">';
                    if ($post['featured_image'] !== '') $out .= '<a href="' . $link . '" class="gp-post-thumb"><img src="' . rEsc($post['featured_image']) . '" alt="' . rEsc($post['title']) . '" loading="lazy"></a>';
                    $out .= '<div class="gp-post-body"><span class="gp-post-cat">' . rEsc($post['category_name'] ?: 'Journal') . '</span><h3><a href="' . $link . '">' . rEsc($post['title']) . '</a></h3>';
                    if ($post['excerpt'] !== '') $out .= '<p>' . rEsc(strip_tags($post['excerpt'])) . '</p>';
                    $out .= '<div class="gp-post-meta">' . rEsc($post['author_name'] ?: ucfirst($sub)) . ' &bull; ' . rEsc(substr($post['created_at'], 0, 10)) . '</div></div></article>';
                }
                $out .= '</div>';
            }
            return rWrapStyle($out . '</section>', $blk);

        case 'contact_form':
            if (!$contactActive) return '<div class="gp-block gp-notice">Relay Forms plugin is currently deactivated.</div>';
            $heading = (string)($p['heading'] ?? 'Contact Us');
            $subTxt = (string)($p['subheading'] ?? '');
            $btnTxt = (string)($p['buttonText'] ?? 'Send Message');
            return '<section id="contact" class="gp-block gp-contact-box"><h2>' . rEsc($heading) . '</h2>' . ($subTxt !== '' ? '<div class="gp-muted" style="margin-bottom:10px;">' . rSanitizeHTML($subTxt) . '</div>' : '') . '<form class="gp-contact-form" data-page="' . rEsc($pageSlug) . '" onsubmit="return gpSubmitContact(event, this)"><div class="gp-form-row"><input type="text" name="name" placeholder="Your Name" required><input type="email" name="email" placeholder="Your Email" required></div><textarea name="message" rows="4" placeholder="Write your message..." required></textarea><button type="submit" class="gp-btn gp-btn-primary">' . rEsc($btnTxt) . '</button><div class="gp-contact-status" aria-live="polite"></div></form></section>';

        case 'html':
            return '<div class="gp-block gp-custom-html">' . rSanitizeHTML((string)($p['html'] ?? '')) . '</div>';

        case 'ad_banner':
            return '<div class="gp-block gp-ad-block"><div class="gp-ad-box"><div class="gp-ad-label">' . rEsc((string)($p['badgeText'] ?? 'Sponsored')) . '</div><div class="gp-ad-promo" style="background:' . rSafeColor((string)($p['bgColor'] ?? '#1e293b')) . ';color:' . rSafeColor((string)($p['textColor'] ?? '#ffffff'), '#ffffff') . ';"><h4>' . rEsc((string)($p['headline'] ?? 'Sponsored Spotlight')) . '</h4><p>' . rEsc((string)($p['description'] ?? '')) . '</p><a href="' . rEsc(rSafeURL((string)($p['linkUrl'] ?? '#'))) . '" class="gp-btn gp-btn-primary gp-ad-btn">' . rEsc((string)($p['buttonText'] ?? 'Learn More')) . '</a></div></div></div>';

        case 'sidebar_menu':
            $items = cmsListMenu($pdo, $sub, (string)($p['menu_location'] ?? 'sidebar'));
            $out = '<div class="gp-block gp-widget-box"><h3>' . rEsc((string)($p['title'] ?? 'Navigation')) . '</h3><ul class="gp-widget-list">';
            foreach ($items as $it) $out .= '<li><a href="' . rEsc($it['url']) . '">' . rEsc($it['label']) . '</a></li>';
            return $out . '</ul></div>';

        default:
            return '';
    }
}

function rRenderBlocks(array $blocks, PDO $pdo, string $sub, string $pageSlug, bool $contactActive): string {
    $out = '';
    foreach ($blocks as $idx => $blk) {
        if (!is_array($blk)) continue;
        $inner = rRenderSingleBlock($blk, $pdo, $sub, $pageSlug, $contactActive);
        if ($inner === '') continue;
        if (($blk['type'] ?? '') === 'hero') {
            $out .= $inner;
            continue;
        }
        $alt = ($idx % 2 === 1) ? 'gp-band-odd' : 'gp-band-even';
        $out .= '<div class="gp-band gp-band-' . rEsc((string)$blk['type']) . ' ' . $alt . '"><div class="gp-container">' . $inner . '</div></div>';
    }
    return $out;
}

function rRenderWidgets(string $area, array $widgets, PDO $pdo, string $sub): string {
    $out = '';
    foreach ($widgets as $w) {
        if (empty($w['active'])) continue;
        $p = is_array($w['props']) ? $w['props'] : [];
        if ($w['type'] === 'sidebar_menu') {
            $items = cmsListMenu($pdo, $sub, (string)($p['menu_location'] ?? 'sidebar'));
            $out .= '<div class="gp-widget-box"><h3>' . rEsc((string)$w['title']) . '</h3><ul class="gp-widget-list">';
            foreach ($items as $it) $out .= '<li><a href="' . rEsc($it['url']) . '">' . rEsc($it['label']) . '</a></li>';
            $out .= '</ul></div>';
        } elseif ($w['type'] === 'categories') {
            $cats = cmsListCategories($pdo, $sub);
            $out .= '<div class="gp-widget-box"><h3>' . rEsc((string)$w['title']) . '</h3><ul class="gp-widget-list">';
            foreach ($cats as $c) $out .= '<li><a href="/category/' . rEsc($c['slug']) . '"><span>' . rEsc($c['name']) . '</span><span class="gp-count">' . (int)$c['post_count'] . '</span></a></li>';
            $out .= '</ul></div>';
        } elseif ($w['type'] === 'recent_posts') {
            $posts = cmsListContents($pdo, $sub, 'post', 'published', '', 5);
            $out .= '<div class="gp-widget-box"><h3>' . rEsc((string)$w['title']) . '</h3><ul class="gp-widget-list">';
            foreach ($posts as $post) $out .= '<li><a href="/post/' . rEsc($post['slug']) . '">' . rEsc($post['title']) . '</a></li>';
            $out .= '</ul></div>';
        } elseif ($w['type'] === 'text_html') {
            $out .= '<div class="gp-widget-box"><h3>' . rEsc((string)$w['title']) . '</h3><div>' . rSanitizeHTML((string)($p['html'] ?? '')) . '</div></div>';
        } elseif ($w['type'] === 'ad_banner') {
            $out .= '<div class="gp-widget-box">' . rRenderSingleBlock(['type' => 'ad_banner', 'props' => $p], $pdo, $sub, '', true) . '</div>';
        }
    }
    return $out;
}

function injectTOCForHTML(string $html): string {
    if (trim($html) === '' || stripos($html, 'gp-toc') !== false) return $html;
    $items = [];
    $idx = 0;
    $updated = preg_replace_callback('#<(h[23])([^>]*)>(.*?)</\1>#is', function ($m) use (&$items, &$idx) {
        $idx++;
        $tag = strtolower($m[1]);
        $attrs = $m[2];
        $inner = $m[3];
        $title = trim(preg_replace('/\s+/', ' ', strip_tags($inner)) ?? '');
        if ($title === '') return $m[0];
        $id = '';
        if (preg_match('/id\s*=\s*["\']([^"\']+)["\']/i', $attrs, $im)) {
            $id = $im[1];
        } else {
            $slug = trim(preg_replace('/[^a-z0-9]+/', '-', strtolower($title)) ?? '', '-');
            $id = 'toc-' . ($slug ?: 'sec') . '-' . $idx;
            $attrs .= ' id="' . rEsc($id) . '"';
        }
        $items[] = ['tag' => $tag, 'id' => $id, 'title' => $title];
        return '<' . $tag . $attrs . '>' . $inner . '</' . $tag . '>';
    }, $html);
    if (!is_string($updated) || count($items) < 2) return $html;
    $nav = '<nav class="gp-toc" aria-label="Table of Contents"><div class="gp-toc-title">Table of Contents</div><ul>';
    foreach ($items as $it) {
        $cls = $it['tag'] === 'h3' ? 'gp-toc-h3' : 'gp-toc-h2';
        $nav .= '<li class="' . $cls . '"><a href="#' . rEsc($it['id']) . '">' . rEsc($it['title']) . '</a></li>';
    }
    return $nav . '</ul></nav>' . $updated;
}
