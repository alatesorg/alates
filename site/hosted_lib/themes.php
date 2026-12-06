<?php
declare(strict_types=1);

function hostedAvailableThemes(string $activeSlug): array {
    $themes = [
        [
            'slug' => 'bisnis_agency',
            'name' => 'Conseil BizPro',
            'category' => 'Business',
            'inspired_by' => 'Alates Executive Suite',
            'ideal_for' => 'Management Consulting, Advisory Firms, B2B Strategy & Studios',
            'description' => 'Editorial consulting theme pairing warm alabaster surfaces, deep emerald-slate bands, serif accents, numbered practice areas, and executive portraits.',
            'features' => ['Editorial Split Executive Hero', 'Monochrome Client Wordmarks', 'Numbered Practice Grid', 'Leadership Portrait Cards', 'Transparent Retainer Tiers', 'Executive Advisory Form'],
            'color_swatches' => ['#0f2421', '#c84b31', '#f7f5f0', '#ffffff'],
            'sections_count' => 9,
            'preview_bg' => 'linear-gradient(135deg, #0f2421 0%, #1d3c36 100%)',
            'accent' => '#0f2421',
            'primary_color' => '#c84b31',
            'is_premium' => true,
            'demo_available' => true,
        ],
        [
            'slug' => 'conference_pro',
            'name' => 'Eventix Summit Pro',
            'category' => 'Conference',
            'inspired_by' => 'Alates Events Suite',
            'ideal_for' => 'Tech Summits, Industry Conventions, Forums & Executive Symposia',
            'description' => 'Stage-driven event theme with obsidian auditorium hero, structured multi-day timetable, speaker portrait grid, ticket tiers, and venue guide.',
            'features' => ['Full-Bleed Stage Hero', 'Structured Agenda Timetable', 'Keynote Speaker Portraits', 'Delegate Pass Tiers', 'Event FAQ Accordion', 'Venue Map + Registration'],
            'color_swatches' => ['#0a0a12', '#5b21b6', '#d97706', '#f6f7fb'],
            'sections_count' => 8,
            'preview_bg' => 'linear-gradient(135deg, #0a0a12 0%, #3b1c7a 100%)',
            'accent' => '#0f172a',
            'primary_color' => '#5b21b6',
            'is_premium' => true,
            'demo_available' => true,
        ],
        [
            'slug' => 'berita_news',
            'name' => 'WartaPress Magazine',
            'category' => 'News & Magazine',
            'inspired_by' => 'Alates Broadsheet Suite',
            'ideal_for' => 'Online Broadsheets, Financial Media Portals, Trade Journals & Magazines',
            'description' => 'Crisp broadsheet news portal featuring double-rule masthead, lead-story + headline-rail magazine grid, 728x90 ad slot, and editorial desks.',
            'features' => ['Broadsheet Edition Masthead', '728x90 Leaderboard Slot', 'Lead Story + Headlines Rail', 'Newsreader Serif Headlines', 'Editorial Desks Directory', 'Monetizable Sticky Sidebar'],
            'color_swatches' => ['#111827', '#b91c1c', '#f8fafc', '#ffffff'],
            'sections_count' => 6,
            'preview_bg' => 'linear-gradient(135deg, #111827 0%, #7f1d1d 100%)',
            'accent' => '#111827',
            'primary_color' => '#b91c1c',
            'is_premium' => true,
            'demo_available' => true,
        ],
        [
            'slug' => 'perusahaan_corp',
            'name' => 'Korpora Enterprise',
            'category' => 'Corporate',
            'inspired_by' => 'Alates Enterprise Suite',
            'ideal_for' => 'Global Corporations, Financial Institutions, Legal & Engineering Groups',
            'description' => 'Swiss architectural enterprise theme with steel-grid typography, institutional partner strip, compliance metrics, board portraits, and RFP contact.',
            'features' => ['Architectural Skyscraper Hero', 'Institutional Partner Strip', 'Tabular Compliance Metrics', 'Executive Board Grid', 'Governance FAQ', 'Enterprise RFP + HQ Map'],
            'color_swatches' => ['#0a192f', '#0369a1', '#f1f5f9', '#ffffff'],
            'sections_count' => 8,
            'preview_bg' => 'linear-gradient(135deg, #0a192f 0%, #0369a1 100%)',
            'accent' => '#0a192f',
            'primary_color' => '#0369a1',
            'is_premium' => true,
            'demo_available' => true,
        ],
        [
            'slug' => 'pendidikan_edu',
            'name' => 'Akademika Edu Pro',
            'category' => 'Education',
            'inspired_by' => 'Alates Academy Suite',
            'ideal_for' => 'Universities, Research Institutes, Preparatory Schools & Academies',
            'description' => 'Collegiate pine-and-gold university theme with parchment surfaces, serif display headings, degree catalog, and campus research dispatches.',
            'features' => ['Campus Atrium Hero', 'Collegiate Impact Figures', 'Degree & Fellowship Grid', 'Research & News Feed', 'Admissions & Aid FAQ', 'Prospectus Form + Campus Map'],
            'color_swatches' => ['#0c3532', '#b4832c', '#faf7f0', '#ffffff'],
            'sections_count' => 8,
            'preview_bg' => 'linear-gradient(135deg, #0c3532 0%, #115e59 100%)',
            'accent' => '#0c3532',
            'primary_color' => '#b4832c',
            'is_premium' => true,
            'demo_available' => true,
        ],
        [
            'slug' => 'modern_saas',
            'name' => 'Modern SaaS',
            'category' => 'Starter',
            'inspired_by' => 'Alates Core',
            'ideal_for' => 'SaaS Startups, Product Launches & Tech Landing Pages',
            'description' => 'Clean layout with rounded cards, spacious hero sections, and vibrant CTA buttons.',
            'features' => ['Split SaaS Hero', 'Feature Cards Grid', 'Pricing Tiers', 'Updates Blog Feed'],
            'color_swatches' => ['#ea580c', '#111827', '#2563eb', '#f8fafc'],
            'sections_count' => 4,
            'preview_bg' => 'linear-gradient(135deg, #0f172a 0%, #ea580c 100%)',
            'accent' => '#111827',
            'primary_color' => '#ea580c',
            'is_premium' => false,
            'demo_available' => true,
        ],
        [
            'slug' => 'minimalist',
            'name' => 'Minimalist Studio',
            'category' => 'Starter',
            'inspired_by' => 'Alates Core',
            'ideal_for' => 'Design Studios, Portfolios, Architects & Independent Creators',
            'description' => 'Ultra-clean monochrome design with generous whitespace and crisp borders.',
            'features' => ['Monochrome Studio Hero', '3-Col Icon Services', 'Selected Writing Feed'],
            'color_swatches' => ['#111827', '#475569', '#e2e8f0', '#ffffff'],
            'sections_count' => 3,
            'preview_bg' => 'linear-gradient(135deg, #334155 0%, #94a3b8 100%)',
            'accent' => '#111827',
            'primary_color' => '#111827',
            'is_premium' => false,
            'demo_available' => true,
        ],
        [
            'slug' => 'editorial',
            'name' => 'Editorial Press',
            'category' => 'Starter',
            'inspired_by' => 'Alates Core',
            'ideal_for' => 'Writers, Essayists, Literary Journals & Personal Publications',
            'description' => 'Warm magazine-style typography tailored for long-form writing and blogs.',
            'features' => ['Editorial Serif Typography', 'Featured Quote', 'Essay Feed + Sidebar'],
            'color_swatches' => ['#b45309', '#78350f', '#fef9ef', '#fffdf8'],
            'sections_count' => 4,
            'preview_bg' => 'linear-gradient(135deg, #78350f 0%, #d97706 100%)',
            'accent' => '#78350f',
            'primary_color' => '#b45309',
            'is_premium' => false,
            'demo_available' => true,
        ],
    ];
    foreach ($themes as &$t) {
        $t['active'] = ($t['slug'] === $activeSlug);
    }
    return $themes;
}

