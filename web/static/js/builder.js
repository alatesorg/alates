/* Alates Sayap Visual Page Builder */
window.GPBuilder = (() => {
  const WIDGETS = [
    // Basic
    { type: 'columns', cat: 'Basic', icon: '▥', label: 'Inner Section' },
    { type: 'heading', cat: 'Basic', icon: '🔤', label: 'Heading' },
    { type: 'image', cat: 'Basic', icon: '🖼️', label: 'Image' },
    { type: 'paragraph', cat: 'Basic', icon: '¶', label: 'Text Editor' },
    { type: 'video', cat: 'Basic', icon: '▶️', label: 'Video' },
    { type: 'button', cat: 'Basic', icon: '🔘', label: 'Button' },
    { type: 'divider', cat: 'Basic', icon: '➖', label: 'Divider' },
    { type: 'spacer', cat: 'Basic', icon: '↕️', label: 'Spacer' },
    { type: 'maps', cat: 'Basic', icon: '📍', label: 'Google Maps' },
    { type: 'icon_box', cat: 'Basic', icon: '✨', label: 'Icon Box' },
    // Pro & Marketing
    { type: 'hero', cat: 'Pro', icon: '🌄', label: 'Hero / CTA' },
    { type: 'cards', cat: 'Pro', icon: '🃏', label: 'Feature Cards' },
    { type: 'quote', cat: 'Pro', icon: '❝', label: 'Testimonial' },
    { type: 'counter', cat: 'Pro', icon: '🔢', label: 'Counter' },
    { type: 'progress', cat: 'Pro', icon: '📊', label: 'Progress Bar' },
    { type: 'accordion', cat: 'Pro', icon: '📑', label: 'Accordion / FAQ' },
    { type: 'pricing', cat: 'Pro', icon: '💳', label: 'Pricing Table' },
    { type: 'team', cat: 'Pro', icon: '👥', label: 'Team Grid' },
    { type: 'logos', cat: 'Pro', icon: '🏢', label: 'Partner Logos' },
    { type: 'posts_feed', cat: 'Pro', icon: '📰', label: 'Posts Grid' },
    { type: 'contact_form', cat: 'Pro', icon: '✉️', label: 'Contact Form' },
    { type: 'ad_banner', cat: 'Pro', icon: '📢', label: 'Ad Banner' },
    { type: 'sidebar_menu', cat: 'Pro', icon: '🧭', label: 'Sidebar Menu' },
    { type: 'html', cat: 'Pro', icon: '</>', label: 'Custom HTML' }
  ];

  const TEMPLATES = [
    {
      name: 'Hero + CTA Section',
      desc: 'Full-width hero banner with badge, headline, and dual buttons.',
      blocks: () => [defaultBlock('hero')]
    },
    {
      name: '3-Column Stats Counter',
      desc: 'Three animated KPI counters side by side.',
      blocks: () => [{
        id: uid(), type: 'columns', props: { columns: 3, layout: '33-33-33' },
        children: [
          [{ id: uid(), type: 'counter', props: { icon: 'trending', number: '1,250', suffix: '+', title: 'Projects Launched', align: 'center' } }],
          [{ id: uid(), type: 'counter', props: { icon: 'award', number: '99', suffix: '%', title: 'Client Satisfaction', align: 'center' } }],
          [{ id: uid(), type: 'counter', props: { icon: 'globe', number: '24', suffix: '/7', title: 'Active Support', align: 'center' } }]
        ]
      }]
    },
    {
      name: 'FAQ Accordion Block',
      desc: 'Expandable question and answer section.',
      blocks: () => [defaultBlock('accordion')]
    },
    {
      name: '2-Column About + Skills',
      desc: 'Company intro on the left and progress bars on the right.',
      blocks: () => [{
        id: uid(), type: 'columns', props: { columns: 2, layout: '50-50' },
        children: [
          [
            { id: uid(), type: 'heading', props: { text: 'Why Work With Us', level: 'h2', align: 'left' } },
            { id: uid(), type: 'paragraph', props: { html: '<p>Built with Go single-binary speed and Sayap visual precision.</p>', align: 'left' } }
          ],
          [
            { id: uid(), type: 'progress', props: { title: 'Page Speed Score', percent: 98, barColor: '#2563eb' } },
            { id: uid(), type: 'progress', props: { title: 'SEO Optimization', percent: 95, barColor: '#10b981' } }
          ]
        ]
      }]
    },
    {
      name: 'Contact + Google Maps Split',
      desc: 'Contact form paired with embedded location map.',
      blocks: () => [{
        id: uid(), type: 'columns', props: { columns: 2, layout: '50-50' },
        children: [
          [defaultBlock('contact_form')],
          [defaultBlock('maps')]
        ]
      }]
    },
    {
      name: 'Feature Cards Grid',
      desc: 'Three icon feature cards in a clean row.',
      blocks: () => [defaultBlock('cards')]
    }
  ];

  let state = {
    doc: null,
    blocks: [],
    selectedId: null,
    selectedSubIdx: 0,
    panelMode: 'widgets', // 'widgets' | 'inspector' | 'doc'
    styleTab: 'content',  // 'content' | 'style' | 'advanced'
    widgetQuery: '',
    showStructurePicker: false,
    showNavigator: false,
    categories: [],
    dragPayload: null,
    history: [],
    historyIdx: -1,
    onSaved: null
  };

  function destroyTinyMCE() {
    if (window.tinymce) {
      try { window.tinymce.remove(); } catch (_) {}
    }
  }

  function mountTinyMCE(selector, initialHTML, onChange, height = 200) {
    if (!window.tinymce) return;
    setTimeout(() => {
      const el = document.querySelector(selector);
      if (!el) return;
      window.tinymce.init({
        selector,
        base_url: '/static/vendor/tinymce',
        suffix: '.min',
        license_key: 'gpl',
        menubar: false,
        branding: false,
        promotion: false,
        statusbar: false,
        height: Math.max(height, 220),
        plugins: 'link lists image table code autolink charmap',
        toolbar_mode: 'wrap',
        toolbar: 'blocks bold italic underline strikethrough | forecolor backcolor | alignleft aligncenter alignright | bullist numlist blockquote | link image table charmap removeformat code',
        file_picker_types: 'image',
        file_picker_callback: (cb) => {
          GP.openMediaModal(url => cb(url, { alt: 'Media image' }));
        },
        setup: (editor) => {
          editor.on('init', () => {
            editor.setContent(initialHTML || '');
          });
          const sync = () => onChange(editor.getContent());
          editor.on('input change keyup SetContent', sync);
        }
      });
    }, 0);
  }

  function uid() {
    return 'el_' + Math.random().toString(36).slice(2, 9);
  }

  function esc(str) {
    return String(str ?? '').replace(/[&<>"']/g, m => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[m]));
  }

  function defaultBlock(type) {
    const id = uid();
    switch (type) {
      case 'hero':
        return {
          id, type, styles: {},
          props: {
            badge: 'Featured',
            title: 'Your Stunning Headline',
            subtitle: 'Design every section visually with Alates Sayap.',
            buttonText: 'Get Started',
            buttonUrl: '#contact',
            secText: 'Learn More',
            secUrl: '/about',
            align: 'center',
            bgColor: '#0f172a',
            textColor: '#ffffff'
          }
        };
      case 'heading':
        return { id, type, styles: {}, props: { text: 'Add Your Heading Text Here', level: 'h2', align: 'left' } };
      case 'paragraph':
        return { id, type, styles: {}, props: { html: '<p>Click here to edit this text directly on the canvas. Bold, italic, or add links effortlessly.</p>', align: 'left' } };
      case 'image':
        return { id, type, styles: {}, props: { src: '', alt: 'Image', caption: '' } };
      case 'button':
        return { id, type, styles: {}, props: { text: 'Click Here', url: '#', style: 'primary', align: 'left' } };
      case 'columns':
        return { id, type, styles: {}, props: { columns: 2, layout: '50-50' }, children: [[], []] };
      case 'cards':
        return {
          id, type, styles: {},
          props: {
            heading: 'Key Features',
            items: [
              { icon: '⚡', title: 'Fast Setup', desc: 'Launch your website in minutes.' },
              { icon: '🎨', title: 'Visual Design', desc: 'Full Style & Advanced controls.' },
              { icon: '🔌', title: 'Extensible', desc: 'SEO Pro, Widgets & Ads built-in.' }
            ]
          }
        };
      case 'quote':
        return { id, type, styles: {}, props: { text: 'Great design is as little design as possible.', author: 'Dieter Rams' } };
      case 'divider':
        return { id, type, styles: {}, props: { height: 24, line: true } };
      case 'spacer':
        return { id, type, styles: {}, props: { height: 48 } };
      case 'icon_box':
        return { id, type, styles: {}, props: { icon: 'layers', title: 'Icon Box Title', description: 'Add your feature description here.', align: 'center' } };
      case 'accordion':
        return {
          id, type, styles: {},
          props: {
            heading: 'Frequently Asked Questions',
            items: [
              { title: 'Is Alates free & open-source?', content: 'Yes, Alates is MIT-licensed and free to deploy anywhere.' },
              { title: 'Is Sayap included out of the box?', content: 'Yes, Alates Sayap is pre-installed and active immediately.' }
            ]
          }
        };
      case 'counter':
        return { id, type, styles: {}, props: { icon: 'trending', number: '500', suffix: '+', title: 'Happy Customers', align: 'center' } };
      case 'progress':
        return { id, type, styles: {}, props: { title: 'Web Performance', percent: 92, barColor: '#92003B' } };
      case 'maps':
        return { id, type, styles: {}, props: { address: 'One World Trade Center, New York, NY', height: 320 } };
      case 'pricing':
        return {
          id, type, styles: {},
          props: {
            heading: 'Flexible Pricing Plans',
            subheading: 'Choose the package tailored to your team size and goals.',
            plans: [
              { name: 'Starter', price: '$49', period: '/mo', featured: false, features: ['5 Visual Pages', 'SEO Pro Basics', 'Email Support'], buttonText: 'Get Started', buttonUrl: '#contact' },
              { name: 'Growth Pro', price: '$149', period: '/mo', featured: true, features: ['Unlimited Pages', 'Sayap Pro Widgets', 'Ad Slots & Analytics', 'Priority Support'], buttonText: 'Start Free Trial', buttonUrl: '#contact' },
              { name: 'Enterprise', price: 'Custom', period: '', featured: false, features: ['Dedicated SLA', 'Custom Integrations', 'Account Manager'], buttonText: 'Contact Sales', buttonUrl: '#contact' }
            ]
          }
        };
      case 'team':
        return {
          id, type, styles: {},
          props: {
            heading: 'Meet Our Leadership',
            subheading: 'Experienced advisors, engineers, and strategists.',
            members: [
              { avatar: '/static/img/demos/portrait-1.jpg', name: 'Claire Bennett', role: 'Managing Partner', bio: '15+ years advising Fortune 500 executives on digital growth.' },
              { avatar: '/static/img/demos/portrait-2.jpg', name: 'Marcus Sterling', role: 'Head of Strategy', bio: 'Former SaaS VP scaling B2B acquisition engines globally.' },
              { avatar: '/static/img/demos/portrait-3.jpg', name: 'Dr. Ethan Park', role: 'Principal Architect', bio: 'Leads high-reliability Go and cloud infrastructure.' }
            ]
          }
        };
      case 'logos':
        return {
          id, type, styles: {},
          props: {
            title: 'Trusted by 400+ Leading Organizations',
            items: ['NORTHSTAR', 'MERIDIAN', 'APEX LABS', 'CLOUDCORE', 'VANGUARD']
          }
        };
      case 'video':
        return { id, type, styles: {}, props: { url: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ' } };
      case 'posts_feed':
        return { id, type, styles: {}, props: { heading: 'Latest From Blog', limit: 3 } };
      case 'sidebar_menu':
        return { id, type, styles: {}, props: { title: 'Navigation', menu_location: 'sidebar' } };
      case 'ad_banner':
        return {
          id, type, styles: {},
          props: {
            mode: 'promo', headline: 'Place Your Ad Here',
            description: 'Banner ad or sponsored product promotion.', buttonText: 'Learn More',
            linkUrl: 'https://example.com', bgColor: '#1e293b', textColor: '#ffffff',
            imageUrl: '', alt: 'Advertisement', adCode: '', showBadge: true, badgeText: 'Advertisement'
          }
        };
      case 'contact_form':
        return { id, type, styles: {}, props: { heading: 'Contact Us', subheading: 'We reply within 24 hours.', buttonText: 'Send Message' } };
      case 'html':
        return { id, type, styles: {}, props: { html: '<div style="padding:16px;background:#f8fafc;border-radius:8px;">Custom HTML Block</div>' } };
      default:
        return { id, type: 'paragraph', styles: {}, props: { html: '<p>Text block</p>', align: 'left' } };
    }
  }

  function pushHistory() {
    const snap = JSON.stringify(state.blocks);
    if (state.history[state.historyIdx] === snap) return;
    state.history = state.history.slice(0, state.historyIdx + 1);
    state.history.push(snap);
    if (state.history.length > 40) state.history.shift();
    state.historyIdx = state.history.length - 1;
  }

  function undo() {
    if (state.historyIdx <= 0) return;
    state.historyIdx--;
    state.blocks = JSON.parse(state.history[state.historyIdx]);
    renderAll();
    GP.toast('Undo');
  }

  function redo() {
    if (state.historyIdx >= state.history.length - 1) return;
    state.historyIdx++;
    state.blocks = JSON.parse(state.history[state.historyIdx]);
    renderAll();
    GP.toast('Redo');
  }

  async function open(contentItem, onSaved) {
    state.doc = JSON.parse(JSON.stringify(contentItem));
    state.blocks = Array.isArray(state.doc.blocks) ? state.doc.blocks : [];
    state.selectedId = null;
    state.panelMode = 'widgets';
    state.styleTab = 'content';
    state.widgetQuery = '';
    state.showStructurePicker = false;
    state.history = [JSON.stringify(state.blocks)];
    state.historyIdx = 0;
    state.onSaved = onSaved;

    try {
      state.categories = await GP.api('/api/categories');
    } catch (_) {
      state.categories = [];
    }

    document.getElementById('bTitleInput').value = state.doc.title || '';
    document.getElementById('bTypeBadge').textContent = (state.doc.type || 'page').toUpperCase();
    document.getElementById('bStatusSelect').value = state.doc.status || 'draft';

    const preview = document.getElementById('bPreviewLink');
    if (state.doc.id && state.doc.status === 'published') {
      preview.hidden = false;
      preview.href = state.doc.is_homepage ? '/' : (state.doc.type === 'post' ? '/post/' + state.doc.slug : '/' + state.doc.slug);
    } else {
      preview.hidden = true;
    }

    renderAll();
    document.getElementById('gpBuilderOverlay').hidden = false;
  }

  function close() {
    destroyTinyMCE();
    document.getElementById('gpBuilderOverlay').hidden = true;
  }

  function renderAll() {
    renderPanel();
    renderCanvas();
    if (state.showNavigator) renderNavigator();
  }

  function showWidgets() {
    state.selectedId = null;
    state.panelMode = 'widgets';
    renderAll();
  }

  function showDocSettings() {
    state.panelMode = 'doc';
    renderPanel();
  }

  function toggleNavigator() {
    state.showNavigator = !state.showNavigator;
    document.getElementById('elNavigator').hidden = !state.showNavigator;
    document.getElementById('elBtnNav').classList.toggle('active', state.showNavigator);
    if (state.showNavigator) renderNavigator();
  }

  function setViewport(vp, btn) {
    const canvas = document.getElementById('bCanvas');
    canvas.classList.remove('vp-desktop', 'vp-tablet', 'vp-mobile');
    canvas.classList.add('vp-' + vp);
    document.querySelectorAll('.vp-btn').forEach(b => b.classList.remove('active'));
    if (btn) btn.classList.add('active');
  }

  function renderPanel() {
    destroyTinyMCE();
    const body = document.getElementById('elPanelBody');
    document.getElementById('elBtnSettings').classList.toggle('active', state.panelMode === 'doc');

    if (state.panelMode === 'doc') {
      renderDocPanel(body);
      return;
    }

    const selected = findBlock(state.selectedId);
    if (state.panelMode === 'inspector' && selected) {
      renderInspectorPanel(body, selected);
      return;
    }

    // Widgets Drawer
    const q = state.widgetQuery.trim().toLowerCase();
    const filtered = WIDGETS.filter(w => !q || w.label.toLowerCase().includes(q) || w.type.includes(q));
    const renderGroup = (cat, title) => {
      const list = filtered.filter(w => w.cat === cat);
      if (!list.length) return '';
      return `
        <div class="el-cat-title">${title}</div>
        <div class="el-widgets-grid">
          ${list.map(w => `
            <div class="el-widget-card" draggable="true" data-palette-type="${w.type}">
              <span class="el-widget-ico">${w.icon}</span>
              <span class="el-widget-lbl">${esc(w.label)}</span>
            </div>`).join('')}
        </div>`;
    };

    body.innerHTML = `
      <input class="el-search" id="elWidgetSearch" type="search" placeholder="Search Widget..." value="${esc(state.widgetQuery)}">
      ${renderGroup('Basic', 'Basic Elements')}
      ${renderGroup('Pro', 'Pro & Marketing')}
    `;

    const searchEl = document.getElementById('elWidgetSearch');
    searchEl.addEventListener('input', e => {
      state.widgetQuery = e.target.value;
      const pos = e.target.selectionStart;
      renderPanel();
      const again = document.getElementById('elWidgetSearch');
      if (again) { again.focus(); again.setSelectionRange(pos, pos); }
    });

    body.querySelectorAll('.el-widget-card').forEach(card => {
      card.addEventListener('dragstart', e => {
        state.dragPayload = { source: 'palette', type: card.dataset.paletteType };
        e.dataTransfer.effectAllowed = 'copy';
        e.dataTransfer.setData('text/plain', card.dataset.paletteType);
      });
      card.addEventListener('click', () => {
        const blk = defaultBlock(card.dataset.paletteType);
        state.blocks.push(blk);
        pushHistory();
        state.selectedId = blk.id;
        state.panelMode = 'inspector';
        state.styleTab = 'content';
        renderAll();
      });
    });
  }

  function findLoc(list, id) {
    for (let i = 0; i < list.length; i++) {
      if (list[i].id === id) return { list, index: i, block: list[i] };
      if (Array.isArray(list[i].children)) {
        for (const col of list[i].children) {
          const found = findLoc(col, id);
          if (found) return found;
        }
      }
    }
    return null;
  }

  function findBlock(id) {
    return id ? (findLoc(state.blocks, id)?.block || null) : null;
  }

  function removeBlockById(id) {
    const loc = findLoc(state.blocks, id);
    if (!loc) return null;
    const [removed] = loc.list.splice(loc.index, 1);
    return removed;
  }

  function moveBlock(id, dir) {
    const loc = findLoc(state.blocks, id);
    if (!loc) return;
    const ni = loc.index + dir;
    if (ni < 0 || ni >= loc.list.length) return;
    const [blk] = loc.list.splice(loc.index, 1);
    loc.list.splice(ni, 0, blk);
    pushHistory();
    renderAll();
  }

  function duplicateBlock(id) {
    const loc = findLoc(state.blocks, id);
    if (!loc) return;
    const clone = JSON.parse(JSON.stringify(loc.block));
    assignNewIDs(clone);
    loc.list.splice(loc.index + 1, 0, clone);
    pushHistory();
    state.selectedId = clone.id;
    state.panelMode = 'inspector';
    renderAll();
  }

  function assignNewIDs(blk) {
    blk.id = uid();
    if (Array.isArray(blk.children)) {
      blk.children.forEach(col => col.forEach(assignNewIDs));
    }
  }

  function buildCanvasInlineStyle(blk) {
    const st = blk.styles || {};
    const parts = [];
    if (st.bgColor) parts.push(`background:${st.bgColor}`);
    if (st.textColor) parts.push(`color:${st.textColor}`);
    if (st.fontSize) parts.push(`font-size:${st.fontSize}px`);
    if (st.fontWeight) parts.push(`font-weight:${st.fontWeight}`);
    if (st.borderRadius) parts.push(`border-radius:${st.borderRadius}px`);
    if (st.borderWidth && parseInt(st.borderWidth, 10) > 0) {
      parts.push(`border:${st.borderWidth}px solid ${st.borderColor || '#cbd5e1'}`);
    }
    if (st.boxShadow === 'soft') parts.push('box-shadow:0 4px 16px rgba(15,23,42,0.06)');
    if (st.boxShadow === 'medium') parts.push('box-shadow:0 10px 28px rgba(15,23,42,0.12)');
    if (st.boxShadow === 'strong') parts.push('box-shadow:0 20px 45px rgba(15,23,42,0.20)');
    ['Top', 'Right', 'Bottom', 'Left'].forEach(side => {
      if (st['margin' + side]) parts.push(`margin-${side.toLowerCase()}:${st['margin' + side]}px`);
      if (st['padding' + side]) parts.push(`padding-${side.toLowerCase()}:${st['padding' + side]}px`);
    });
    return parts.join(';');
  }

  function renderCanvas() {
    const canvas = document.getElementById('bCanvas');
    const blocksHTML = state.blocks.map(b => renderCanvasBlock(b)).join('');
    const structHTML = state.showStructurePicker ? `
      <div class="el-structure-grid">
        <button class="el-struct-opt" onclick="GPBuilder.addStructure(1,'100')">1 Column</button>
        <button class="el-struct-opt" onclick="GPBuilder.addStructure(2,'50-50')">2 Cols (50/50)</button>
        <button class="el-struct-opt" onclick="GPBuilder.addStructure(3,'33-33-33')">3 Cols (33/33/33)</button>
        <button class="el-struct-opt" onclick="GPBuilder.addStructure(4,'25-25-25-25')">4 Columns</button>
        <button class="el-struct-opt" onclick="GPBuilder.addStructure(2,'70-30')">Sidebar Right (70/30)</button>
        <button class="el-struct-opt" onclick="GPBuilder.addStructure(2,'30-70')">Sidebar Left (30/70)</button>
      </div>` : '';

    canvas.innerHTML = `
      ${blocksHTML || `<div class="gp-canvas-empty" id="bEmptyDrop"><h3>Drag Widget Here</h3><p>Drag elements from the Sayap panel on the left or click + below.</p></div>`}
      <div class="el-add-section-box" id="bTailDrop">
        <div class="el-add-actions">
          <button type="button" class="el-circle-btn el-circle-add" onclick="GPBuilder.toggleStructure()" title="Add Section">+</button>
          <button type="button" class="el-circle-btn el-circle-tpl" onclick="GPBuilder.openTemplates()" title="Add Template">📁</button>
        </div>
        <div style="font-size:12px;color:#64748b;">Add New Section or Insert Template (or drop widget here)</div>
        ${structHTML}
      </div>
    `;

    bindCanvasEvents(canvas);
  }

  function renderCanvasBlock(blk) {
    const sel = blk.id === state.selectedId ? 'selected' : '';
    const inlineStyle = buildCanvasInlineStyle(blk);
    return `
      <div class="gp-cblock ${sel}" data-block-id="${blk.id}" draggable="true" style="${esc(inlineStyle)}">
        <div class="gp-cblock-bar">
          <span class="gp-cblock-type">${esc(blk.type)}</span>
          <button type="button" title="Move Up" onclick="event.stopPropagation();GPBuilder.move('${blk.id}', -1)">↑</button>
          <button type="button" title="Move Down" onclick="event.stopPropagation();GPBuilder.move('${blk.id}', 1)">↓</button>
          <button type="button" title="Duplicate" onclick="event.stopPropagation();GPBuilder.dup('${blk.id}')">⧉</button>
          <button type="button" title="Delete" onclick="event.stopPropagation();GPBuilder.del('${blk.id}')">✕</button>
        </div>
        ${renderBlockPreview(blk)}
      </div>
    `;
  }

  function renderBlockPreview(blk) {
    const p = blk.props || {};
    switch (blk.type) {
      case 'hero':
        return `
          <div class="cv-hero" style="background:${esc(p.bgColor || '#0f172a')};color:${esc(p.textColor || '#ffffff')};text-align:${esc(p.align || 'center')};">
            ${p.badge ? `<span class="cv-hero-badge">${esc(p.badge)}</span>` : ''}
            <h1 contenteditable="true" data-bind="title" data-id="${blk.id}">${esc(p.title || '')}</h1>
            <div style="opacity:0.9;font-size:15px;margin-bottom:14px;">${p.subtitle || ''}</div>
            <div style="display:flex;gap:10px;justify-content:${p.align === 'left' ? 'flex-start' : 'center'};flex-wrap:wrap;">
              ${p.buttonText ? `<span class="cv-btn-fake">${esc(p.buttonText)}</span>` : ''}
              ${p.secText ? `<span class="cv-btn-fake" style="background:rgba(255,255,255,0.12);border:1px solid rgba(255,255,255,0.4);">${esc(p.secText)}</span>` : ''}
            </div>
          </div>`;
      case 'heading': {
        const lvl = ['h1', 'h2', 'h3', 'h4'].includes(p.level) ? p.level : 'h2';
        return `<${lvl} style="text-align:${esc(p.align || 'left')};margin:6px 0;" contenteditable="true" data-bind="text" data-id="${blk.id}">${esc(p.text || 'Heading')}</${lvl}>`;
      }
      case 'paragraph':
        return `<div style="text-align:${esc(p.align || 'left')};min-height:28px;">${p.html || '<p>Edit rich text in the TinyMCE panel on the left...</p>'}</div>`;
      case 'image':
        return p.src
          ? `<figure style="margin:0;text-align:center;"><img src="${esc(p.src)}" alt="${esc(p.alt || '')}" style="max-width:100%;border-radius:8px;">${p.caption ? `<figcaption style="font-size:12px;color:#64748b;margin-top:6px;">${esc(p.caption)}</figcaption>` : ''}</figure>`
          : `<div style="padding:28px;border:2px dashed #cbd5e1;border-radius:8px;text-align:center;color:#64748b;">🖼️ Select Image from Media Library in left panel</div>`;
      case 'button': {
        const cls = p.style === 'outline' ? 'cv-btn-outline' : (p.style === 'dark' ? 'cv-btn-dark' : '');
        return `<div style="text-align:${esc(p.align || 'left')};padding:6px 0;"><span class="cv-btn-fake ${cls}" contenteditable="true" data-bind="text" data-id="${blk.id}">${esc(p.text || 'Button')}</span></div>`;
      }
      case 'columns': {
        const n = Math.max(2, Math.min(4, parseInt(p.columns || 2, 10)));
        const cols = Array.isArray(blk.children) ? blk.children : [];
        let gridCols = `repeat(${n}, minmax(0, 1fr))`;
        if (p.layout === '70-30') gridCols = 'minmax(0, 2.3fr) minmax(0, 1fr)';
        if (p.layout === '30-70') gridCols = 'minmax(0, 1fr) minmax(0, 2.3fr)';
        let htmlOut = `<div class="cv-cols" style="grid-template-columns:${gridCols};">`;
        for (let i = 0; i < n; i++) {
          const list = cols[i] || [];
          htmlOut += `<div class="cv-col-slot" data-col-parent="${blk.id}" data-col-idx="${i}">`;
          htmlOut += list.length === 0 ? `<div class="cv-col-placeholder">+ Drop widget in Col ${i + 1}</div>` : list.map(cb => renderCanvasBlock(cb)).join('');
          htmlOut += `</div>`;
        }
        htmlOut += `</div>`;
        return htmlOut;
      }
      case 'cards': {
        const items = Array.isArray(p.items) ? p.items : [];
        return `<div>${p.heading ? `<h3 style="text-align:center;margin:0 0 12px;">${esc(p.heading)}</h3>` : ''}<div class="cv-cards">${items.map((it, idx) => `<div class="cv-card"><div style="font-size:11px;font-weight:700;color:#2563eb;text-transform:uppercase;letter-spacing:0.06em;margin-bottom:4px;">${esc(it.num || ('0' + (idx + 1)))} &bull; ${esc(it.icon || 'feature')}</div><strong>${esc(it.title || '')}</strong><div style="margin:6px 0 0;font-size:13px;color:#64748b;">${it.desc || ''}</div></div>`).join('')}</div></div>`;
      }
      case 'quote':
        return `<blockquote class="cv-quote"><div>${p.text || ''}</div><cite style="font-size:13px;color:#64748b;">— ${esc(p.author || '')}</cite></blockquote>`;
      case 'divider':
        return p.line ? `<hr style="margin:${parseInt(p.height || 24, 10)}px 0;border:none;border-top:1px solid #cbd5e1;">` : `<div style="height:${parseInt(p.height || 24, 10)}px;"></div>`;
      case 'spacer':
        return `<div style="height:${parseInt(p.height || 40, 10)}px;background:repeating-linear-gradient(45deg,#f8fafc,#f8fafc 6px,#f1f5f9 6px,#f1f5f9 12px);border-radius:4px;display:flex;align-items:center;justify-content:center;font-size:11px;color:#94a3b8;">Spacer (${parseInt(p.height || 40, 10)}px)</div>`;
      case 'icon_box':
        return `<div style="padding:20px;border:1px solid #e2e8f0;border-radius:6px;text-align:${esc(p.align || 'center')};"><div style="font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.08em;color:#2563eb;margin-bottom:6px;">${esc(p.icon || 'layers')}</div><strong style="font-size:16px;">${esc(p.title || '')}</strong><div style="margin:6px 0 0;font-size:13px;color:#64748b;">${p.description || ''}</div></div>`;
      case 'accordion': {
        const items = Array.isArray(p.items) ? p.items : [];
        return `<div>${p.heading ? `<h3 style="margin:0 0 10px;">${esc(p.heading)}</h3>` : ''}${items.map(it => `<div style="border:1px solid #e2e8f0;border-radius:6px;padding:10px 14px;margin-bottom:6px;background:#f8fafc;"><strong>+ ${esc(it.title || '')}</strong><div style="font-size:12.5px;color:#64748b;margin-top:4px;">${it.content || ''}</div></div>`).join('')}</div>`;
      }
      case 'counter':
        return `<div style="padding:20px;border:1px solid #e2e8f0;border-radius:6px;text-align:${esc(p.align || 'center')};background:#f8fafc;"><div style="font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:0.08em;color:#64748b;">${esc(p.icon || 'metric')}</div><div style="font-size:32px;font-weight:800;color:#2563eb;">${esc(p.number || '100')}${esc(p.suffix || '')}</div><div style="font-size:13px;font-weight:600;">${esc(p.title || '')}</div></div>`;
      case 'progress':
        return `<div style="padding:8px 0;"><div style="display:flex;justify-content:space-between;font-size:13px;font-weight:600;margin-bottom:5px;"><span>${esc(p.title || '')}</span><span>${esc(p.percent || 85)}%</span></div><div style="height:10px;border-radius:999px;background:#e2e8f0;overflow:hidden;"><div style="height:100%;width:${parseInt(p.percent || 85, 10)}%;background:${esc(p.barColor || '#92003B')};"></div></div></div>`;
      case 'maps':
        return `<div style="padding:24px;background:#f1f5f9;border:1px solid #cbd5e1;border-radius:6px;text-align:center;color:#0f172a;">Google Maps Embed: <strong>${esc(p.address || 'New York')}</strong> (${parseInt(p.height || 320, 10)}px)</div>`;
      case 'schedule':
        return `<div style="padding:18px;border:1px solid #e2e8f0;border-radius:6px;background:#f8fafc;"><strong>Schedule Timetable: ${esc(p.heading || 'Event Schedule')}</strong> (${(p.days || []).length} days)</div>`;
      case 'pricing':
        return `<div style="padding:18px;border:1px solid #e2e8f0;border-radius:6px;background:#f8fafc;"><strong>Pricing Table: ${esc(p.heading || 'Pricing')}</strong> (${(p.plans || []).length} plans)</div>`;
      case 'team':
        return `<div style="padding:18px;border:1px solid #e2e8f0;border-radius:6px;background:#f8fafc;"><strong>Leadership / Team Grid: ${esc(p.heading || 'Team')}</strong> (${(p.members || []).length} members)</div>`;
      case 'logos':
        return `<div style="padding:14px;border:1px solid #e2e8f0;border-radius:6px;background:#f8fafc;text-align:center;"><strong>${esc(p.title || 'Partners')}</strong><div style="font-size:12px;color:#64748b;margin-top:4px;">${(p.items || []).map(esc).join(' • ')}</div></div>`;
      case 'video':
        return `<div style="padding:18px;background:#0f172a;color:#fff;border-radius:6px;text-align:center;">Video Embed: ${esc(p.url || '')}</div>`;
      case 'posts_feed':
        return `<div style="padding:18px;border:1px dashed #94a3b8;border-radius:6px;background:#f8fafc;"><strong>Posts &amp; Magazine Grid</strong> (${esc(p.heading || 'Latest Posts')} &bull; limit ${esc(p.limit || 3)})</div>`;
      case 'sidebar_menu':
        return `<div style="padding:16px;border:1px solid #cbd5e1;border-radius:8px;background:#f8fafc;"><strong>🧭 Sidebar Menu: ${esc(p.title || 'Navigation')}</strong></div>`;
      case 'ad_banner':
        return p.mode === 'image' && p.imageUrl
          ? `<div style="text-align:center;"><img src="${esc(p.imageUrl)}" style="max-width:100%;border-radius:8px;"></div>`
          : `<div style="padding:20px;border-radius:8px;background:${esc(p.bgColor || '#1e293b')};color:${esc(p.textColor || '#ffffff')};text-align:center;"><strong>${esc(p.headline || 'Ad Banner')}</strong></div>`;
      case 'contact_form':
        return `<div style="padding:18px;border:1px solid #e2e8f0;border-radius:8px;background:#f8fafc;"><strong>✉️ ${esc(p.heading || 'Contact Form')}</strong></div>`;
      case 'html':
        return `<div style="padding:12px;background:#1e293b;color:#e2e8f0;border-radius:6px;font-family:monospace;font-size:12px;">${esc(p.html || '')}</div>`;
      default:
        return `<div>Widget: ${esc(blk.type)}</div>`;
    }
  }

  function bindCanvasEvents(canvas) {
    canvas.querySelectorAll('.gp-cblock').forEach(el => {
      el.addEventListener('click', e => {
        e.stopPropagation();
        state.selectedId = el.dataset.blockId;
        state.panelMode = 'inspector';
        renderAll();
      });

      el.addEventListener('dragstart', e => {
        e.stopPropagation();
        state.dragPayload = { source: 'canvas', id: el.dataset.blockId };
        e.dataTransfer.effectAllowed = 'move';
        e.dataTransfer.setData('text/plain', el.dataset.blockId);
      });

      el.addEventListener('dragover', e => {
        e.preventDefault();
        e.stopPropagation();
        const rect = el.getBoundingClientRect();
        const topHalf = (e.clientY - rect.top) < rect.height / 2;
        el.classList.toggle('drag-over-top', topHalf);
        el.classList.toggle('drag-over-bottom', !topHalf);
      });

      el.addEventListener('dragleave', () => el.classList.remove('drag-over-top', 'drag-over-bottom'));

      el.addEventListener('drop', e => {
        e.preventDefault();
        e.stopPropagation();
        const rect = el.getBoundingClientRect();
        const before = (e.clientY - rect.top) < rect.height / 2;
        el.classList.remove('drag-over-top', 'drag-over-bottom');
        handleDropOnBlock(el.dataset.blockId, before);
      });
    });

    canvas.querySelectorAll('.cv-col-slot').forEach(slot => {
      slot.addEventListener('dragover', e => { e.preventDefault(); e.stopPropagation(); slot.classList.add('dragover'); });
      slot.addEventListener('dragleave', () => slot.classList.remove('dragover'));
      slot.addEventListener('drop', e => {
        e.preventDefault();
        e.stopPropagation();
        slot.classList.remove('dragover');
        handleDropInColumn(slot.dataset.colParent, parseInt(slot.dataset.colIdx, 10));
      });
    });

    const tail = document.getElementById('bTailDrop');
    const empty = document.getElementById('bEmptyDrop');
    [tail, empty].filter(Boolean).forEach(zone => {
      zone.addEventListener('dragover', e => { e.preventDefault(); zone.classList.add('dragover'); });
      zone.addEventListener('dragleave', () => zone.classList.remove('dragover'));
      zone.addEventListener('drop', e => {
        e.preventDefault();
        zone.classList.remove('dragover');
        if (!state.dragPayload) return;
        let blk = state.dragPayload.source === 'palette' ? defaultBlock(state.dragPayload.type) : removeBlockById(state.dragPayload.id);
        state.dragPayload = null;
        if (blk) {
          state.blocks.push(blk);
          pushHistory();
          state.selectedId = blk.id;
          state.panelMode = 'inspector';
          renderAll();
        }
      });
    });

    canvas.querySelectorAll('[contenteditable][data-bind]').forEach(ed => {
      ed.addEventListener('input', () => {
        const blk = findBlock(ed.dataset.id);
        if (blk) {
          blk.props[ed.dataset.bind] = ed.textContent;
          const inp = document.querySelector(`[data-insp-prop="${ed.dataset.bind}"]`);
          if (inp) inp.value = blk.props[ed.dataset.bind];
        }
      });
    });

    canvas.querySelectorAll('[contenteditable][data-bind-html]').forEach(ed => {
      ed.addEventListener('input', () => {
        const blk = findBlock(ed.dataset.id);
        if (blk) blk.props[ed.dataset.bindHtml] = ed.innerHTML;
      });
    });
  }

  function handleDropOnBlock(targetId, before) {
    const payload = state.dragPayload;
    state.dragPayload = null;
    if (!payload || (payload.source === 'canvas' && payload.id === targetId)) return;
    let moving = null;
    if (payload.source === 'palette') {
      moving = defaultBlock(payload.type);
    } else if (payload.source === 'canvas') {
      const srcBlk = findBlock(payload.id);
      if (srcBlk && containsID(srcBlk, targetId)) return;
      moving = removeBlockById(payload.id);
    }
    if (!moving) return;

    const targetLoc = findLoc(state.blocks, targetId);
    if (!targetLoc) state.blocks.push(moving);
    else targetLoc.list.splice(before ? targetLoc.index : targetLoc.index + 1, 0, moving);
    pushHistory();
    state.selectedId = moving.id;
    state.panelMode = 'inspector';
    renderAll();
  }

  function handleDropInColumn(parentId, colIdx) {
    const payload = state.dragPayload;
    state.dragPayload = null;
    if (!payload) return;
    const parent = findBlock(parentId);
    if (!parent) return;
    let moving = null;
    if (payload.source === 'palette') {
      if (payload.type === 'columns') return;
      moving = defaultBlock(payload.type);
    } else if (payload.source === 'canvas') {
      if (payload.id === parentId) return;
      const srcBlk = findBlock(payload.id);
      if (srcBlk && containsID(srcBlk, parentId)) return;
      moving = removeBlockById(payload.id);
    }
    if (!moving) return;
    parent.children = parent.children || [[], []];
    while (parent.children.length <= colIdx) parent.children.push([]);
    parent.children[colIdx].push(moving);
    pushHistory();
    state.selectedId = moving.id;
    state.panelMode = 'inspector';
    renderAll();
  }

  function containsID(blk, targetId) {
    if (blk.id === targetId) return true;
    return Array.isArray(blk.children) && blk.children.some(col => col.some(c => containsID(c, targetId)));
  }

  function renderInspectorPanel(body, blk) {
    const t = state.styleTab;
    const header = `
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;">
        <strong style="font-size:12.5px;text-transform:uppercase;color:#92003B;">Edit ${esc(blk.type)}</strong>
        <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GPBuilder.showWidgets()">+ Widgets</button>
      </div>
      <div class="el-tabs">
        <button class="${t === 'content' ? 'active' : ''}" onclick="GPBuilder.setStyleTab('content')">✏️ Content</button>
        <button class="${t === 'style' ? 'active' : ''}" onclick="GPBuilder.setStyleTab('style')">🎨 Style</button>
        <button class="${t === 'advanced' ? 'active' : ''}" onclick="GPBuilder.setStyleTab('advanced')">⚙️ Advanced</button>
      </div>
    `;

    if (t === 'style') {
      const st = blk.styles || {};
      body.innerHTML = header + `
        <div class="gp-grid-2">
          <div class="gp-field"><label>Background</label><input type="color" style="width:100%;height:34px;" value="${esc(st.bgColor || '#ffffff')}" oninput="GPBuilder.setStyle('bgColor', this.value)"></div>
          <div class="gp-field"><label>Text Color</label><input type="color" style="width:100%;height:34px;" value="${esc(st.textColor || '#1e293b')}" oninput="GPBuilder.setStyle('textColor', this.value)"></div>
        </div>
        <div class="gp-grid-2">
          <div class="gp-field"><label>Font Size (px)</label><input class="gp-input" type="number" placeholder="16" value="${esc(st.fontSize || '')}" oninput="GPBuilder.setStyle('fontSize', this.value)"></div>
          <div class="gp-field"><label>Font Weight</label>
            <select class="gp-select" onchange="GPBuilder.setStyle('fontWeight', this.value)">
              <option value="">Default</option>
              ${['400', '600', '700', '800'].map(w => `<option value="${w}" ${st.fontWeight === w ? 'selected' : ''}>${w}</option>`).join('')}
            </select>
          </div>
        </div>
        <div class="gp-grid-2">
          <div class="gp-field"><label>Border Radius (px)</label><input class="gp-input" type="number" placeholder="8" value="${esc(st.borderRadius || '')}" oninput="GPBuilder.setStyle('borderRadius', this.value)"></div>
          <div class="gp-field"><label>Border Width (px)</label><input class="gp-input" type="number" placeholder="0" value="${esc(st.borderWidth || '')}" oninput="GPBuilder.setStyle('borderWidth', this.value)"></div>
        </div>
        <div class="gp-grid-2">
          <div class="gp-field"><label>Border Color</label><input type="color" style="width:100%;height:34px;" value="${esc(st.borderColor || '#cbd5e1')}" oninput="GPBuilder.setStyle('borderColor', this.value)"></div>
          <div class="gp-field"><label>Box Shadow</label>
            <select class="gp-select" onchange="GPBuilder.setStyle('boxShadow', this.value)">
              ${['', 'soft', 'medium', 'strong'].map(s => `<option value="${s}" ${st.boxShadow === s ? 'selected' : ''}>${s || 'None'}</option>`).join('')}
            </select>
          </div>
        </div>
        <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GPBuilder.clearStyles()">Reset Styles</button>
      `;
      return;
    }

    if (t === 'advanced') {
      const st = blk.styles || {};
      const boxRow = (prefix, label) => `
        <div class="gp-field"><label>${label} (px)</label>
          <div class="el-box-4">
            ${['Top', 'Right', 'Bottom', 'Left'].map(s => `
              <div><input type="number" value="${esc(st[prefix + s] || '')}" placeholder="0" oninput="GPBuilder.setStyle('${prefix + s}', this.value)"><span>${s}</span></div>
            `).join('')}
          </div>
        </div>`;

      body.innerHTML = header +
        boxRow('margin', 'Margin') +
        boxRow('padding', 'Padding') + `
        <div class="gp-field"><label>CSS ID</label><input class="gp-input" value="${esc(st.cssId || '')}" oninput="GPBuilder.setStyle('cssId', this.value)" placeholder="section-about"></div>
        <div class="gp-field"><label>CSS Classes</label><input class="gp-input" value="${esc(st.cssClass || '')}" oninput="GPBuilder.setStyle('cssClass', this.value)" placeholder="my-custom-class"></div>
        <div class="gp-field"><label>Entrance Animation</label>
          <select class="gp-select" onchange="GPBuilder.setStyle('animation', this.value)">
            <option value="" ${!st.animation ? 'selected' : ''}>None</option>
            <option value="fade" ${st.animation === 'fade' ? 'selected' : ''}>Fade In</option>
            <option value="slide" ${st.animation === 'slide' ? 'selected' : ''}>Slide Up</option>
            <option value="zoom" ${st.animation === 'zoom' ? 'selected' : ''}>Zoom In</option>
          </select>
        </div>
        <div class="gp-panel-head" style="margin-top:12px;">Responsive Visibility</div>
        <div class="gp-field"><label><input type="checkbox" ${st.hideDesktop === '1' ? 'checked' : ''} onchange="GPBuilder.setStyle('hideDesktop', this.checked ? '1' : '')"> Hide On Desktop</label></div>
        <div class="gp-field"><label><input type="checkbox" ${st.hideTablet === '1' ? 'checked' : ''} onchange="GPBuilder.setStyle('hideTablet', this.checked ? '1' : '')"> Hide On Tablet</label></div>
        <div class="gp-field"><label><input type="checkbox" ${st.hideMobile === '1' ? 'checked' : ''} onchange="GPBuilder.setStyle('hideMobile', this.checked ? '1' : '')"> Hide On Mobile</label></div>
      `;
      return;
    }

    // Content Tab
    const p = blk.props || {};
    const textField = (prop, label) => `<div class="gp-field"><label>${label}</label><input class="gp-input" data-insp-prop="${prop}" value="${esc(p[prop] || '')}" oninput="GPBuilder.setProp('${prop}', this.value)"></div>`;
    const colorField = (prop, label, def) => `<div class="gp-field"><label>${label}</label><input type="color" style="width:100%;height:34px;" value="${esc(p[prop] || def)}" oninput="GPBuilder.setProp('${prop}', this.value)"></div>`;
    const alignField = () => `<div class="gp-field"><label>Alignment</label><select class="gp-select" onchange="GPBuilder.setProp('align', this.value)">${['left', 'center', 'right'].map(a => `<option value="${a}" ${p.align === a ? 'selected' : ''}>${a}</option>`).join('')}</select></div>`;

    let fields = '';
    let tinyMounts = [];
    switch (blk.type) {
      case 'hero':
        fields = textField('badge', 'Badge') + textField('title', 'Title') +
          `<div class="gp-field"><label>Subtitle (TinyMCE Rich Editor)</label><textarea id="tmceHeroSub"></textarea></div>` +
          `<div class="gp-field"><label>Side Split Image (optional)</label><div style="display:flex;gap:6px;"><input class="gp-input" id="blkHeroImg" value="${esc(p.sideImage || '')}" oninput="GPBuilder.setProp('sideImage', this.value)" placeholder="/static/img/demos/..."><button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.openMediaModal(u => { GPBuilder.setProp('sideImage', u); document.getElementById('blkHeroImg').value = u; })">Pick</button></div></div>` +
          textField('buttonText', 'Primary Button') + textField('buttonUrl', 'Primary URL') +
          textField('secText', 'Secondary Button') + textField('secUrl', 'Secondary URL') + alignField() +
          `<div class="gp-grid-2">${colorField('bgColor', 'Hero Bg', '#0f172a')}${colorField('textColor', 'Hero Text', '#ffffff')}</div>`;
        tinyMounts.push(['#tmceHeroSub', p.subtitle || '', v => setProp('subtitle', v), 170]);
        break;
      case 'heading':
        fields = textField('text', 'Heading Text') + `<div class="gp-field"><label>HTML Tag</label><select class="gp-select" onchange="GPBuilder.setProp('level', this.value)">${['h1', 'h2', 'h3', 'h4'].map(h => `<option value="${h}" ${p.level === h ? 'selected' : ''}>${h.toUpperCase()}</option>`).join('')}</select></div>` + alignField();
        break;
      case 'paragraph':
        fields = `<div class="gp-field"><label>Rich Content (TinyMCE)</label><textarea id="tmcePara"></textarea></div>` + alignField();
        tinyMounts.push(['#tmcePara', p.html || '', v => setProp('html', v), 260]);
        break;
      case 'image':
        fields = `<div class="gp-field"><label>Choose Image</label><div style="display:flex;gap:6px;"><input class="gp-input" id="blkImgSrc" value="${esc(p.src || '')}" oninput="GPBuilder.setProp('src', this.value)"><button type="button" class="gp-btn gp-btn-primary gp-btn-sm" onclick="GP.openMediaModal(u => { GPBuilder.setProp('src', u); document.getElementById('blkImgSrc').value = u; })">Library</button></div></div>` + textField('alt', 'Alt Text') + textField('caption', 'Caption');
        break;
      case 'button':
        fields = textField('text', 'Button Text') + textField('url', 'Link URL') + `<div class="gp-field"><label>Type</label><select class="gp-select" onchange="GPBuilder.setProp('style', this.value)">${['primary', 'dark', 'outline'].map(s => `<option value="${s}" ${p.style === s ? 'selected' : ''}>${s}</option>`).join('')}</select></div>` + alignField();
        break;
      case 'columns':
        fields = `<div class="gp-field"><label>Structure</label><select class="gp-select" onchange="GPBuilder.setColLayout(this.value)"><option value="50-50" ${p.layout === '50-50' ? 'selected' : ''}>2 Columns (50/50)</option><option value="70-30" ${p.layout === '70-30' ? 'selected' : ''}>2 Columns (70/30)</option><option value="30-70" ${p.layout === '30-70' ? 'selected' : ''}>2 Columns (30/70)</option><option value="33-33-33" ${(p.columns == 3) ? 'selected' : ''}>3 Columns</option><option value="25-25-25-25" ${(p.columns == 4) ? 'selected' : ''}>4 Columns</option></select></div>`;
        break;
      case 'cards': {
        const items = Array.isArray(p.items) ? p.items : [];
        const sIdx = Math.min(state.selectedSubIdx || 0, Math.max(0, items.length - 1));
        const cur = items[sIdx] || { icon: '★', title: '', desc: '' };
        fields = textField('heading', 'Section Heading') + `
          <div class="gp-field">
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:6px;">
              <label style="margin:0;">Select Card</label>
              <button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GPBuilder.addSubItem('cards')">+ Add Card</button>
            </div>
            <select class="gp-select" onchange="GPBuilder.selectSubItem(parseInt(this.value,10))">
              ${items.map((it, i) => `<option value="${i}" ${i === sIdx ? 'selected' : ''}>Card ${i + 1}: ${esc(it.title || 'Untitled')}</option>`).join('')}
            </select>
          </div>
          ${items.length ? `
            <div class="gp-grid-2">
              <div class="gp-field"><label>Icon</label><input class="gp-input" value="${esc(cur.icon || '')}" oninput="GPBuilder.setSubProp('items', ${sIdx}, 'icon', this.value)"></div>
              <div class="gp-field"><label>Card Title</label><input class="gp-input" value="${esc(cur.title || '')}" oninput="GPBuilder.setSubProp('items', ${sIdx}, 'title', this.value)"></div>
            </div>
            <div class="gp-field"><label>Card Description (TinyMCE)</label><textarea id="tmceCardDesc"></textarea></div>
            <button type="button" class="gp-btn gp-btn-danger gp-btn-sm" onclick="GPBuilder.delSubItem('items', ${sIdx})">Delete Card</button>
          ` : ''}`;
        if (items.length) tinyMounts.push(['#tmceCardDesc', cur.desc || '', v => setSubProp('items', sIdx, 'desc', v), 170]);
        break;
      }
      case 'quote':
        fields = `<div class="gp-field"><label>Testimonial / Quote (TinyMCE)</label><textarea id="tmceQuote"></textarea></div>` + textField('author', 'Author / Role');
        tinyMounts.push(['#tmceQuote', p.text || '', v => setProp('text', v), 180]);
        break;
      case 'divider':
        fields = `<div class="gp-field"><label>Spacing (px)</label><input class="gp-input" type="number" value="${esc(p.height || 24)}" oninput="GPBuilder.setProp('height', parseInt(this.value||24,10))"></div><div class="gp-field"><label><input type="checkbox" ${p.line !== false ? 'checked' : ''} onchange="GPBuilder.setProp('line', this.checked)"> Show Line</label></div>`;
        break;
      case 'spacer':
        fields = `<div class="gp-field"><label>Spacer Height (px)</label><input class="gp-input" type="number" min="4" max="400" value="${esc(p.height || 48)}" oninput="GPBuilder.setProp('height', parseInt(this.value||48,10))"></div>`;
        break;
      case 'icon_box':
        fields = textField('icon', 'Icon / Emoji') + textField('title', 'Title') +
          `<div class="gp-field"><label>Description (TinyMCE)</label><textarea id="tmceIconDesc"></textarea></div>` + alignField();
        tinyMounts.push(['#tmceIconDesc', p.description || '', v => setProp('description', v), 170]);
        break;
      case 'accordion': {
        const items = Array.isArray(p.items) ? p.items : [];
        const sIdx = Math.min(state.selectedSubIdx || 0, Math.max(0, items.length - 1));
        const cur = items[sIdx] || { title: '', content: '' };
        fields = textField('heading', 'FAQ Heading') + `
          <div class="gp-field">
            <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:6px;">
              <label style="margin:0;">Select FAQ Item</label>
              <button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GPBuilder.addSubItem('accordion')">+ Add FAQ</button>
            </div>
            <select class="gp-select" onchange="GPBuilder.selectSubItem(parseInt(this.value,10))">
              ${items.map((it, i) => `<option value="${i}" ${i === sIdx ? 'selected' : ''}>Item ${i + 1}: ${esc(it.title || 'Question')}</option>`).join('')}
            </select>
          </div>
          ${items.length ? `
            <div class="gp-field"><label>Question</label><input class="gp-input" value="${esc(cur.title || '')}" oninput="GPBuilder.setSubProp('items', ${sIdx}, 'title', this.value)"></div>
            <div class="gp-field"><label>Answer (TinyMCE)</label><textarea id="tmceAccContent"></textarea></div>
            <button type="button" class="gp-btn gp-btn-danger gp-btn-sm" onclick="GPBuilder.delSubItem('items', ${sIdx})">Delete FAQ Item</button>
          ` : ''}`;
        if (items.length) tinyMounts.push(['#tmceAccContent', cur.content || '', v => setSubProp('items', sIdx, 'content', v), 180]);
        break;
      }
      case 'counter':
        fields = textField('icon', 'Icon') + `<div class="gp-grid-2">${textField('number', 'Number')}${textField('suffix', 'Suffix (+, %)')}</div>` + textField('title', 'Title') + alignField();
        break;
      case 'progress':
        fields = textField('title', 'Title') + `<div class="gp-field"><label>Percentage (0-100)</label><input class="gp-input" type="number" min="0" max="100" value="${esc(p.percent || 85)}" oninput="GPBuilder.setProp('percent', parseInt(this.value||85,10))"></div>` + colorField('barColor', 'Bar Color', '#92003B');
        break;
      case 'maps':
        fields = textField('address', 'Location / Address') + `<div class="gp-field"><label>Height (px)</label><input class="gp-input" type="number" min="150" max="700" value="${esc(p.height || 320)}" oninput="GPBuilder.setProp('height', parseInt(this.value||320,10))"></div>`;
        break;
      case 'pricing':
        fields = textField('heading', 'Heading') + textField('subheading', 'Subheading') +
          `<div class="gp-field"><label>Plans JSON</label><textarea class="gp-textarea" rows="8" oninput="GPBuilder.setJSONProp('plans', this.value)">${esc(JSON.stringify(p.plans || [], null, 2))}</textarea></div>`;
        break;
      case 'team':
        fields = textField('heading', 'Heading') + textField('subheading', 'Subheading') +
          `<div class="gp-field"><label>Members JSON</label><textarea class="gp-textarea" rows="8" oninput="GPBuilder.setJSONProp('members', this.value)">${esc(JSON.stringify(p.members || [], null, 2))}</textarea></div>`;
        break;
      case 'logos':
        fields = textField('title', 'Title') +
          `<div class="gp-field"><label>Partner Names (comma-separated)</label><input class="gp-input" value="${esc((p.items || []).join(', '))}" oninput="GPBuilder.setProp('items', this.value.split(',').map(s=>s.trim()).filter(Boolean))"></div>`;
        break;
      case 'video':
        fields = textField('url', 'YouTube / Vimeo URL');
        break;
      case 'posts_feed':
        fields = textField('heading', 'Feed Title') + `<div class="gp-field"><label>Posts Limit</label><input class="gp-input" type="number" min="1" max="12" value="${esc(p.limit || 3)}" oninput="GPBuilder.setProp('limit', parseInt(this.value||3,10))"></div>`;
        break;
      case 'sidebar_menu':
        fields = textField('title', 'Menu Title') + `<div class="gp-field"><label>Menu Source</label><select class="gp-select" onchange="GPBuilder.setProp('menu_location', this.value)">${['sidebar', 'header', 'footer'].map(m => `<option value="${m}" ${(p.menu_location || 'sidebar') === m ? 'selected' : ''}>${m}</option>`).join('')}</select></div>`;
        break;
      case 'ad_banner':
        fields = `<div class="gp-field"><label>Ad Mode</label><select class="gp-select" onchange="GPBuilder.setProp('mode', this.value); GPBuilder.refreshPanel();"><option value="promo" ${(p.mode || 'promo') === 'promo' ? 'selected' : ''}>Promo Card</option><option value="image" ${p.mode === 'image' ? 'selected' : ''}>Image Banner</option><option value="code" ${p.mode === 'code' ? 'selected' : ''}>AdSense / HTML</option></select></div>` + textField('badgeText', 'Badge') +
          ((p.mode || 'promo') === 'image' ? `<div class="gp-field"><label>Banner Image</label><div style="display:flex;gap:6px;"><input class="gp-input" id="blkAdImg" value="${esc(p.imageUrl || '')}" oninput="GPBuilder.setProp('imageUrl', this.value)"><button type="button" class="gp-btn gp-btn-primary gp-btn-sm" onclick="GP.openMediaModal(u => { GPBuilder.setProp('imageUrl', u); document.getElementById('blkAdImg').value = u; })">Pick</button></div></div>${textField('linkUrl', 'Link URL')}` :
          (p.mode === 'code' ? `<div class="gp-field"><label>Ad Code</label><textarea class="gp-textarea" rows="4" oninput="GPBuilder.setProp('adCode', this.value)">${esc(p.adCode || '')}</textarea></div>` :
          `${textField('headline', 'Headline')}<div class="gp-field"><label>Description (TinyMCE)</label><textarea id="tmceAdDesc"></textarea></div>${textField('buttonText', 'Button')}${textField('linkUrl', 'URL')}<div class="gp-grid-2">${colorField('bgColor', 'Bg', '#1e293b')}${colorField('textColor', 'Text', '#ffffff')}</div>`));
        if ((p.mode || 'promo') === 'promo') tinyMounts.push(['#tmceAdDesc', p.description || '', v => setProp('description', v), 150]);
        break;
      case 'contact_form':
        fields = textField('heading', 'Heading') + `<div class="gp-field"><label>Subheading (TinyMCE)</label><textarea id="tmceContactSub"></textarea></div>` + textField('buttonText', 'Button Text');
        tinyMounts.push(['#tmceContactSub', p.subheading || '', v => setProp('subheading', v), 150]);
        break;
      case 'html':
        fields = `<div class="gp-field"><label>Visual &amp; HTML Code (TinyMCE)</label><textarea id="tmceCustomHtml"></textarea></div>`;
        tinyMounts.push(['#tmceCustomHtml', p.html || '', v => setProp('html', v), 260]);
        break;
    }
    body.innerHTML = header + fields;
    tinyMounts.forEach(([sel, val, cb, h]) => mountTinyMCE(sel, val, cb, h));
  }

  function renderDocPanel(body) {
    const d = state.doc;
    body.innerHTML = `
      <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:10px;">
        <strong style="font-size:12.5px;text-transform:uppercase;color:#92003B;">Page &amp; SEO Settings</strong>
        <button class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GPBuilder.showWidgets()">+ Widgets</button>
      </div>
      <div class="gp-field"><label>URL Slug</label><input class="gp-input" value="${esc(d.slug || '')}" oninput="GPBuilder.setDoc('slug', this.value); GPBuilder.updateSEOCheck();"></div>
      ${d.type === 'page' ? `
        <div class="gp-field"><label style="display:flex;align-items:center;gap:8px;cursor:pointer;"><input type="checkbox" ${d.is_homepage ? 'checked' : ''} onchange="GPBuilder.setDoc('is_homepage', this.checked)"> Set as Site Homepage</label></div>` : `
        <div class="gp-field"><label>Category</label><select class="gp-select" onchange="GPBuilder.setDoc('category_id', parseInt(this.value, 10))">${state.categories.map(c => `<option value="${c.id}" ${d.category_id === c.id ? 'selected' : ''}>${esc(c.name)}</option>`).join('')}</select></div>
        <div class="gp-field"><label>Featured Image</label><div style="display:flex;gap:6px;"><input class="gp-input" id="docFeatImg" value="${esc(d.featured_image || '')}" oninput="GPBuilder.setDoc('featured_image', this.value)"><button type="button" class="gp-btn gp-btn-secondary gp-btn-sm" onclick="GP.openMediaModal(u => { GPBuilder.setDoc('featured_image', u); document.getElementById('docFeatImg').value = u; })">Pick</button></div></div>`}
      <div class="gp-field"><label>Excerpt (TinyMCE)</label><textarea id="tmceDocExcerpt"></textarea></div>
      <div class="el-cat-title">Alates SEO Pro &amp; SERP Preview</div>
      <div style="border:1px solid #d5dadf;border-radius:6px;padding:10px;background:#fff;margin-bottom:10px;">
        <div id="serpUrl" style="font-size:11px;color:#006621;"></div>
        <div id="serpTitle" style="font-size:13.5px;color:#1a0dab;font-weight:600;margin:2px 0;"></div>
        <div id="serpDesc" style="font-size:12px;color:#4d5156;"></div>
      </div>
      <div class="gp-field"><label>Focus Keyword</label><input class="gp-input" value="${esc(d._focusKw || '')}" oninput="GPBuilder.setDoc('_focusKw', this.value); GPBuilder.updateSEOCheck();" placeholder="e.g. cloud cms"></div>
      <div class="gp-field"><label>SEO Title</label><input class="gp-input" value="${esc(d.seo_title || '')}" oninput="GPBuilder.setDoc('seo_title', this.value); GPBuilder.updateSEOCheck();"></div>
      <div class="gp-field"><label>Meta Description</label><textarea class="gp-textarea" rows="2" oninput="GPBuilder.setDoc('seo_description', this.value); GPBuilder.updateSEOCheck();">${esc(d.seo_description || '')}</textarea></div>
      <div id="seoChecklist" style="font-size:11.5px;display:flex;flex-direction:column;gap:4px;"></div>
    `;
    mountTinyMCE('#tmceDocExcerpt', d.excerpt || '', v => {
      setDoc('excerpt', v.replace(/<[^>]*>/g, '').trim());
      updateSEOCheck();
    }, 150);
    updateSEOCheck();
  }

  function renderNavigator() {
    const body = document.getElementById('elNavigatorBody');
    const renderNode = blk => {
      const active = blk.id === state.selectedId ? 'active' : '';
      let childrenHTML = '';
      if (Array.isArray(blk.children)) {
        blk.children.forEach((col, i) => {
          childrenHTML += `<div class="el-nav-child"><div style="font-size:10.5px;color:#64748b;padding:2px 4px;">Column ${i + 1}</div>${col.map(renderNode).join('')}</div>`;
        });
      }
      return `
        <div>
          <div class="el-nav-node ${active}" onclick="GPBuilder.selectNode('${blk.id}')">
            <span>${esc(blk.type)}</span>
            <span style="font-size:11px;color:#94a3b8;" onclick="event.stopPropagation();GPBuilder.del('${blk.id}')">✕</span>
          </div>
          ${childrenHTML}
        </div>`;
    };
    body.innerHTML = state.blocks.length ? state.blocks.map(renderNode).join('') : '<p style="font-size:12px;color:#64748b;padding:8px;">No elements on page.</p>';
  }

  function openTemplates() {
    const modal = document.getElementById('elTemplatesModal');
    const body = document.getElementById('elTemplatesBody');
    body.innerHTML = `<div class="el-tpl-grid">${TEMPLATES.map((t, idx) => `
      <div class="el-tpl-card">
        <div><strong>${esc(t.name)}</strong><p style="font-size:12px;color:#64748b;margin:6px 0 0;">${esc(t.desc)}</p></div>
        <button class="gp-btn gp-btn-primary gp-btn-sm" onclick="GPBuilder.insertTemplate(${idx})">+ Insert Template</button>
      </div>`).join('')}</div>`;
    modal.hidden = false;
  }

  function closeTemplates() {
    document.getElementById('elTemplatesModal').hidden = true;
  }

  function insertTemplate(idx) {
    const tpl = TEMPLATES[idx];
    if (!tpl) return;
    const newBlocks = tpl.blocks();
    state.blocks.push(...newBlocks);
    pushHistory();
    state.selectedId = newBlocks[0]?.id || null;
    state.panelMode = 'inspector';
    closeTemplates();
    renderAll();
    GP.toast('Template inserted!');
  }

  function addStructure(cols, layout) {
    const blk = defaultBlock('columns');
    blk.props.columns = cols;
    blk.props.layout = layout;
    blk.children = Array.from({ length: cols }, () => []);
    state.blocks.push(blk);
    state.showStructurePicker = false;
    pushHistory();
    state.selectedId = blk.id;
    state.panelMode = 'inspector';
    renderAll();
  }

  function setColLayout(layout) {
    const blk = findBlock(state.selectedId);
    if (!blk) return;
    const cols = layout.split('-').length;
    blk.props.layout = layout;
    blk.props.columns = cols;
    blk.children = blk.children || [];
    while (blk.children.length < cols) blk.children.push([]);
    pushHistory();
    renderAll();
  }

  function setProp(key, val) {
    const blk = findBlock(state.selectedId);
    if (!blk) return;
    blk.props = blk.props || {};
    blk.props[key] = val;
    renderCanvas();
  }

  function setStyle(key, val) {
    const blk = findBlock(state.selectedId);
    if (!blk) return;
    blk.styles = blk.styles || {};
    if (val === '' || val === null) delete blk.styles[key];
    else blk.styles[key] = String(val);
    renderCanvas();
  }

  function clearStyles() {
    const blk = findBlock(state.selectedId);
    if (!blk) return;
    blk.styles = {};
    pushHistory();
    renderAll();
  }

  function setJSONProp(key, raw) {
    try {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed)) setProp(key, parsed);
    } catch (_) {}
  }

  function selectSubItem(idx) {
    state.selectedSubIdx = idx;
    renderPanel();
  }

  function setSubProp(arrKey, idx, key, val) {
    const blk = findBlock(state.selectedId);
    if (!blk) return;
    blk.props[arrKey] = blk.props[arrKey] || [];
    if (!blk.props[arrKey][idx]) return;
    blk.props[arrKey][idx][key] = val;
    renderCanvas();
  }

  function addSubItem(type) {
    const blk = findBlock(state.selectedId);
    if (!blk) return;
    blk.props.items = blk.props.items || [];
    if (type === 'accordion') {
      blk.props.items.push({ title: 'New Question', content: '<p>Answer goes here.</p>' });
    } else {
      blk.props.items.push({ icon: '✨', title: 'New Card', desc: '<p>Card description.</p>' });
    }
    state.selectedSubIdx = blk.props.items.length - 1;
    pushHistory();
    renderAll();
  }

  function delSubItem(arrKey, idx) {
    const blk = findBlock(state.selectedId);
    if (!blk || !Array.isArray(blk.props[arrKey])) return;
    blk.props[arrKey].splice(idx, 1);
    state.selectedSubIdx = 0;
    pushHistory();
    renderAll();
  }

  function setDoc(key, val) {
    state.doc[key] = val;
  }

  function updateSEOCheck() {
    const d = state.doc || {};
    const title = (d.seo_title || document.getElementById('bTitleInput')?.value || d.title || '').trim();
    const desc = (d.seo_description || d.excerpt || '').trim();
    const kw = (d._focusKw || '').trim().toLowerCase();
    const st = document.getElementById('serpTitle');
    const sd = document.getElementById('serpDesc');
    const su = document.getElementById('serpUrl');
    if (st) st.textContent = title || 'Page Title';
    if (sd) sd.textContent = desc || 'Add a compelling meta description to improve search click-through rate.';
    if (su) su.textContent = location.host + (d.is_homepage ? '/' : (d.type === 'post' ? '/post/' + (d.slug || 'post') : '/' + (d.slug || 'page')));
    const checks = [
      { ok: title.length >= 20 && title.length <= 65, msg: `SEO Title (${title.length}/60 chars)` },
      { ok: desc.length >= 50 && desc.length <= 165, msg: `Meta Description (${desc.length}/160 chars)` },
      { ok: state.blocks.length >= 2, msg: `${state.blocks.length} Sayap blocks` }
    ];
    if (kw) {
      checks.push({ ok: title.toLowerCase().includes(kw), msg: `Keyword "${kw}" in title` });
      checks.push({ ok: desc.toLowerCase().includes(kw), msg: `Keyword "${kw}" in meta description` });
    }
    const cl = document.getElementById('seoChecklist');
    if (cl) cl.innerHTML = checks.map(c => `<div style="color:${c.ok ? '#15803d' : '#b45309'};">${c.ok ? '✅' : '⚠️'} ${esc(c.msg)}</div>`).join('');
  }

  function promptLink() {
    const url = window.prompt('Enter URL:', 'https://');
    if (url) document.execCommand('createLink', false, url);
  }

  async function save() {
    const btn = document.getElementById('bSaveBtn');
    btn.disabled = true;
    btn.textContent = 'SAVING...';
    try {
      state.doc.title = document.getElementById('bTitleInput').value.trim() || 'Untitled';
      state.doc.status = document.getElementById('bStatusSelect').value;
      state.doc.blocks = state.blocks;

      const isNew = !state.doc.id;
      const saved = await GP.api(isNew ? '/api/contents' : '/api/contents/' + state.doc.id, {
        method: isNew ? 'POST' : 'PUT',
        body: JSON.stringify(state.doc)
      });
      state.doc = saved;
      state.blocks = saved.blocks || [];

      const preview = document.getElementById('bPreviewLink');
      if (saved.status === 'published') {
        preview.hidden = false;
        preview.href = saved.is_homepage ? '/' : (saved.type === 'post' ? '/post/' + saved.slug : '/' + saved.slug);
      } else {
        preview.hidden = true;
      }
      GP.toast('Published with Alates Sayap!');
      if (typeof state.onSaved === 'function') state.onSaved(saved);
    } catch (err) {
      GP.toast('Error: ' + err.message);
    } finally {
      btn.disabled = false;
      btn.textContent = 'PUBLISH';
    }
  }

  return {
    open, close, setViewport, showWidgets, showDocSettings, toggleNavigator,
    undo, redo, openTemplates, closeTemplates, insertTemplate,
    toggleStructure: () => { state.showStructurePicker = !state.showStructurePicker; renderCanvas(); },
    addStructure, setColLayout,
    setStyleTab: tab => { state.styleTab = tab; renderPanel(); },
    refreshPanel: renderPanel,
    selectNode: id => { state.selectedId = id; state.selectedSubIdx = 0; state.panelMode = 'inspector'; renderAll(); },
    setProp, setStyle, clearStyles, setJSONProp, selectSubItem, setSubProp, addSubItem, delSubItem, setDoc, updateSEOCheck, promptLink, save, mountTinyMCE, destroyTinyMCE,
    move: moveBlock, dup: duplicateBlock,
    del: id => { removeBlockById(id); pushHistory(); if (state.selectedId === id) { state.selectedId = null; state.panelMode = 'widgets'; } renderAll(); }
  };
})();
