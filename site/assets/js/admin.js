/* Alates Admin SPA */
window.GP = (() => {
  let currentRoute = 'dashboard';
  let mediaCallback = null;

  async function api(url, opts = {}) {
    const headers = opts.headers || {};
    if (opts.body && !(opts.body instanceof FormData) && !headers['Content-Type']) {
      headers['Content-Type'] = 'application/json';
    }
    const res = await fetch(url, { ...opts, headers });
    const data = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(data.error || 'Request failed');
    return data;
  }

  function esc(str) {
    return String(str ?? '').replace(/[&<>"']/g, m => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[m]));
  }

  function toast(msg) {
    const t = document.getElementById('gpToast');
    t.textContent = msg;
    t.classList.add('show');
    clearTimeout(t._timer);
    t._timer = setTimeout(() => t.classList.remove('show'), 2600);
  }

  function navigate(route) {
    currentRoute = route || 'dashboard';
    document.querySelectorAll('.gp-menu-item').forEach(a => {
      a.classList.toggle('active', a.dataset.route === currentRoute);
    });
    render();
  }

  async function render() {
    if (window.GPBuilder?.destroyTinyMCE) window.GPBuilder.destroyTinyMCE();
    const ws = document.getElementById('gpWorkspace');
    try {
      switch (currentRoute) {
        case 'dashboard': return await renderDashboard(ws);
        case 'posts': return await renderContents(ws, 'post');
        case 'pages': return await renderContents(ws, 'page');
        case 'categories': return await renderCategories(ws);
        case 'media': return await renderMedia(ws);
        case 'themes': return await renderThemes(ws);
        case 'widgets': return await renderWidgets(ws);
        case 'menus': return await renderMenus(ws);
        case 'plugins': return await renderPlugins(ws);
        case 'seo': return await renderSEO(ws);
        case 'ai-designer': return await renderClaudeAI(ws);
        case 'inbox': return await renderInbox(ws);
        case 'users': return await renderUsers(ws);
        case 'settings': return await renderSettings(ws);
        default: return await renderDashboard(ws);
      }
    } catch (err) {
      ws.innerHTML = `<div class="gp-card"><h3>Error</h3><p>${esc(err.message)}</p></div>`;
    }
  }

  async function renderDashboard(ws) {
    const me = await api('/api/me');
    const st = me.stats;
    document.getElementById('topSiteTitle').textContent = me.settings.site_title;
    ws.innerHTML = `
      <div class="gp-page-head">
        <div>
          <h1>Welcome to Alates CMS</h1>
          <div style="color:#64748b;font-size:13px;margin-top:2px;">Collaborative Content Ecosystem &bull; <strong>One Colony. Infinite Possibilities.</strong></div>
        </div>
        <div style="display:flex;gap:8px;flex-wrap:wrap;">
          <a href="#ai-designer" class="gp-btn gp-btn-secondary">✨ Design with Claude AI</a>
          <button class="gp-btn gp-btn-primary" onclick="GP.openNewEditor('page')">+ Build Page with Sayap</button>
          <button class="gp-btn gp-btn-secondary" onclick="GP.openNewEditor('post')">+ Write Post</button>
        </div>
      </div>

      <div class="gp-stats-grid">
        <div class="gp-stat-box"><div class="gp-stat-num">${st.posts_count}</div><div class="gp-stat-lbl">Blog Posts (${st.published_posts} published)</div></div>
        <div class="gp-stat-box"><div class="gp-stat-num">${st.pages_count}</div><div class="gp-stat-lbl">Pages</div></div>
        <div class="gp-stat-box"><div class="gp-stat-num">${st.media_count}</div><div class="gp-stat-lbl">Media Files</div></div>
        <div class="gp-stat-box"><div class="gp-stat-num">${st.submissions_count}</div><div class="gp-stat-lbl">Contact Messages</div></div>
      </div>

      <div class="gp-grid-2">
        <div class="gp-card">
          <h3>Quick Draft</h3>
          <form onsubmit="return GP.quickDraft(event, this)">
            <div class="gp-field"><label>Title</label><input class="gp-input" name="title" placeholder="What's on your mind?" required></div>
            <div class="gp-field"><label>Content (TinyMCE)</label><textarea id="tmceQuickDraft" name="content"></textarea></div>
            <button class="gp-btn gp-btn-primary" type="submit">Save Draft</button>
          </form>
        </div>
        <div class="gp-card">
          <h3>At a Glance</h3>
          <p><strong>Active Theme:</strong> ${esc(me.settings.active_theme)}</p>
          <p><strong>Homepage Mode:</strong> ${esc(me.settings.homepage_mode === 'page' ? 'Static Page (Drag & Drop)' : 'Latest Posts')}</p>
          <p><strong>Usage Telemetry:</strong> ${me.settings.telemetry_disabled ? 'Disabled (Opted Out)' : 'Active (Anonymous Heartbeat)'}</p>
          <p><strong>Headless &amp; Stats API:</strong> <code>/api/v1/posts</code> &bull; <code>/api/telemetry/stats</code></p>
          <div style="display:flex;gap:8px;flex-wrap:wrap;margin-top:16px;">
            <a href="#themes" class="gp-btn gp-btn-secondary gp-btn-sm">Customize Theme</a>
            <a href="#menus" class="gp-btn gp-btn-secondary gp-btn-sm">Edit Menus</a>
            <a href="#settings" class="gp-btn gp-btn-secondary gp-btn-sm">Telemetry &amp; Settings</a>
          </div>
        </div>
      </div>
    `;
    window._qdHtml = '';
    GPBuilder.mountTinyMCE('#tmceQuickDraft', '', v => { window._qdHtml = v; }, 190);
  }

  async function quickDraft(e, form) {
    e.preventDefault();
    const title = form.title.value.trim();
    const content = (window._qdHtml || form.content.value || '').trim();
    await api('/api/contents', {
      method: 'POST',
      body: JSON.stringify({
        type: 'post',
        status: 'draft',
        title,
        blocks: [{ id: 'blk_qd', type: 'paragraph', props: { html: content || '<p></p>', align: 'left' } }]
      })
    });
    form.reset();
    toast('Draft saved!');
    renderDashboard(document.getElementById('gpWorkspace'));
    return false;
  }

  async function renderContents(ws, type) {
    const items = await api('/api/contents?type=' + type);
    const label = type === 'post' ? 'Posts' : 'Pages';
    ws.innerHTML = `
      <div class="gp-page-head">
        <h1>${label}</h1>
        <button class="gp-btn gp-btn-primary" onclick="GP.openNewEditor('${type}')">+ Add New ${type === 'post' ? 'Post' : 'Page'}</button>
      </div>
      <table class="gp-table">
        <thead>
          <tr>
            <th>Title</th>
            <th>Slug</th>
            ${type === 'post' ? '<th>Category</th>' : ''}
            <th>Status</th>
            <th>Updated</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          ${items.length === 0 ? `<tr><td colspan="6" style="text-align:center;color:#64748b;">No ${label.toLowerCase()} yet.</td></tr>` :
          items.map(it => `
            <tr>
              <td>
                <strong>${esc(it.title)}</strong>
                ${it.is_homepage ? ' <span class="gp-badge home">Homepage</span>' : ''}
              </td>
              <td><code>/${it.type === 'post' ? 'post/' : ''}${esc(it.slug)}</code></td>
              ${type === 'post' ? `<td>${esc(it.category_name)}</td>` : ''}
              <td><span class="gp-badge ${esc(it.status)}">${esc(it.status)}</span></td>
              <td>${new Date(it.updated_at).toLocaleDateString()}</td>
              <td style="display:flex;gap:6px;">
                <button class="gp-btn gp-btn-primary gp-btn-sm" style="background:#92003B;" onclick="GP.editContent(${it.id})">Edit with Sayap</button>
                ${it.status === 'published' ? `<a class="gp-btn gp-btn-secondary gp-btn-sm" target="_blank" href="${it.is_homepage ? '/' : (it.type === 'post' ? '/post/' + esc(it.slug) : '/' + esc(it.slug))}">View</a>` : ''}
                <button class="gp-btn gp-btn-danger gp-btn-sm" onclick="GP.deleteContent(${it.id}, '${type}')">Delete</button>
              </td>
            </tr>
          `).join('')}
        </tbody>
      </table>
    `;
  }

  function openNewEditor(type) {
    GPBuilder.open({
      type,
      status: 'published',
      title: '',
      slug: '',
      category_id: 1,
      blocks: []
    }, () => render());
  }

  async function editContent(id) {
    const item = await api('/api/contents/' + id);
    GPBuilder.open(item, () => render());
  }

  async function deleteContent(id, type) {
    if (!confirm('Delete this ' + type + '?')) return;
    await api('/api/contents/' + id, { method: 'DELETE' });
    toast('Deleted.');
    render();
  }

  async function renderCategories(ws) {
    const cats = await api('/api/categories');
    ws.innerHTML = `
      <div class="gp-page-head"><h1>Categories</h1></div>
      <div class="gp-grid-2">
        <div class="gp-card">
          <h3>Add New Category</h3>
          <form onsubmit="return GP.addCategory(event, this)">
            <div class="gp-field"><label>Name</label><input class="gp-input" name="name" required></div>
            <div class="gp-field"><label>Slug (optional)</label><input class="gp-input" name="slug"></div>
            <div class="gp-field"><label>Description (TinyMCE)</label><textarea id="tmceCatDesc" class="gp-textarea" name="description" rows="2"></textarea></div>
            <button class="gp-btn gp-btn-primary" type="submit">Add Category</button>
          </form>
        </div>
        <div>
          <table class="gp-table">
            <thead><tr><th>Name</th><th>Slug</th><th>Posts</th><th></th></tr></thead>
            <tbody>
              ${cats.map(c => `
                <tr>
                  <td><strong>${esc(c.name)}</strong></td>
                  <td><code>${esc(c.slug)}</code></td>
                  <td>${c.post_count}</td>
                  <td>${c.id > 1 ? `<button class="gp-btn gp-btn-danger gp-btn-sm" onclick="GP.delCategory(${c.id})">Delete</button>` : ''}</td>
                </tr>`).join('')}
            </tbody>
          </table>
        </div>
      </div>
    `;
    window._catDescHtml = '';
    if (window.GPBuilder?.mountTinyMCE) {
      GPBuilder.mountTinyMCE('#tmceCatDesc', '', v => { window._catDescHtml = v; }, 160);
    }
  }

  async function addCategory(e, form) {
    e.preventDefault();
    await api('/api/categories', {
      method: 'POST',
      body: JSON.stringify({ name: form.name.value, slug: form.slug.value, description: window._catDescHtml || form.description.value })
    });
    toast('Category created!');
    render();
    return false;
  }

  async function delCategory(id) {
    await api('/api/categories/' + id, { method: 'DELETE' });
    toast('Category deleted.');
    render();
  }

  async function renderMedia(ws) {
    const items = await api('/api/media');
    ws.innerHTML = `
      <div class="gp-page-head"><h1>Media Library</h1></div>
      <div class="gp-dropzone" id="gpMediaDrop">
        <p style="margin:0 0 10px;font-weight:600;">Drop images here to upload, or click to browse</p>
        <input type="file" id="gpMediaFile" accept="image/*,.pdf" multiple hidden>
        <button class="gp-btn gp-btn-primary" onclick="document.getElementById('gpMediaFile').click()">Select Files</button>
      </div>
      <div class="gp-media-grid">
        ${items.map(m => `
          <div class="gp-media-item">
            <div class="gp-media-thumb">
              ${m.mime_type.startsWith('image/') ? `<img src="${esc(m.url)}" alt="${esc(m.alt_text)}">` : `<span>📄 ${esc(m.orig_name)}</span>`}
            </div>
            <div class="gp-media-info">
              <div class="gp-media-name" title="${esc(m.orig_name)}">${esc(m.orig_name)}</div>
              <div class="gp-media-actions">
                <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="navigator.clipboard?.writeText('${esc(m.url)}');GP.toast('URL copied!')">Copy URL</button>
                <button class="gp-btn gp-btn-danger gp-btn-sm" onclick="GP.delMedia(${m.id})">✕</button>
              </div>
            </div>
          </div>`).join('')}
      </div>
    `;
    bindUploadZone('gpMediaDrop', 'gpMediaFile', () => renderMedia(ws));
  }

  function bindUploadZone(zoneId, inputId, onDone) {
    const dz = document.getElementById(zoneId);
    const inp = document.getElementById(inputId);
    if (!dz || !inp) return;
    const uploadFiles = async files => {
      for (const f of files) {
        const fd = new FormData();
        fd.append('file', f);
        await api('/api/media', { method: 'POST', body: fd });
      }
      toast('Uploaded!');
      onDone();
    };
    inp.addEventListener('change', () => uploadFiles(inp.files));
    dz.addEventListener('dragover', e => { e.preventDefault(); dz.classList.add('dragover'); });
    dz.addEventListener('dragleave', () => dz.classList.remove('dragover'));
    dz.addEventListener('drop', e => {
      e.preventDefault();
      dz.classList.remove('dragover');
      if (e.dataTransfer.files.length) uploadFiles(e.dataTransfer.files);
    });
  }

  async function delMedia(id) {
    await api('/api/media/' + id, { method: 'DELETE' });
    toast('File deleted.');
    render();
  }

  async function openMediaModal(cb) {
    mediaCallback = cb;
    document.getElementById('gpMediaModal').hidden = false;
    await refreshMediaModal();
  }

  async function refreshMediaModal() {
    const items = await api('/api/media');
    const body = document.getElementById('gpMediaModalBody');
    body.innerHTML = `
      <div class="gp-dropzone" id="gpModalDrop" style="padding:16px;">
        <input type="file" id="gpModalFile" accept="image/*" hidden>
        <button class="gp-btn gp-btn-primary gp-btn-sm" onclick="document.getElementById('gpModalFile').click()">+ Upload New Image</button>
      </div>
      <div class="gp-media-grid">
        ${items.filter(m => m.mime_type.startsWith('image/')).map(m => `
          <div class="gp-media-item" style="cursor:pointer;" onclick="GP.pickMedia('${esc(m.url)}')">
            <div class="gp-media-thumb"><img src="${esc(m.url)}" alt="${esc(m.alt_text)}"></div>
            <div class="gp-media-info"><div class="gp-media-name">${esc(m.orig_name)}</div></div>
          </div>`).join('')}
      </div>
    `;
    bindUploadZone('gpModalDrop', 'gpModalFile', refreshMediaModal);
  }

  function pickMedia(url) {
    if (typeof mediaCallback === 'function') mediaCallback(url);
    closeMediaModal();
  }

  function closeMediaModal() {
    document.getElementById('gpMediaModal').hidden = true;
    mediaCallback = null;
  }

  let cachedThemes = [];
  const THEME_COVER_MAP = {
    bisnis_agency: '/static/img/demos/hero-conseil.jpg',
    conference_pro: '/static/img/demos/hero-conference.jpg',
    berita_news: '/static/img/demos/hero-news.jpg',
    perusahaan_corp: '/static/img/demos/hero-corporate.jpg',
    pendidikan_edu: '/static/img/demos/hero-campus.jpg',
    modern_saas: '/static/img/demos/article-tech.jpg',
    minimalist: '/static/img/demos/hero-conseil.jpg',
    editorial: '/static/img/demos/hero-campus.jpg'
  };

  async function renderThemes(ws) {
    const [themes, settings] = await Promise.all([api('/api/themes'), api('/api/settings')]);
    cachedThemes = themes;
    const premiumThemes = themes.filter(t => t.is_premium);
    const starterThemes = themes.filter(t => !t.is_premium);

    const renderCard = t => {
      const cover = THEME_COVER_MAP[t.slug] || '';
      return `
      <div class="gp-theme-card ${t.active ? 'active' : ''}">
        <div class="gp-theme-shot" style="background:${esc(t.preview_bg)};">
          <div class="gp-theme-chrome">
            <div class="gp-chrome-dots"><span></span><span></span><span></span></div>
            <span style="font-size:10px;color:#94a3b8;letter-spacing:0.05em;">${esc(t.slug)}.alates</span>
          </div>
          ${cover ? `<img class="gp-shot-img" src="${esc(cover)}" alt="${esc(t.name)}">` : ''}
          <div class="gp-shot-scrim">
            <div style="display:flex;gap:6px;width:100%;justify-content:space-between;align-items:center;">
              <span class="gp-badge" style="background:rgba(255,255,255,0.18);color:#fff;backdrop-filter:blur(4px);">${esc(t.category)}</span>
              ${t.is_premium ? `<span class="gp-badge" style="background:#f59e0b;color:#111827;">PRO</span>` : ''}
            </div>
            <div>
              <div style="font-size:11px;opacity:0.8;text-transform:uppercase;letter-spacing:0.08em;">${esc(t.inspired_by || 'Alates Theme')}</div>
              <div style="font-size:18px;font-weight:700;line-height:1.2;">${esc(t.name)}</div>
            </div>
          </div>
        </div>
        <div class="gp-theme-body">
          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;gap:6px;">
            ${Array.isArray(t.color_swatches) && t.color_swatches.length ? `
              <div style="display:flex;align-items:center;gap:5px;">
                ${t.color_swatches.map(c => `<span style="width:13px;height:13px;border-radius:3px;background:${esc(c)};border:1px solid rgba(0,0,0,0.16);display:inline-block;" title="${esc(c)}"></span>`).join('')}
              </div>` : '<span></span>'}
            ${t.sections_count ? `<span class="gp-badge">${t.sections_count} Sections</span>` : ''}
          </div>
          <p style="margin:0 0 14px;font-size:13px;color:#64748b;line-height:1.5;flex:1;">${esc(t.description)}</p>
          <div style="display:flex;gap:6px;flex-wrap:wrap;align-items:center;padding-top:10px;border-top:1px solid #f1f5f9;">
            <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.previewThemeDemo('${esc(t.slug)}', '${esc(t.name)}')">Live Demo</button>
            <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.showThemeDetails('${esc(t.slug)}')">Details</button>
            ${t.active ? `<span class="gp-badge active">Active</span>` :
              `<button class="gp-btn gp-btn-primary gp-btn-sm" onclick="GP.activateTheme('${esc(t.slug)}')">Activate</button>`}
            ${t.demo_available ? `<button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.applyThemeDemo('${esc(t.slug)}')">Import Demo</button>` : ''}
          </div>
        </div>
      </div>`;
    };

    ws.innerHTML = `
      <div class="gp-page-head"><h1>Themes &amp; Customizer</h1></div>
      <div class="gp-panel-head">5 Popular Premium Themes (Conference, News &amp; Magazine, Corporate, Education, Business)</div>
      <div class="gp-themes-grid" style="margin-bottom:26px;">
        ${premiumThemes.map(renderCard).join('')}
      </div>

      <div class="gp-panel-head">Starter Themes</div>
      <div class="gp-themes-grid" style="margin-bottom:26px;">
        ${starterThemes.map(renderCard).join('')}
      </div>

      <div class="gp-card">
        <h3>Site Customizer</h3>
        <form onsubmit="return GP.saveCustomizer(event, this)">
          <div class="gp-grid-2">
            <div class="gp-field"><label>Primary Brand Color</label><input type="color" name="primary_color" value="${esc(settings.primary_color)}" style="width:100%;height:38px;"></div>
            <div class="gp-field"><label>Accent / Heading Color</label><input type="color" name="accent_color" value="${esc(settings.accent_color)}" style="width:100%;height:38px;"></div>
            <div class="gp-field">
              <label>Typography</label>
              <select class="gp-select" name="font_family">
                <option value="system" ${settings.font_family === 'system' ? 'selected' : ''}>Modern Sans-Serif</option>
                <option value="serif" ${settings.font_family === 'serif' ? 'selected' : ''}>Classic Editorial Serif</option>
                <option value="mono" ${settings.font_family === 'mono' ? 'selected' : ''}>Developer Monospace</option>
              </select>
            </div>
            <div class="gp-field">
              <label>Logo URL</label>
              <div style="display:flex;gap:6px;">
                <input class="gp-input" id="custLogo" name="logo_url" value="${esc(settings.logo_url || '')}" placeholder="/uploads/...">
                <button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.openMediaModal(u => document.getElementById('custLogo').value = u)">Pick</button>
              </div>
            </div>
          </div>
          <div class="gp-field"><label>Footer Text</label><input class="gp-input" name="footer_text" value="${esc(settings.footer_text || '')}"></div>
          <div class="gp-field"><label>Additional Custom CSS</label><textarea class="gp-textarea" name="custom_css" rows="4" placeholder=".gp-hero { border-radius: 24px; }">${esc(settings.custom_css || '')}</textarea></div>
          <button class="gp-btn gp-btn-primary" type="submit">Save Customizer</button>
        </form>
      </div>
    `;
  }

  function showThemeDetails(slug) {
    const t = cachedThemes.find(x => x.slug === slug);
    if (!t) return;
    const cover = THEME_COVER_MAP[t.slug] || '';
    document.getElementById('themeDetailsTitle').textContent = t.name + ' — Specifications & Features';
    document.getElementById('themeDetailsBody').innerHTML = `
      <div style="position:relative;border-radius:8px;overflow:hidden;color:#fff;background:${esc(t.preview_bg)};margin-bottom:18px;min-height:165px;display:flex;align-items:flex-end;">
        ${cover ? `<img src="${esc(cover)}" alt="${esc(t.name)}" style="position:absolute;inset:0;width:100%;height:100%;object-fit:cover;opacity:0.42;">` : ''}
        <div style="position:relative;z-index:1;padding:22px;width:100%;background:linear-gradient(180deg,transparent 0%, rgba(10,15,24,0.85) 100%);">
          <div style="display:flex;gap:8px;margin-bottom:8px;">
            <span class="gp-badge" style="background:rgba(255,255,255,0.22);color:#fff;">${esc(t.category)}</span>
            ${t.is_premium ? `<span class="gp-badge" style="background:#f59e0b;color:#111827;">PRO</span>` : ''}
            <span class="gp-badge" style="background:rgba(255,255,255,0.22);color:#fff;">${t.sections_count || 4} Included Sections</span>
          </div>
          <h2 style="margin:0 0 6px;">${esc(t.name)}</h2>
          <div style="opacity:0.92;font-size:13.5px;">${esc(t.description)}</div>
        </div>
      </div>
      <div class="gp-grid-2" style="margin-bottom:16px;">
        <div>
          <div style="font-size:12px;font-weight:700;color:#64748b;text-transform:uppercase;margin-bottom:6px;">Ideal For</div>
          <p style="margin:0 0 12px;font-size:14px;">${esc(t.ideal_for || t.category)}</p>
          <div style="font-size:12px;font-weight:700;color:#64748b;text-transform:uppercase;margin-bottom:6px;">Typography &amp; Architecture</div>
          <p style="margin:0;font-size:14px;">${esc(t.inspired_by)} &bull; Full <strong>Alates Sayap + TinyMCE</strong> &amp; <strong>SEO Pro</strong> compatibility</p>
        </div>
        <div>
          <div style="font-size:12px;font-weight:700;color:#64748b;text-transform:uppercase;margin-bottom:6px;">Included Demo Sections</div>
          <ul style="margin:0;padding-left:18px;font-size:13.5px;line-height:1.7;">
            ${(t.features || []).map(f => `<li>${esc(f)}</li>`).join('')}
          </ul>
        </div>
      </div>
      <div style="display:flex;gap:8px;flex-wrap:wrap;border-top:1px solid #e2e8f0;padding-top:14px;">
        <button class="gp-btn gp-btn-secondary" onclick="GP.closeThemeDetails(); GP.previewThemeDemo('${esc(t.slug)}', '${esc(t.name)}')">Open Live Demo</button>
        <button class="gp-btn gp-btn-primary" onclick="GP.closeThemeDetails(); GP.activateTheme('${esc(t.slug)}')">Activate Theme</button>
        <button class="gp-btn" style="background:#0f766e;color:#fff;" onclick="GP.closeThemeDetails(); GP.applyThemeDemo('${esc(t.slug)}')">Activate + Import Demo</button>
      </div>
    `;
    document.getElementById('gpThemeDetailsModal').hidden = false;
  }

  function closeThemeDetails() {
    document.getElementById('gpThemeDetailsModal').hidden = true;
  }

  function previewThemeDemo(slug, name) {
    const modal = document.getElementById('gpThemeDemoModal');
    const url = '/theme-demo/' + encodeURIComponent(slug);
    document.getElementById('demoModalTitle').textContent = 'Live Demo: ' + (name || slug);
    document.getElementById('demoOpenTab').href = url;
    const iframe = document.getElementById('demoIframe');
    iframe.style.width = '100%';
    iframe.src = url;
    document.querySelectorAll('.demo-vp').forEach((b, i) => b.classList.toggle('active', i === 0));
    document.getElementById('demoActivateBtn').onclick = async () => {
      closeThemeDemo();
      await activateTheme(slug);
    };
    document.getElementById('demoImportBtn').onclick = async () => {
      closeThemeDemo();
      await applyThemeDemo(slug);
    };
    modal.hidden = false;
  }

  function setDemoViewport(width, btn) {
    document.getElementById('demoIframe').style.width = width;
    document.querySelectorAll('.demo-vp').forEach(b => b.classList.remove('active'));
    if (btn) btn.classList.add('active');
  }

  function closeThemeDemo() {
    document.getElementById('gpThemeDemoModal').hidden = true;
    document.getElementById('demoIframe').src = 'about:blank';
  }

  async function activateTheme(slug) {
    await api('/api/themes/activate', { method: 'POST', body: JSON.stringify({ slug }) });
    toast('Theme activated!');
    render();
  }

  async function applyThemeDemo(slug) {
    if (!confirm('Activate this theme and replace your Homepage with its starter demo layout?')) return;
    await api('/api/themes/demo', { method: 'POST', body: JSON.stringify({ slug }) });
    toast('Theme and starter demo layout applied!');
    render();
  }

  async function saveCustomizer(e, form) {
    e.preventDefault();
    const cur = await api('/api/settings');
    cur.primary_color = form.primary_color.value;
    cur.accent_color = form.accent_color.value;
    cur.font_family = form.font_family.value;
    cur.logo_url = form.logo_url.value;
    cur.footer_text = form.footer_text.value;
    cur.custom_css = form.custom_css.value;
    await api('/api/settings', { method: 'PUT', body: JSON.stringify(cur) });
    toast('Customizer saved!');
    return false;
  }

  let widgetState = { sidebar: [], header_ad: [], post_bottom_ad: [] };
  const WIDGET_TYPES = [
    { type: 'ad_banner', icon: '📢', name: 'Ad / Banner Slot', desc: 'Place an image banner, promo card, or AdSense/HTML ad code.' },
    { type: 'sidebar_menu', icon: '📑', name: 'Sidebar Menu', desc: 'Display a vertical navigation menu in your sidebar.' },
    { type: 'recent_posts', icon: '📰', name: 'Recent Posts', desc: 'List of your latest published blog articles.' },
    { type: 'categories', icon: '🏷️', name: 'Categories', desc: 'List of post categories with article counts.' },
    { type: 'text_html', icon: '📝', name: 'Custom Text / HTML', desc: 'Announcements, custom text, or HTML embed.' }
  ];

  function defaultWidget(area, type) {
    switch (type) {
      case 'ad_banner':
        return {
          area, type, title: 'Sponsored Ad', active: true,
          props: {
            mode: 'promo',
            headline: 'Place Your Ad Here',
            description: 'Replace with a banner image or AdSense code.',
            buttonText: 'Learn More',
            linkUrl: 'https://example.com',
            bgColor: '#1e293b',
            textColor: '#ffffff',
            imageUrl: '',
            alt: 'Advertisement',
            adCode: '',
            showBadge: true,
            badgeText: 'Advertisement'
          }
        };
      case 'sidebar_menu':
        return { area, type, title: 'Quick Navigation', active: true, props: { menu_location: 'sidebar' } };
      case 'recent_posts':
        return { area, type, title: 'Recent Posts', active: true, props: { limit: 5 } };
      case 'categories':
        return { area, type, title: 'Categories', active: true, props: {} };
      case 'text_html':
        return { area, type, title: 'About', active: true, props: { html: '<p>Welcome to our website!</p>' } };
      default:
        return { area, type, title: 'Widget', active: true, props: {} };
    }
  }

  async function renderWidgets(ws) {
    widgetState = await api('/api/widgets');
    const areas = [
      { key: 'sidebar', title: 'Primary Sidebar', desc: 'Displayed beside pages, blog archives, and articles.' },
      { key: 'header_ad', title: 'Header Top Ad Slot', desc: 'Top banner/ad area across pages (ideal for 728x90).' },
      { key: 'post_bottom_ad', title: 'Below Post Ad Slot', desc: 'Automatically displayed right below every article.' }
    ];

    ws.innerHTML = `
      <div class="gp-page-head">
        <h1>Widgets &amp; Ad Slots</h1>
        <a href="#menus" class="gp-btn gp-btn-secondary">Edit Sidebar Menu Items &rarr;</a>
      </div>
      <div class="gp-widgets-layout">
        <div>
          <div class="gp-panel-head">Available Widgets (Drag to Area)</div>
          ${WIDGET_TYPES.map(wt => `
            <div class="gp-w-palette-item" draggable="true" data-wtype="${wt.type}">
              <div style="font-weight:700;margin-bottom:4px;">${wt.icon} ${esc(wt.name)}</div>
              <div style="font-size:12px;color:#64748b;margin-bottom:8px;">${esc(wt.desc)}</div>
              <div style="display:flex;gap:4px;flex-wrap:wrap;">
                <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.addWidget('sidebar', '${wt.type}')">+ Sidebar</button>
                <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.addWidget('header_ad', '${wt.type}')">+ Top Ad</button>
                <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.addWidget('post_bottom_ad', '${wt.type}')">+ Post Ad</button>
              </div>
            </div>`).join('')}
        </div>
        <div>
          ${areas.map(a => `
            <div class="gp-w-area" data-warea="${a.key}">
              <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;gap:8px;flex-wrap:wrap;">
                <div>
                  <h3 style="margin:0;">${a.title}</h3>
                  <div style="font-size:12px;color:#64748b;">${a.desc}</div>
                </div>
                <button class="gp-btn gp-btn-primary gp-btn-sm" onclick="GP.saveWidgets('${a.key}')">Save ${a.title}</button>
              </div>
              <div id="wList_${a.key}"></div>
            </div>`).join('')}
        </div>
      </div>
    `;

    areas.forEach(a => renderWidgetArea(a.key));

    let draggedWType = null;
    ws.querySelectorAll('.gp-w-palette-item').forEach(el => {
      el.addEventListener('dragstart', e => {
        draggedWType = el.dataset.wtype;
        e.dataTransfer.setData('text/plain', draggedWType);
      });
    });
    ws.querySelectorAll('.gp-w-area').forEach(areaEl => {
      areaEl.addEventListener('dragover', e => { e.preventDefault(); areaEl.classList.add('dragover'); });
      areaEl.addEventListener('dragleave', () => areaEl.classList.remove('dragover'));
      areaEl.addEventListener('drop', e => {
        e.preventDefault();
        areaEl.classList.remove('dragover');
        if (draggedWType) {
          addWidget(areaEl.dataset.warea, draggedWType);
          draggedWType = null;
        }
      });
    });
  }

  function renderWidgetArea(area) {
    const el = document.getElementById('wList_' + area);
    const list = widgetState[area] || [];
    if (!list.length) {
      el.innerHTML = `<div style="padding:18px;border:1px dashed #cbd5e1;border-radius:6px;text-align:center;color:#64748b;font-size:13px;">Drop a widget here or click + on the left panel.</div>`;
      return;
    }
    el.innerHTML = list.map((w, idx) => {
      const p = w.props || {};
      let formFields = `
        <div class="gp-field"><label>Widget Title</label>
          <input class="gp-input" value="${esc(w.title || '')}" oninput="GP.setWField('${area}', ${idx}, 'title', this.value)">
        </div>`;

      if (w.type === 'ad_banner') {
        const mode = p.mode || 'promo';
        formFields += `
          <div class="gp-field"><label>Ad Mode</label>
            <select class="gp-select" onchange="GP.setWProp('${area}', ${idx}, 'mode', this.value); GP.refreshWidgetArea('${area}')">
              <option value="promo" ${mode === 'promo' ? 'selected' : ''}>Promo Card (Text + Button)</option>
              <option value="image" ${mode === 'image' ? 'selected' : ''}>Image Banner</option>
              <option value="code" ${mode === 'code' ? 'selected' : ''}>AdSense / Custom HTML Code</option>
            </select>
          </div>
          <div class="gp-field"><label>Badge Label</label>
            <input class="gp-input" value="${esc(p.badgeText || 'Advertisement')}" oninput="GP.setWProp('${area}', ${idx}, 'badgeText', this.value)">
          </div>`;
        if (mode === 'image') {
          formFields += `
            <div class="gp-field"><label>Banner Image URL</label>
              <div style="display:flex;gap:6px;">
                <input class="gp-input" id="wImg_${area}_${idx}" value="${esc(p.imageUrl || '')}" oninput="GP.setWProp('${area}', ${idx}, 'imageUrl', this.value)" placeholder="/uploads/banner.png">
                <button type="button" class="gp-btn gp-btn-primary gp-btn-sm" onclick="GP.openMediaModal(u => { GP.setWProp('${area}', ${idx}, 'imageUrl', u); document.getElementById('wImg_${area}_${idx}').value = u; })">Library</button>
              </div>
            </div>
            <div class="gp-field"><label>Target URL (Ad Click Destination)</label>
              <input class="gp-input" value="${esc(p.linkUrl || '')}" oninput="GP.setWProp('${area}', ${idx}, 'linkUrl', this.value)" placeholder="https://...">
            </div>`;
        } else if (mode === 'code') {
          formFields += `
            <div class="gp-field"><label>AdSense / HTML / Script Code</label>
              <textarea class="gp-textarea" rows="4" oninput="GP.setWProp('${area}', ${idx}, 'adCode', this.value)" placeholder="<ins class='adsbygoogle'...></ins>">${esc(p.adCode || '')}</textarea>
            </div>`;
        } else {
          formFields += `
            <div class="gp-field"><label>Headline</label><input class="gp-input" value="${esc(p.headline || '')}" oninput="GP.setWProp('${area}', ${idx}, 'headline', this.value)"></div>
            <div class="gp-field"><label>Description</label><input class="gp-input" value="${esc(p.description || '')}" oninput="GP.setWProp('${area}', ${idx}, 'description', this.value)"></div>
            <div class="gp-grid-2">
              <div class="gp-field"><label>Button Text</label><input class="gp-input" value="${esc(p.buttonText || '')}" oninput="GP.setWProp('${area}', ${idx}, 'buttonText', this.value)"></div>
              <div class="gp-field"><label>Target URL</label><input class="gp-input" value="${esc(p.linkUrl || '')}" oninput="GP.setWProp('${area}', ${idx}, 'linkUrl', this.value)"></div>
              <div class="gp-field"><label>Background</label><input type="color" style="width:100%;height:34px;" value="${esc(p.bgColor || '#1e293b')}" oninput="GP.setWProp('${area}', ${idx}, 'bgColor', this.value)"></div>
              <div class="gp-field"><label>Text Color</label><input type="color" style="width:100%;height:34px;" value="${esc(p.textColor || '#ffffff')}" oninput="GP.setWProp('${area}', ${idx}, 'textColor', this.value)"></div>
            </div>`;
        }
      } else if (w.type === 'sidebar_menu') {
        formFields += `
          <div class="gp-field"><label>Menu Location</label>
            <select class="gp-select" onchange="GP.setWProp('${area}', ${idx}, 'menu_location', this.value)">
              <option value="sidebar" ${(p.menu_location || 'sidebar') === 'sidebar' ? 'selected' : ''}>Sidebar Menu</option>
              <option value="header" ${p.menu_location === 'header' ? 'selected' : ''}>Header Menu</option>
              <option value="footer" ${p.menu_location === 'footer' ? 'selected' : ''}>Footer Menu</option>
            </select>
          </div>`;
      } else if (w.type === 'recent_posts') {
        formFields += `
          <div class="gp-field"><label>Number of Posts</label>
            <input class="gp-input" type="number" min="1" max="15" value="${esc(p.limit || 5)}" oninput="GP.setWProp('${area}', ${idx}, 'limit', parseInt(this.value || 5, 10))">
          </div>`;
      } else if (w.type === 'text_html') {
        formFields += `
          <div class="gp-field"><label>Content (TinyMCE Rich Editor)</label>
            <textarea id="tmceW_${area}_${idx}"></textarea>
          </div>`;
      }

      return `
        <div class="gp-w-item">
          <div class="gp-w-item-head" onclick="this.nextElementSibling.hidden = !this.nextElementSibling.hidden">
            <span>${esc(w.title || w.type)} <span class="gp-badge">${esc(w.type)}</span> ${w.active ? '<span class="gp-badge active">Active</span>' : '<span class="gp-badge">Hidden</span>'}</span>
            <div style="display:flex;gap:4px;" onclick="event.stopPropagation()">
              <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.toggleWidget('${area}', ${idx})">${w.active ? 'Hide' : 'Show'}</button>
              <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.moveWidget('${area}', ${idx}, -1)">↑</button>
              <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.moveWidget('${area}', ${idx}, 1)">↓</button>
              <button class="gp-btn gp-btn-danger gp-btn-sm" onclick="GP.delWidget('${area}', ${idx})">✕</button>
            </div>
          </div>
          <div class="gp-w-item-body">${formFields}</div>
        </div>`;
    }).join('');
    list.forEach((w, idx) => {
      if (w.type === 'text_html') {
        GPBuilder.mountTinyMCE(`#tmceW_${area}_${idx}`, w.props?.html || '', v => setWProp(area, idx, 'html', v), 180);
      }
    });
  }

  function addWidget(area, type) {
    widgetState[area] = widgetState[area] || [];
    widgetState[area].push(defaultWidget(area, type));
    renderWidgetArea(area);
  }
  function setWField(area, idx, key, val) { widgetState[area][idx][key] = val; }
  function setWProp(area, idx, key, val) {
    widgetState[area][idx].props = widgetState[area][idx].props || {};
    widgetState[area][idx].props[key] = val;
  }
  function toggleWidget(area, idx) {
    widgetState[area][idx].active = !widgetState[area][idx].active;
    renderWidgetArea(area);
  }
  function moveWidget(area, idx, dir) {
    const list = widgetState[area];
    const ni = idx + dir;
    if (ni < 0 || ni >= list.length) return;
    const [it] = list.splice(idx, 1);
    list.splice(ni, 0, it);
    renderWidgetArea(area);
  }
  function delWidget(area, idx) {
    widgetState[area].splice(idx, 1);
    renderWidgetArea(area);
  }
  async function saveWidgets(area) {
    const saved = await api('/api/widgets/' + area, { method: 'PUT', body: JSON.stringify(widgetState[area]) });
    widgetState[area] = saved;
    renderWidgetArea(area);
    toast('Widgets saved!');
  }

  let menuState = { header: [], sidebar: [], footer: [] };
  async function renderMenus(ws) {
    const [menus, pages] = await Promise.all([api('/api/menus'), api('/api/contents?type=page')]);
    menuState = menus;
    ws.innerHTML = `
      <div class="gp-page-head"><h1>Navigation Menus</h1></div>
      <div class="gp-grid-2">
        ${['header', 'sidebar', 'footer'].map(loc => `
          <div class="gp-card">
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:12px;">
              <h3 style="margin:0;text-transform:capitalize;">${loc} Menu</h3>
              <button class="gp-btn gp-btn-primary gp-btn-sm" onclick="GP.saveMenu('${loc}')">Save ${loc}</button>
            </div>
            <div id="menuList_${loc}"></div>
            <div style="display:flex;gap:8px;margin-top:12px;flex-wrap:wrap;">
              <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.addMenuItem('${loc}', 'New Link', '/')">+ Custom Link</button>
              <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.addMenuItem('${loc}', 'Blog', '/blog')">+ Blog</button>
              ${pages.map(p => `<button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.addMenuItem('${loc}', '${esc(p.title)}', '${p.is_homepage ? '/' : '/' + esc(p.slug)}')">+ ${esc(p.title)}</button>`).join('')}
            </div>
          </div>
        `).join('')}
      </div>
    `;
    renderMenuList('header');
    renderMenuList('sidebar');
    renderMenuList('footer');
  }

  function renderMenuList(loc) {
    const el = document.getElementById('menuList_' + loc);
    const items = menuState[loc] || [];
    el.innerHTML = items.map((m, idx) => `
      <div class="gp-menu-row">
        <input class="gp-input" value="${esc(m.label)}" oninput="GP.updateMenuItem('${loc}', ${idx}, 'label', this.value)" placeholder="Label">
        <input class="gp-input" value="${esc(m.url)}" oninput="GP.updateMenuItem('${loc}', ${idx}, 'url', this.value)" placeholder="/url">
        <select class="gp-select" onchange="GP.updateMenuItem('${loc}', ${idx}, 'target', this.value)">
          <option value="_self" ${m.target !== '_blank' ? 'selected' : ''}>Same Tab</option>
          <option value="_blank" ${m.target === '_blank' ? 'selected' : ''}>New Tab</option>
        </select>
        <div style="display:flex;gap:4px;">
          <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.moveMenu('${loc}', ${idx}, -1)">↑</button>
          <button class="gp-btn gp-btn-danger gp-btn-sm" onclick="GP.delMenu('${loc}', ${idx})">✕</button>
        </div>
      </div>
    `).join('') || '<p style="color:#64748b;">No menu items yet.</p>';
  }

  function addMenuItem(loc, label, url) {
    menuState[loc].push({ location: loc, label, url, target: '_self' });
    renderMenuList(loc);
  }
  function updateMenuItem(loc, idx, k, v) { menuState[loc][idx][k] = v; }
  function moveMenu(loc, idx, dir) {
    const list = menuState[loc];
    const ni = idx + dir;
    if (ni < 0 || ni >= list.length) return;
    const [it] = list.splice(idx, 1);
    list.splice(ni, 0, it);
    renderMenuList(loc);
  }
  function delMenu(loc, idx) { menuState[loc].splice(idx, 1); renderMenuList(loc); }
  async function saveMenu(loc) {
    await api('/api/menus/' + loc, { method: 'PUT', body: JSON.stringify(menuState[loc]) });
    toast(loc + ' menu saved!');
  }

  async function renderPlugins(ws) {
    const plugins = await api('/api/plugins');
    ws.innerHTML = `
      <div class="gp-page-head"><h1>Plugins</h1></div>
      <div class="gp-plugins-grid">
        ${plugins.map(p => `
          <div class="gp-card" style="margin-bottom:0;display:flex;flex-direction:column;justify-content:space-between;">
            <div>
              <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;">
                <h3 style="margin:0;">${esc(p.name)}</h3>
                <span class="gp-badge ${p.active ? 'active' : ''}">${p.active ? 'Active' : 'Inactive'}</span>
              </div>
              <p style="color:#64748b;font-size:13px;margin:0 0 12px;">${esc(p.description)}</p>
              <div style="font-size:12px;color:#64748b;margin-bottom:14px;">Version ${esc(p.version)} &bull; By ${esc(p.author)}</div>
            </div>
            <div style="display:flex;gap:8px;flex-wrap:wrap;">
              <button class="gp-btn ${p.active ? 'gp-btn-danger' : 'gp-btn-primary'} gp-btn-sm" onclick="GP.togglePlugin('${esc(p.slug)}', ${!p.active})">
                ${p.active ? 'Deactivate' : 'Activate'}
              </button>
              ${p.slug === 'seo-sitemap' && p.active ? `<a href="#seo" class="gp-btn gp-btn-secondary gp-btn-sm">Configure SEO &rarr;</a>` : ''}
              ${p.slug === 'claude-ai' && p.active ? `<a href="#ai-designer" class="gp-btn gp-btn-secondary gp-btn-sm">Open AI Designer &rarr;</a>` : ''}
            </div>
          </div>`).join('')}
      </div>
    `;
  }

  async function renderSEO(ws) {
    const [seo, contents, plugins] = await Promise.all([
      api('/api/seo'),
      api('/api/contents'),
      api('/api/plugins')
    ]);
    const seoPlugin = plugins.find(p => p.slug === 'seo-sitemap');
    const seoActive = seoPlugin ? seoPlugin.active : false;

    ws.innerHTML = `
      <div class="gp-page-head">
        <h1>Alates SEO Pro</h1>
        <div style="display:flex;gap:8px;align-items:center;">
          <a href="/sitemap.xml" target="_blank" class="gp-btn gp-btn-secondary gp-btn-sm">View sitemap.xml &#8599;</a>
          <a href="/robots.txt" target="_blank" class="gp-btn gp-btn-secondary gp-btn-sm">View robots.txt &#8599;</a>
          <span class="gp-badge ${seoActive ? 'active' : ''}">${seoActive ? 'SEO Plugin Active' : 'Plugin Inactive'}</span>
        </div>
      </div>

      <div class="gp-grid-2">
        <div class="gp-card">
          <h3>Global SEO, Social &amp; Schema.org</h3>
          <form onsubmit="return GP.saveSEO(event, this)">
            <div class="gp-field"><label>Default Meta Description</label><textarea class="gp-textarea" name="default_description" rows="2" placeholder="Default site description for Google Search...">${esc(seo.default_description || '')}</textarea></div>
            <div class="gp-field">
              <label>Default Social OG Image</label>
              <div style="display:flex;gap:6px;">
                <input class="gp-input" id="seoOgImg" name="default_og_image" value="${esc(seo.default_og_image || '')}" placeholder="/uploads/og-cover.jpg">
                <button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.openMediaModal(u => document.getElementById('seoOgImg').value = u)">Pick</button>
              </div>
            </div>
            <div class="gp-field"><label>Canonical Base URL (opsional)</label><input class="gp-input" name="canonical_base_url" value="${esc(seo.canonical_base_url || '')}" placeholder="https://domainanda.com"></div>
            <div class="gp-field"><label>Twitter / X Handle</label><input class="gp-input" name="twitter_handle" value="${esc(seo.twitter_handle || '')}" placeholder="@alatescms"></div>
            <div class="gp-field"><label>Google Search Console Verification Code</label><input class="gp-input" name="google_verification" value="${esc(seo.google_verification || '')}" placeholder="google-site-verification token"></div>
            <div class="gp-field">
              <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
                <input type="checkbox" name="enable_schema_org" ${seo.enable_schema_org ? 'checked' : ''}>
                Inject Schema.org JSON-LD (WebSite &amp; Article)
              </label>
            </div>
            <div class="gp-field">
              <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
                <input type="checkbox" name="no_index_drafts" ${seo.no_index_drafts ? 'checked' : ''}>
                Add <code>noindex,nofollow</code> on Draft content
              </label>
            </div>
            <button class="gp-btn gp-btn-primary" type="submit">Save SEO Settings</button>
          </form>
        </div>

        <div class="gp-card">
          <h3>Content SEO Audit</h3>
          <p style="font-size:13px;color:#64748b;margin-top:0;">Audit SEO Title and Meta Description readiness across your pages and posts.</p>
          <table class="gp-table">
            <thead><tr><th>Content</th><th>SEO Title</th><th>Meta Desc</th><th></th></tr></thead>
            <tbody>
              ${contents.map(c => {
                const hasTitle = (c.seo_title || c.title || '').length >= 15;
                const hasDesc = (c.seo_description || c.excerpt || '').length >= 40;
                return `
                  <tr>
                    <td><strong>${esc(c.title)}</strong><div style="font-size:11px;color:#64748b;">${esc(c.type)} &bull; /${esc(c.slug)}</div></td>
                    <td><span class="gp-badge ${hasTitle ? 'active' : 'draft'}">${hasTitle ? 'Good' : 'Short'}</span></td>
                    <td><span class="gp-badge ${hasDesc ? 'active' : 'draft'}">${hasDesc ? 'Good' : 'Missing'}</span></td>
                    <td><button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.editContent(${c.id})">Optimize</button></td>
                  </tr>`;
              }).join('')}
            </tbody>
          </table>
        </div>
      </div>
    `;
  }

  async function saveSEO(e, form) {
    e.preventDefault();
    await api('/api/seo', {
      method: 'PUT',
      body: JSON.stringify({
        default_description: form.default_description.value,
        default_og_image: form.default_og_image.value,
        canonical_base_url: form.canonical_base_url.value,
        twitter_handle: form.twitter_handle.value,
        google_verification: form.google_verification.value,
        enable_schema_org: form.enable_schema_org.checked,
        no_index_drafts: form.no_index_drafts.checked
      })
    });
    toast('SEO settings saved!');
    return false;
  }

  async function togglePlugin(slug, active) {
    await api('/api/plugins/toggle', { method: 'POST', body: JSON.stringify({ slug, active }) });
    toast(active ? 'Plugin activated!' : 'Plugin deactivated.');
    render();
  }

  async function renderInbox(ws) {
    const subs = await api('/api/contact');
    ws.innerHTML = `
      <div class="gp-page-head"><h1>Contact Form Inbox</h1></div>
      <table class="gp-table">
        <thead><tr><th>From</th><th>Email</th><th>Message</th><th>Date</th></tr></thead>
        <tbody>
          ${subs.length === 0 ? '<tr><td colspan="4" style="text-align:center;color:#64748b;">No messages received yet.</td></tr>' :
            subs.map(s => `
              <tr>
                <td><strong>${esc(s.name)}</strong></td>
                <td>${esc(s.email)}</td>
                <td>${esc(s.message)}</td>
                <td>${new Date(s.created_at).toLocaleString()}</td>
              </tr>`).join('')}
        </tbody>
      </table>
    `;
  }

  async function renderUsers(ws) {
    const users = await api('/api/users');
    ws.innerHTML = `
      <div class="gp-page-head"><h1>Users</h1></div>
      <div class="gp-grid-2">
        <div class="gp-card">
          <h3>Add New User</h3>
          <form onsubmit="return GP.addUser(event, this)">
            <div class="gp-field"><label>Username</label><input class="gp-input" name="username" required></div>
            <div class="gp-field"><label>Email</label><input class="gp-input" type="email" name="email" required></div>
            <div class="gp-field"><label>Display Name</label><input class="gp-input" name="display_name"></div>
            <div class="gp-field"><label>Role</label>
              <select class="gp-select" name="role">
                <option value="admin">Administrator</option>
                <option value="editor">Editor</option>
                <option value="author">Author</option>
              </select>
            </div>
            <div class="gp-field"><label>Password</label><input class="gp-input" type="password" name="password" minlength="6" required></div>
            <button class="gp-btn gp-btn-primary" type="submit">Create User</button>
          </form>
        </div>
        <div>
          <table class="gp-table">
            <thead><tr><th>User</th><th>Email</th><th>Role</th><th></th></tr></thead>
            <tbody>
              ${users.map(u => `
                <tr>
                  <td><strong>${esc(u.display_name)}</strong><div style="font-size:12px;color:#64748b;">@${esc(u.username)}</div></td>
                  <td>${esc(u.email)}</td>
                  <td><span class="gp-badge">${esc(u.role)}</span></td>
                  <td><button class="gp-btn gp-btn-danger gp-btn-sm" onclick="GP.delUser(${u.id})">Delete</button></td>
                </tr>`).join('')}
            </tbody>
          </table>
        </div>
      </div>
    `;
  }

  async function addUser(e, form) {
    e.preventDefault();
    await api('/api/users', {
      method: 'POST',
      body: JSON.stringify({
        username: form.username.value,
        email: form.email.value,
        display_name: form.display_name.value,
        role: form.role.value,
        password: form.password.value
      })
    });
    toast('User added!');
    render();
    return false;
  }

  async function delUser(id) {
    if (!confirm('Delete this user?')) return;
    await api('/api/users/' + id, { method: 'DELETE' });
    toast('User removed.');
    render();
  }

  async function renderSettings(ws) {
    const s = await api('/api/settings');
    ws.innerHTML = `
      <div class="gp-page-head"><h1>General &amp; Reading Settings</h1></div>
      <div class="gp-card" style="max-width:720px;">
        <form onsubmit="return GP.saveGeneralSettings(event, this)">
          <div class="gp-field"><label>Site Title</label><input class="gp-input" name="site_title" value="${esc(s.site_title)}" required></div>
          <div class="gp-field"><label>Tagline</label><input class="gp-input" name="site_tagline" value="${esc(s.site_tagline)}"></div>
          <div class="gp-field">
            <label>Your Homepage Displays</label>
            <select class="gp-select" name="homepage_mode">
              <option value="page" ${s.homepage_mode === 'page' ? 'selected' : ''}>A static page (built with Drag &amp; Drop)</option>
              <option value="posts" ${s.homepage_mode === 'posts' ? 'selected' : ''}>Your latest blog posts</option>
            </select>
          </div>
          <div class="gp-field"><label>Blog Posts Per Page</label><input class="gp-input" type="number" min="1" max="50" name="posts_per_page" value="${s.posts_per_page}"></div>
          <div class="gp-field">
            <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
              <input type="checkbox" name="show_reading_time" ${s.show_reading_time ? 'checked' : ''}>
              Show Reading Time Badge on Blog Posts
            </label>
          </div>
          <div class="gp-field">
            <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
              <input type="checkbox" name="show_sidebar" ${s.show_sidebar !== false ? 'checked' : ''}>
              Show Sidebar Widgets (Sidebar Menu &amp; Ads) on Public Pages
            </label>
          </div>
          <div class="gp-field">
            <label style="display:flex;align-items:center;gap:8px;cursor:pointer;">
              <input type="checkbox" name="telemetry_enabled" ${!s.telemetry_disabled ? 'checked' : ''}>
              Share Anonymous Usage Statistics (version, OS, active theme — no personal or site domain data)
            </label>
          </div>
          <button class="gp-btn gp-btn-primary" type="submit">Save Changes</button>
        </form>
      </div>
    `;
  }

  async function saveGeneralSettings(e, form) {
    e.preventDefault();
    const cur = await api('/api/settings');
    cur.site_title = form.site_title.value;
    cur.site_tagline = form.site_tagline.value;
    cur.homepage_mode = form.homepage_mode.value;
    cur.posts_per_page = parseInt(form.posts_per_page.value || '9', 10);
    cur.show_reading_time = form.show_reading_time.checked;
    cur.show_sidebar = form.show_sidebar.checked;
    cur.telemetry_disabled = !form.telemetry_enabled.checked;
    await api('/api/settings', { method: 'PUT', body: JSON.stringify(cur) });
    document.getElementById('topSiteTitle').textContent = cur.site_title;
    toast('Settings saved!');
    return false;
  }

  async function renderClaudeAI(ws) {
    const cfg = await api('/api/ai/claude/config');
    ws.innerHTML = `
      <div class="gp-page-head">
        <div>
          <h1>Claude AI Website Designer</h1>
          <div style="color:#64748b;font-size:13px;margin-top:2px;">Describe what website or page you need in plain language — Claude AI generates ready-to-edit Sayap blocks.</div>
        </div>
        <span class="gp-badge ${cfg.configured ? 'active' : ''}">${cfg.configured ? 'Claude API Connected' : 'Key Optional (Bridge Available)'}</span>
      </div>

      ${!cfg.plugin_active ? `<div class="gp-card" style="border-left:4px solid #dc2626;"><strong>Claude AI Designer plugin is currently inactive.</strong> <a href="#plugins">Activate it in Plugins</a> to generate pages.</div>` : ''}

      <div class="gp-grid-2">
        <div class="gp-card">
          <h3>1. Generate Sayap Page or Post with Claude</h3>
          <div style="display:flex;gap:6px;flex-wrap:wrap;margin-bottom:12px;">
            <button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.fillClaudePrompt('Create a warm specialty coffee shop landing page in Indonesian with Hero banner, 3 signature menu cards, founder quote, and order contact form.')">☕ Coffee Shop</button>
            <button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.fillClaudePrompt('Design a minimalist freelance UI/UX designer portfolio page with hero intro, 3 key services, editorial bio, and project inquiry form.')">💼 Portfolio</button>
            <button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.fillClaudePrompt('Buatkan halaman profil perusahaan jasa konsultasi digital UMKM dengan hero profesional, 3 keunggulan utama, testimoni, dan formulir konsultasi gratis.')">🏢 Company Profile</button>
          </div>
          <form onsubmit="return GP.runClaudeDesign(event, this)">
            <div class="gp-field">
              <label>Describe Your Desired Page / Article</label>
              <textarea id="claudePromptInput" class="gp-textarea" name="prompt" rows="4" placeholder="Example: Design a modern consulting landing page with dark navy hero, 3 service cards, client quote, and contact form." required></textarea>
            </div>
            <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px;">
              <div class="gp-field">
                <label>Content Type</label>
                <select class="gp-select" name="target_type">
                  <option value="page">Static Page (Sayap Layout)</option>
                  <option value="post">Blog Article</option>
                </select>
              </div>
              <div class="gp-field">
                <label>Initial Status</label>
                <select class="gp-select" name="status">
                  <option value="published">Publish Immediately</option>
                  <option value="draft">Save as Draft First</option>
                </select>
              </div>
            </div>
            <div style="display:flex;gap:8px;flex-wrap:wrap;">
              <button type="submit" class="gp-btn gp-btn-primary" id="claudeGenBtn">✨ Generate &amp; Open in Sayap Builder</button>
              <button type="button" class="gp-btn gp-btn-secondary" onclick="GP.copyClaudeWebPrompt()">📋 Copy Prompt for Free Claude.ai</button>
            </div>
          </form>
          <div id="claudeDesignStatus" style="margin-top:12px;font-size:13px;color:#475569;"></div>
        </div>

        <div>
          <div class="gp-card">
            <h3>2. Connect Anthropic Claude API Key</h3>
            <form onsubmit="return GP.saveClaudeConfig(event, this)">
              <div class="gp-field">
                <label>Anthropic API Key ${cfg.has_saved_key ? '(Saved securely)' : cfg.has_env_key ? '(Using server ANTHROPIC_API_KEY)' : '(sk-ant-...)'}</label>
                <input class="gp-input" type="password" name="api_key" placeholder="${cfg.has_saved_key ? '•••••••••••••••• (leave blank to keep)' : 'sk-ant-api03-...'}" autocomplete="off">
              </div>
              <div class="gp-field">
                <label>Claude Model</label>
                <select class="gp-select" name="model">
                  <option value="claude-sonnet-4-20250514" ${cfg.model === 'claude-sonnet-4-20250514' ? 'selected' : ''}>Claude Sonnet 4 (Recommended)</option>
                  <option value="claude-3-7-sonnet-20250219" ${cfg.model === 'claude-3-7-sonnet-20250219' ? 'selected' : ''}>Claude 3.7 Sonnet</option>
                  <option value="claude-3-5-haiku-20241022" ${cfg.model === 'claude-3-5-haiku-20241022' ? 'selected' : ''}>Claude 3.5 Haiku (Fastest)</option>
                </select>
              </div>
              <div style="display:flex;gap:8px;">
                <button type="submit" class="gp-btn gp-btn-primary gp-btn-sm">Save Claude Settings</button>
              </div>
            </form>
          </div>

          <div class="gp-card">
            <h3>3. Free Claude.ai Web Chat JSON Bridge</h3>
            <p style="font-size:12.5px;color:#64748b;margin:0 0 10px;">No API key yet? Click <strong>Copy Prompt for Free Claude.ai</strong>, paste it in <a href="https://claude.ai/new" target="_blank">claude.ai</a>, then paste Claude&rsquo;s JSON response below:</p>
            <form onsubmit="return GP.applyClaudeBridgeJSON(event, this)">
              <div class="gp-field">
                <textarea class="gp-textarea" name="raw_json" rows="4" placeholder='{"title":"...","blocks":[...]}' required></textarea>
              </div>
              <input type="hidden" name="target_type" value="page">
              <input type="hidden" name="status" value="published">
              <button type="submit" class="gp-btn gp-btn-secondary gp-btn-sm">🚀 Apply JSON &amp; Open in Sayap</button>
            </form>
          </div>

          <div class="gp-card">
            <h3>4. Direct Claude MCP Tool Server (All 12 Plugins in Claude)</h3>
            <p style="font-size:12.5px;color:#64748b;margin:0 0 8px;">Connect Claude Desktop, Claude Code, or Custom MCP Connectors directly to manage all 12 plugins and publish Sayap pages from inside Claude:</p>
            <div style="font-size:12px;background:#0f172a;color:#e2e8f0;padding:10px 12px;border-radius:6px;font-family:monospace;overflow-x:auto;">
              POST ${esc(location.origin)}/mcp<br>
              Authorization: Bearer ${esc(cfg.mcp_token || '')}
            </div>
          </div>
        </div>
      </div>
    `;
  }

  function fillClaudePrompt(txt) {
    const el = document.getElementById('claudePromptInput');
    if (el) { el.value = txt; el.focus(); }
  }

  async function saveClaudeConfig(e, form) {
    e.preventDefault();
    await api('/api/ai/claude/config', {
      method: 'POST',
      body: JSON.stringify({ api_key: form.api_key.value, model: form.model.value })
    });
    toast('Claude AI settings saved!');
    await render();
    return false;
  }

  async function runClaudeDesign(e, form) {
    e.preventDefault();
    const btn = document.getElementById('claudeGenBtn');
    const st = document.getElementById('claudeDesignStatus');
    btn.disabled = true;
    btn.textContent = 'Designing with Claude AI...';
    st.textContent = '';
    try {
      const res = await api('/api/ai/claude/design', {
        method: 'POST',
        body: JSON.stringify({
          prompt: form.prompt.value,
          target_type: form.target_type.value,
          status: form.status.value,
          save: true
        })
      });
      if (res.needs_key && res.copy_prompt) {
        if (navigator.clipboard) await navigator.clipboard.writeText(res.copy_prompt).catch(() => {});
        st.innerHTML = 'No Claude API key saved yet — ready-to-paste prompt copied! Paste it into <a href="https://claude.ai/new" target="_blank">claude.ai</a> and drop the JSON reply in box #3, or save your API key in box #2.';
        toast('Prompt copied for free Claude.ai');
      } else if (res.item?.id) {
        toast('Claude AI page generated! Opening Sayap Builder...');
        await editContent(res.item.id);
      }
    } catch (err) {
      st.style.color = '#dc2626';
      st.textContent = err.message;
    } finally {
      if (document.getElementById('claudeGenBtn')) {
        btn.disabled = false;
        btn.textContent = '✨ Generate & Open in Sayap Builder';
      }
    }
    return false;
  }

  async function copyClaudeWebPrompt() {
    const promptVal = (document.getElementById('claudePromptInput')?.value || 'Design a clean modern homepage for my business.').trim();
    const res = await api('/api/ai/claude/design', {
      method: 'POST',
      body: JSON.stringify({ prompt: promptVal, prompt_only: true })
    });
    const textToCopy = res.copy_prompt || promptVal;
    if (navigator.clipboard) await navigator.clipboard.writeText(textToCopy).catch(() => {});
    toast('Claude.ai design prompt copied!');
    window.open('https://claude.ai/new', '_blank', 'noopener');
  }

  async function applyClaudeBridgeJSON(e, form) {
    e.preventDefault();
    const res = await api('/api/ai/claude/apply-json', {
      method: 'POST',
      body: JSON.stringify({
        raw_json: form.raw_json.value,
        target_type: form.target_type.value,
        status: form.status.value
      })
    });
    if (res.item?.id) {
      toast('Claude JSON applied! Opening Sayap Builder...');
      await editContent(res.item.id);
    }
    return false;
  }

  window.addEventListener('hashchange', () => {
    navigate((location.hash || '#dashboard').replace('#', ''));
  });

  window.addEventListener('DOMContentLoaded', () => {
    navigate((location.hash || '#dashboard').replace('#', ''));
  });

  return {
    api, toast, navigate, quickDraft,
    openNewEditor, editContent, deleteContent,
    addCategory, delCategory, delMedia,
    openMediaModal, pickMedia, closeMediaModal,
    activateTheme, applyThemeDemo, showThemeDetails, closeThemeDetails, previewThemeDemo, setDemoViewport, closeThemeDemo, saveCustomizer, saveSEO,
    addWidget, setWField, setWProp, toggleWidget, moveWidget, delWidget, saveWidgets, refreshWidgetArea: renderWidgetArea,
    addMenuItem, updateMenuItem, moveMenu, delMenu, saveMenu,
    togglePlugin, addUser, delUser, saveGeneralSettings,
    fillClaudePrompt, saveClaudeConfig, runClaudeDesign, copyClaudeWebPrompt, applyClaudeBridgeJSON
  };
})();