function hostedBuildThemeDemo(string $themeSlug, array $settings): array {
    $settings['active_theme'] = $themeSlug;
    $settings['show_sidebar'] = false;

    $paletteMap = [
        'bisnis_agency' => ['#c84b31', '#0f2421', 'system', 'Conseil BizPro Demo'],
        'conference_pro' => ['#5b21b6', '#0a0a12', 'system', 'Eventix Summit Pro Demo'],
        'berita_news' => ['#b91c1c', '#111827', 'serif', 'WartaPress Newsroom'],
        'perusahaan_corp' => ['#0369a1', '#0a192f', 'system', 'Korpora Enterprise Group'],
        'pendidikan_edu' => ['#b4832c', '#0c3532', 'serif', 'Akademika University'],
        'modern_saas' => ['#ea580c', '#111827', 'system', 'Modern SaaS Launch'],
        'minimalist' => ['#111827', '#111827', 'system', 'Minimalist Studio'],
        'editorial' => ['#b45309', '#78350f', 'serif', 'Editorial Journal'],
    ];
    $meta = $paletteMap[$themeSlug] ?? $paletteMap['bisnis_agency'];
    $settings['primary_color'] = $meta[0];
    $settings['accent_color'] = $meta[1];
    $settings['font_family'] = $meta[2];
    $title = $meta[3];
    if ($themeSlug === 'berita_news') {
        $settings['show_sidebar'] = true;
    }

    switch ($themeSlug) {
        case 'conference_pro':
            $blocks = [
                ['id' => 'cf_hero', 'type' => 'hero', 'props' => [
                    'badge' => 'OCTOBER 14-16  •  JAKARTA & GLOBAL STREAM',
                    'title' => 'Designing Resilient Systems & Sovereign Cloud Infrastructure',
                    'subtitle' => 'Three days of engineering keynotes, live architecture clinics, and leadership roundtables.',
                    'buttonText' => 'Reserve Delegate Pass', 'buttonUrl' => '#contact',
                    'secText' => 'Inspect Agenda', 'secUrl' => '#agenda',
                    'bgImage' => '/static/img/demos/hero-conference.jpg', 'bgColor' => '#0a0a12', 'textColor' => '#ffffff', 'align' => 'center',
                ]],
                ['id' => 'cf_stats', 'type' => 'columns', 'props' => ['columns' => 4, 'layout' => '25-25-25-25'], 'children' => [
                    [['id' => 'c1', 'type' => 'counter', 'props' => ['icon' => 'mic', 'number' => '42', 'suffix' => '', 'title' => 'Keynote Speakers', 'align' => 'center']]],
                    [['id' => 'c2', 'type' => 'counter', 'props' => ['icon' => 'users', 'number' => '2,500', 'suffix' => '+', 'title' => 'Engineers & CTOs', 'align' => 'center']]],
                    [['id' => 'c3', 'type' => 'counter', 'props' => ['icon' => 'layers', 'number' => '4', 'suffix' => '', 'title' => 'Technical Tracks', 'align' => 'center']]],
                    [['id' => 'c4', 'type' => 'counter', 'props' => ['icon' => 'globe', 'number' => '28', 'suffix' => '', 'title' => 'Countries', 'align' => 'center']]],
                ]],
                ['id' => 'cf_sch', 'type' => 'schedule', 'props' => [
                    'heading' => 'Conference Agenda',
                    'subheading' => 'Deep architectural sessions curated by practitioners.',
                    'days' => [
                        ['date' => 'Day 01', 'title' => 'Systems & Runtime Keynote', 'sessions' => [
                            ['time' => '09:00', 'track' => 'Keynote', 'title' => 'Single-Binary Platforms at Global Edge Scale', 'speaker' => 'Elena Vance'],
                            ['time' => '11:00', 'track' => 'Database', 'title' => 'Embedded SQLite WAL Patterns in Production', 'speaker' => 'Marcus Chen'],
                        ]],
                        ['date' => 'Day 02', 'title' => 'AI Workflows & Developer Tooling', 'sessions' => [
                            ['time' => '10:00', 'track' => 'AI Studio', 'title' => 'Structured Content Schemas for Claude MCP', 'speaker' => 'Nadia Karim'],
                            ['time' => '14:00', 'track' => 'Security', 'title' => 'Zero-Dependency Hardening & TLS Automation', 'speaker' => 'Henrik Lindqvist'],
                        ]],
                    ],
                ]],
                ['id' => 'cf_spk', 'type' => 'team', 'props' => [
                    'heading' => 'Featured Speakers',
                    'members' => [
                        ['name' => 'Elena Vance', 'role' => 'Chief Systems Architect', 'avatar' => '/static/img/demos/portrait-1.jpg', 'bio' => 'Leads distributed runtime infrastructure across 14 edge regions.'],
                        ['name' => 'Marcus Chen', 'role' => 'VP of Engineering', 'avatar' => '/static/img/demos/portrait-2.jpg', 'bio' => 'Author of open-source storage benchmarks and telemetry engines.'],
                        ['name' => 'Nadia Karim', 'role' => 'Director of AI Product', 'avatar' => '/static/img/demos/portrait-3.jpg', 'bio' => 'Builds human-centered publishing studios with Claude & MCP.'],
                    ],
                ]],
                ['id' => 'cf_contact', 'type' => 'contact_form', 'props' => ['heading' => 'Group Registration & Sponsorships', 'buttonText' => 'Request Tickets']],
            ];
            return [$settings, $title, $blocks];

        case 'berita_news':
            $blocks = [
                ['id' => 'bn_hero', 'type' => 'hero', 'props' => [
                    'badge' => 'GLOBAL DESK  •  SPECIAL REPORT',
                    'title' => 'Markets, Technology & Policy Reporting Without the Noise',
                    'subtitle' => 'Independent broadsheet journalism powered by real-time dispatches and subscriber briefings.',
                    'buttonText' => 'Read Top Stories', 'buttonUrl' => '/blog',
                    'secText' => 'Subscribe Free', 'secUrl' => '#contact',
                    'sideImage' => '/static/img/demos/hero-news.jpg', 'caption' => 'Newsroom Desk  •  Morning Briefing',
                    'bgColor' => '#111827', 'textColor' => '#ffffff', 'align' => 'left',
                ]],
                ['id' => 'bn_feed', 'type' => 'posts_feed', 'props' => ['heading' => 'Lead Coverage & Dispatches', 'layout' => 'magazine', 'limit' => 6]],
                ['id' => 'bn_desks', 'type' => 'cards', 'props' => [
                    'heading' => 'Editorial Desks',
                    'items' => [
                        ['icon' => 'trending', 'title' => 'Global Markets', 'desc' => 'Central bank policy, sovereign debt yields, and capital flows.'],
                        ['icon' => 'code', 'title' => 'Tech & AI Policy', 'desc' => 'Open-source infrastructure, semiconductors, and frontier governance.'],
                        ['icon' => 'globe', 'title' => 'Asia-Pacific Bureau', 'desc' => 'On-the-ground industrial trade and energy transition reporting.'],
                    ],
                ]],
                ['id' => 'bn_contact', 'type' => 'contact_form', 'props' => ['heading' => 'Newsroom Tips & Letters', 'buttonText' => 'Send to Desk']],
            ];
            return [$settings, $title, $blocks];

        case 'perusahaan_corp':
            $blocks = [
                ['id' => 'pc_hero', 'type' => 'hero', 'props' => [
                    'badge' => 'GLOBAL ENTERPRISE  •  ISO CERTIFIED',
                    'title' => 'Engineering Critical Infrastructure for Sovereign Partners',
                    'subtitle' => 'Delivering institutional-grade platforms, audit governance, and resilient industrial systems worldwide.',
                    'buttonText' => 'Explore Capabilities', 'buttonUrl' => '#solutions',
                    'secText' => 'Request RFP', 'secUrl' => '#contact',
                    'sideImage' => '/static/img/demos/hero-corporate.jpg', 'caption' => 'Korpora Tower  •  Zurich & Singapore',
                    'bgColor' => '#0a192f', 'textColor' => '#ffffff', 'align' => 'left',
                ]],
                ['id' => 'pc_logos', 'type' => 'logos', 'props' => ['title' => 'INSTITUTIONAL PARTNERS', 'items' => ['HELVETIA RAIL', 'NORDIC GRID', 'MERIDIAN BANK', 'PACIFIC PORT', 'VERITAS LABS']]],
                ['id' => 'pc_cards', 'type' => 'cards', 'props' => [
                    'heading' => 'Core Practice Divisions', 'variant' => 'numbered',
                    'items' => [
                        ['num' => '01', 'title' => 'Core Cloud & Modernization', 'desc' => 'Zero-downtime migration to verifiable, compliant architecture.'],
                        ['num' => '02', 'title' => 'Risk, Audit & Governance', 'desc' => 'Continuous telemetry, security headers, and automated compliance trails.'],
                        ['num' => '03', 'title' => 'AI Operations Integration', 'desc' => 'Auditable Claude workflow automation integrated with enterprise records.'],
                    ],
                ]],
                ['id' => 'pc_contact', 'type' => 'contact_form', 'props' => ['heading' => 'Enterprise RFP & Advisory', 'buttonText' => 'Submit Inquiry']],
            ];
            return [$settings, $title, $blocks];

        case 'pendidikan_edu':
            $blocks = [
                ['id' => 'pe_hero', 'type' => 'hero', 'props' => [
                    'badge' => 'ADMISSIONS OPEN  •  ACADEMIC YEAR 2026',
                    'title' => 'Scholarship, Civic Inquiry & Applied Research',
                    'subtitle' => 'Preparing graduates across computing, public policy, and humane sciences with interdisciplinary mentorship.',
                    'buttonText' => 'Explore Programs', 'buttonUrl' => '#programs',
                    'secText' => 'Request Prospectus', 'secUrl' => '#contact',
                    'sideImage' => '/static/img/demos/hero-campus.jpg', 'caption' => 'Main Library Quadrangle',
                    'bgColor' => '#0c3532', 'textColor' => '#ffffff', 'align' => 'left',
                ]],
                ['id' => 'pe_cards', 'type' => 'cards', 'props' => [
                    'heading' => 'Faculties & Research Centers',
                    'items' => [
                        ['icon' => 'book', 'title' => 'Computer & AI Systems', 'desc' => 'Distributed systems, applied language models, and open civic infrastructure.'],
                        ['icon' => 'globe', 'title' => 'Public Policy & Economics', 'desc' => 'Trade analysis, regulatory law, and sustainable urban governance.'],
                        ['icon' => 'award', 'title' => 'Executive Fellowships', 'desc' => 'Modular cohort residencies for founders and public sector leaders.'],
                    ],
                ]],
                ['id' => 'pe_feed', 'type' => 'posts_feed', 'props' => ['heading' => 'Campus Research & Dispatches', 'limit' => 3]],
                ['id' => 'pe_contact', 'type' => 'contact_form', 'props' => ['heading' => 'Admissions Office Inquiry', 'buttonText' => 'Request Prospectus']],
            ];
            return [$settings, $title, $blocks];

        default: // bisnis_agency / modern_saas / minimalist / editorial
            $heroImg = $themeSlug === 'modern_saas' ? '/static/img/demos/article-tech.jpg' : '/static/img/demos/hero-conseil.jpg';
            $blocks = [
                ['id' => 'bs_hero', 'type' => 'hero', 'props' => [
                    'badge' => strtoupper(str_replace('_', ' ', $themeSlug)) . '  •  FLAGSHIP THEME',
                    'title' => ($settings['site_title'] ?? 'Alates Studio') . ' — Independent Digital Strategy & Craft',
                    'subtitle' => $settings['site_tagline'] ?: 'Built visually with Sayap Page Builder, Claude Studio AI, and 12 native free plugins.',
                    'buttonText' => 'Schedule Consultation', 'buttonUrl' => '#contact',
                    'secText' => 'Explore Blog', 'secUrl' => '/blog',
                    'sideImage' => $heroImg, 'caption' => $title . '  •  Verified HTTPS',
                    'bgColor' => $meta[1], 'textColor' => '#ffffff', 'align' => 'left',
                ]],
                ['id' => 'bs_cards', 'type' => 'cards', 'props' => [
                    'heading' => 'Core Capabilities', 'variant' => 'numbered',
                    'items' => [
                        ['num' => '01', 'title' => 'Visual Strategy & Architecture', 'desc' => 'High-trust editorial layouts built with structured Sayap blocks and crisp typography.'],
                        ['num' => '02', 'title' => 'Claude Studio AI Automation', 'desc' => 'Design complete pages, copy, and starter posts in plain Indonesian or English.'],
                        ['num' => '03', 'title' => 'SEO, Feeds & Lead Capture', 'desc' => 'Radar SEO JSON-LD, Beacon RSS 2.0, and Relay Forms inbox active out of the box.'],
                    ],
                ]],
                ['id' => 'bs_feed', 'type' => 'posts_feed', 'props' => ['heading' => 'Latest Articles & Briefings', 'limit' => 3]],
                ['id' => 'bs_contact', 'type' => 'contact_form', 'props' => ['heading' => 'Start a Conversation', 'buttonText' => 'Send Message']],
            ];
            return [$settings, $title, $blocks];
    }
}
