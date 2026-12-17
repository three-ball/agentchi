// Pet UI: polls the local API, plays the Mochi animations, shows the session
// panel and toasts, and asks the app to resize the window to fit.
(() => {
  const T = { // frames, ms per frame (docs/design-source/MOCHI-README.md)
    sleep: [4, 400], working: [6, 150], need: [6, 120], done: [8, 100], idle_happy: [4, 500],
    error: [6, 80], error_hold: [2, 600], wake: [4, 100], drag: [2, 150], poke: [3, 100], hover: [2, 300],
  };
  const COLOR = { sleep: '#8A93A6', working: '#5B9DFF', need: '#FFA94D', done: '#43D18B', error: '#FF7A7A', idle: '#8A93A6' };
  const STR = {
    vi: { need: 'Cần bạn', working: 'Đang làm', done: 'Xong', error: 'Lỗi', idle: 'Ngủ', count: (n) => n + ' phiên', none: 'Chưa có phiên nào',
          tNeed: 'Cần bạn xác nhận', tDone: 'Đã hoàn tất', tError: 'Gặp lỗi',
          up: 'Thông', connecting: 'Đang nối', down: 'Ngắt', ssh: 'ĐƯỜNG SSH', tDown: 'Mất kết nối SSH', tUp: 'Đã nối lại SSH', s: 'giây', m: 'phút', h: 'giờ',
          gear: 'Cài đặt', back: 'Xong', settings: 'CÀI ĐẶT', lang: 'Ngôn ngữ', size: 'Cỡ thú cưng', theme: 'Giao diện', sound: 'Âm thanh 8-bit', off: 'Tắt', low: 'Nhỏ', mid: 'Vừa', high: 'Lớn',
          ask: 'CÂU HỎI', other: 'Hoặc gõ câu trả lời…', send: 'Gửi', skip: 'Trả lời ở terminal', multi: 'Chọn nhiều, rồi bấm Gửi',
          hooksMissing: 'Thiếu hook', hooksRun: 'Chạy lại', hooksOn: 'trên', perm: 'XIN QUYỀN', allow: 'Cho phép', deny: 'Từ chối', always: 'Luôn cho phép', mode: 'Chuyển chế độ', dirs: 'Thêm thư mục', last: 'Tin nhắn cuối' },
    en: { need: 'Needs you', working: 'Working', done: 'Done', error: 'Error', idle: 'Idle', count: (n) => n + (n === 1 ? ' session' : ' sessions'), none: 'No sessions yet',
          tNeed: 'Needs your attention', tDone: 'Finished', tError: 'Hit an error',
          up: 'Up', connecting: 'Connecting', down: 'Down', ssh: 'SSH TUNNELS', tDown: 'SSH tunnel is down', tUp: 'SSH tunnel is back', s: 's', m: 'm', h: 'h',
          gear: 'Settings', back: 'Done', settings: 'SETTINGS', lang: 'Language', size: 'Pet size', theme: 'Theme', sound: '8-bit sound', off: 'Off', low: 'Low', mid: 'Mid', high: 'High',
          ask: 'QUESTION', other: 'Or type a reply…', send: 'Send', skip: 'Reply in terminal', multi: 'Pick several, then Send',
          hooksMissing: 'Missing hooks', hooksRun: 'Run again', hooksOn: 'on', perm: 'PERMISSION', allow: 'Allow', deny: 'Deny', always: 'Always allow', mode: 'Switch mode to', dirs: 'Add directory', last: 'Last message' },
  };
  let TXT = STR.en; // switched to the app language (AGENTCHI_LANG / LANG) after the first poll

  const $ = (id) => document.getElementById(id);
  const pet = $('pet'), badge = $('badge'), panel = $('panel'), rows = $('rows'), toast = $('toast');
  let top = null, anim = null, animTimer = null, snap = { top: 'sleep', sessions: [], tunnels: [] }, perms = [];
  let view = 'list', menuSeen = null, scale = 3, theme = 'mochi', sound = 'mid', hover = false, pinned = false, hoverTimer = null, toastTimer = null, seen = null, lastSize = '';

  // ---- 8-bit sounds: square-wave beeps made with Web Audio, no sound files ----
  // Each sound is [frequency Hz, length s, wave] notes played one after another.
  const SFX = {
    need: [[880, 0.09, 'square'], [1320, 0.14, 'square']],
    done: [[523, 0.08, 'square'], [659, 0.08, 'square'], [784, 0.08, 'square'], [1047, 0.18, 'square']],
    error: [[220, 0.14, 'sawtooth'], [165, 0.14, 'sawtooth'], [110, 0.26, 'sawtooth']],
    poke: [[988, 0.05, 'square'], [1319, 0.08, 'square']],
  };
  const GAIN = { low: 0.04, mid: 0.1, high: 0.22 }; // square waves are loud: these are the peak levels
  let actx = null;
  const play = (name, level = sound) => {
    const g = GAIN[level];
    if (!g || !SFX[name]) return;
    try {
      actx = actx || new (window.AudioContext || window.webkitAudioContext)();
      if (actx.state === 'suspended') actx.resume();
      let t = actx.currentTime + 0.02;
      for (const [f, d, type] of SFX[name]) {
        const o = actx.createOscillator(), v = actx.createGain();
        o.type = type; o.frequency.value = f;
        v.gain.setValueAtTime(g, t);
        v.gain.setValueAtTime(g, t + d * 0.7);
        v.gain.linearRampToValueAtTime(0, t + d); // short fade: no click at the end of a note
        o.connect(v).connect(actx.destination);
        o.start(t); o.stop(t + d + 0.01);
        t += d;
      }
    } catch (_) { /* no audio device: stay silent */ }
  };

  // ---- pet animations ----
  let dragging = false, dragMoved = false, pressed = false, resume = null;
  const setAnim = (name) => {
    if (dragging && name !== 'drag') { resume = name; return; } // a state change mid-drag shows once the drag ends
    anim = name; pet.className = 'sp p-' + name;
  };
  const setBadge = (k) => { badge.className = 'bd b-' + k + ' c-' + k; };
  const len = (a) => T[a][0] * T[a][1];
  const run = (list, i = 0) => { // [[anim, ms|null], ...]; null = stay
    const [a, ms] = list[i];
    setAnim(a);
    if (ms != null && i + 1 < list.length) animTimer = setTimeout(() => run(list, i + 1), ms);
  };
  const transition = (prev, next) => {
    clearTimeout(animTimer);
    setBadge(next);
    const list = [];
    if (prev === 'sleep' && next !== 'sleep') list.push(['wake', len('wake')]);
    if (next === 'done') list.push(['done', len('done')], ['idle_happy', 8000], ['sleep', null]);
    else if (next === 'error') list.push(['error', len('error')], ['error_hold', null]);
    else list.push([next, null]);
    run(list);
  };

  // ---- window sizing: the app resizes the window, anchored bottom-right ----
  const fitWindow = () => {
    const s = $('stack');
    const w = Math.ceil(s.offsetWidth) + 32, h = Math.ceil(s.offsetHeight) + 48;
    const key = w + 'x' + h;
    if (key === lastSize) return;
    lastSize = key;
    fetch('/api/window', { method: 'POST', body: JSON.stringify({ W: w, H: h }) })
      .then((r) => r.json()).then(applyFlip).catch(() => { lastSize = ''; });
  };
  // The app decides which way the window grows (it knows where the pet is on the monitor).
  const applyFlip = (f) => {
    if (!f) return;
    const st = $('stack');
    if (st.classList.contains('fx') === !!f.x && st.classList.contains('fy') === !!f.y) return;
    st.classList.toggle('fx', !!f.x);
    st.classList.toggle('fy', !!f.y);
    scheduleShape();
  };

  // ---- click-through: only the pet, panel and toast take mouse input ----
  let shapeTimer = null, lastShape = '';
  const scheduleShape = () => { clearTimeout(shapeTimer); shapeTimer = setTimeout(sendShape, 60); };
  const sendShape = () => {
    const pad = 8; // also covers the gap between pet and panel, so the pointer can cross it
    const rects = [];
    for (const id of ['wrap', 'badge', 'panel', 'perm', 'ask', 'toast']) {
      const e = $(id);
      if (e.hidden) continue;
      const r = e.getBoundingClientRect();
      if (r.width && r.height) rects.push({ X: Math.floor(r.left) - pad, Y: Math.floor(r.top) - pad, W: Math.ceil(r.width) + 2 * pad, H: Math.ceil(r.height) + 2 * pad });
    }
    const key = JSON.stringify(rects);
    if (key === lastShape) return;
    lastShape = key;
    // 503: the window is not on screen yet. Forget this shape and try again shortly.
    fetch('/api/shape', { method: 'POST', body: JSON.stringify({ Rects: rects }) })
      .then((r) => { if (!r.ok && r.status !== 405) throw new Error(r.status); })
      .catch(() => { lastShape = ''; setTimeout(scheduleShape, 500); });
  };
  new ResizeObserver(scheduleShape).observe($('stack'));
  window.addEventListener('resize', scheduleShape);

  // ---- session panel ----
  const ago = (iso) => {
    const sec = Math.max(0, Math.floor((Date.now() - Date.parse(iso)) / 1000));
    if (sec < 60) return sec + ' ' + TXT.s;
    if (sec < 3600) return Math.floor(sec / 60) + ' ' + TXT.m;
    return Math.floor(sec / 3600) + ' ' + TXT.h;
  };
  const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
  // Which agent a session belongs to: a small pixel tag, mint for Claude Code and dark with a light edge for Codex.
  const AGENTS = { claude: ['CC', 'Claude Code'], codex: ['CX', 'Codex'] };
  const agTag = (agent) => { const [t, n] = AGENTS[agent] || AGENTS.claude; const e = el('i', 'ag ag-' + (AGENTS[agent] ? agent : 'claude'), t); e.title = n; return e; };
  const SIZES = [[2, '2x'], [3, '3x'], [4, '4x'], [5, '5x'], [6, '6x']], LANGS = [['vi', 'VI'], ['en', 'EN']];
  const THEMES = [['mochi', 'Mochi'], ['honey', 'Honey'], ['jelly', 'Jelly']];
  const LEVELS = ['off', 'low', 'mid', 'high'];
  const choice = (parent, items, current, onPick) => {
    parent.replaceChildren();
    for (const [v, label] of items) {
      const b = el('button', 'ctl', label);
      b.type = 'button';
      b.setAttribute('aria-pressed', String(v === current));
      b.addEventListener('click', (e) => { e.stopPropagation(); onPick(v); });
      parent.append(b);
    }
  };
  const save = (body) => fetch('/api/settings', { method: 'POST', body: JSON.stringify(body) }).then(poll).catch(() => {});
  let settingsKey = '';
  const renderSettings = () => {
    const key = [snap.lang, scale, theme, sound].join();
    if (key === settingsKey && $('g-lang').childElementCount) return; // keep the buttons while the pointer is on them
    settingsKey = key;
    $('l-lang').textContent = TXT.lang;
    $('l-size').textContent = TXT.size;
    $('l-theme').textContent = TXT.theme;
    $('l-sound').textContent = TXT.sound;
    choice($('g-lang'), LANGS, snap.lang, (v) => save({ Lang: v }));
    choice($('g-size'), SIZES, scale, (v) => save({ Scale: v }));
    choice($('g-theme'), THEMES, theme, (v) => save({ Theme: v }));
    // Picking a level plays a sample at that level. The click is also the user gesture some webviews need before they allow sound.
    choice($('g-sound'), LEVELS.map((l) => [l, TXT[l]]), sound, (v) => { play('done', v); save({ Sound: v }); });
  };
  const expanded = new Set(); // sessions whose last message is open
  let rowsKey = '';
  const skey = (s) => s.host + '/' + s.id;
  const buildRows = () => {
    rows.replaceChildren();
    if (!snap.sessions.length) rows.append(el('div', 'empty', TXT.none));
    for (const s of snap.sessions) {
      const open = !!s.last && expanded.has(skey(s));
      const r = el('div', s.last ? 'rw pk-able' : 'rw');
      const k = s.status === 'idle' ? 'sleep' : s.status;
      const b = el('i', 'bd b-' + k + ' c-' + k);
      const nm = el('span', 'nm');
      nm.append(agTag(s.agent), s.name || s.id.slice(0, 8));
      nm.append(el('small', 'gy', s.host + (s.last ? (open ? '  [-]' : '  [+]') : '')));
      const st = el('span', null, TXT[s.status] || s.status);
      st.style.color = COLOR[s.status] || '#fff';
      const ag = el('small', 'gy', ago(s.since));
      ag.dataset.since = s.since;
      r.append(b, nm, st, ag);
      if (s.last) r.addEventListener('click', () => {
        if (expanded.has(skey(s))) expanded.delete(skey(s)); else expanded.add(skey(s));
        rowsKey = ''; renderPanel(); requestAnimationFrame(fitWindow);
      });
      rows.append(r);
      if (open) {
        const pk = el('div', 'pk');
        pk.append(el('small', 'gy', TXT.last), document.createTextNode(s.last));
        rows.append(pk);
      }
    }
    for (const g of snap.hooks) { // a machine lacks hooks Agentchi needs (Allow/Deny, questions): ask to install again
      const h = el('div', 'hint');
      h.append(el('small', 'gy', TXT.hooksMissing + (g.host === 'local' ? '' : ' ' + TXT.hooksOn + ' ' + g.host) + ': ' + g.missing.join(', ')));
      const c = el('code', null, 'agentchi hooks install' + (g.agent ? ' --agent ' + g.agent : '') + (g.host === 'local' ? '' : ' --ssh ' + g.host));
      h.append(c);
      rows.append(h);
    }
    if (snap.tunnels.length) rows.append(el('div', 'sub', TXT.ssh));
    for (const t of snap.tunnels) { // badge: up = done, connecting = working, down = error
      const k = { up: 'done', connecting: 'working', down: 'error' }[t.state] || 'sleep';
      const r = el('div', 'rw');
      const nm = el('span', 'nm', t.host);
      if (t.lastErr) nm.append(el('small', 'gy', t.lastErr));
      const st = el('span', null, TXT[t.state] || t.state);
      st.style.color = COLOR[k];
      const tag = el('small', 'gy', ago(t.since));
      tag.dataset.since = t.since;
      r.append(el('i', 'bd b-' + k + ' c-' + k), nm, st, tag);
      rows.append(r);
    }
  };
  const renderPanel = () => {
    const st = view === 'settings';
    $('rows').hidden = st;
    $('settings').hidden = !st;
    $('title').textContent = st ? TXT.settings : 'AGENTCHI';
    $('count').textContent = st ? '' : TXT.count(snap.sessions.length);
    $('gear').textContent = st ? TXT.back : TXT.gear;
    if (st) { rowsKey = ''; return renderSettings(); }
    settingsKey = '';
    // Rebuild the rows only when something shown changed, so a click is never lost to a re-render and the
    // peek keeps its scroll position. The "ago" texts are refreshed in place.
    const key = JSON.stringify([snap.lang, snap.sessions.map((s) => [s.host, s.agent, s.id, s.name, s.status, s.since, s.last ? (expanded.has(skey(s)) ? s.last : 1) : 0]),
      snap.tunnels.map((t) => [t.host, t.state, t.lastErr, t.since]), snap.hooks]);
    if (key !== rowsKey) { rowsKey = key; buildRows(); }
    for (const e of rows.querySelectorAll('[data-since]')) e.textContent = ago(e.dataset.since);
  };
  const showPanel = () => {
    const open = hover || pinned;
    if (!open) view = 'list'; // the next time it opens it shows the sessions
    if (open) renderPanel();
    if (panel.hidden === !open) { if (open) fitWindow(); return; }
    panel.hidden = !open;
    requestAnimationFrame(fitWindow);
  };

  // ---- permission card: Allow / Deny (and the options Claude Code suggests) for the hook that is waiting ----
  let permKey = '', soundedPerm = '';
  const perm = $('perm');
  const sugLabel = (s) => ({ addRules: TXT.always, setMode: TXT.mode, addDirectories: TXT.dirs }[s.type] || s.type) + ' ' + s.text;
  const decide = (p, choice) => {
    perms = perms.filter((x) => x.id !== p.id); // optimistic: the next poll confirms
    permKey = '';
    renderPerm();
    fetch('/ui/permissions/decide', { method: 'POST', body: JSON.stringify({ ID: p.id, Choice: choice }) }).then(poll).catch(() => {});
  };
  const renderPerm = () => {
    const p = perms[0];
    renderAsk(p && p.kind === 'question' ? p : null);
    if (p && p.kind === 'question') { perm.hidden = true; permKey = ''; return; }
    if (!p) {
      if (!perm.hidden) { perm.hidden = true; permKey = ''; requestAnimationFrame(fitWindow); }
      return;
    }
    if (p.id !== soundedPerm) { soundedPerm = p.id; play('need'); }
    const key = JSON.stringify([snap.lang, perms.length, p.id]);
    if (key === permKey && !perm.hidden) return; // keep the buttons while the pointer is on them
    permKey = key;
    $('pm-title').textContent = TXT.perm;
    $('pm-count').textContent = perms.length > 1 ? '1/' + perms.length : '';
    $('pm-name').replaceChildren(agTag(p.agent), p.name || p.session.slice(0, 8));
    $('pm-host').textContent = p.host;
    $('pm-tool').textContent = p.tool;
    $('pm-cmd').textContent = p.detail || p.summary;
    $('pm-cmd').hidden = !(p.detail || p.summary);
    const btns = $('pm-btns'), sug = $('pm-sug');
    btns.replaceChildren(); sug.replaceChildren();
    const b = (cls, text, choice, parent) => {
      const e = el('button', 'ctl ' + cls, text);
      e.type = 'button';
      e.addEventListener('click', (ev) => { ev.stopPropagation(); decide(p, choice); });
      parent.append(e);
      return e;
    };
    b('ok', TXT.allow, 'allow', btns);
    b('no', TXT.deny, 'deny', btns);
    (p.suggest || []).forEach((s, i) => { b('sg', sugLabel(s), 's' + i, sug).title = sugLabel(s); });
    perm.hidden = false;
    requestAnimationFrame(fitWindow);
  };

  // ---- question card: AskUserQuestion answered from the dock (an option, several options, or free text) ----
  const ask = $('ask');
  let askKey = '', askId = '', askStep = 0, askAnswers = {}, askPicked = new Set();
  const answer = (p, text) => {
    const q = p.questions[askStep];
    askAnswers[q.question] = text;
    askPicked = new Set();
    if (askStep + 1 < p.questions.length) { askStep++; askKey = ''; return renderAsk(p); }
    const body = { ID: p.id, Answers: askAnswers };
    perms = perms.filter((x) => x.id !== p.id); // optimistic: the next poll confirms
    renderPerm();
    fetch('/ui/permissions/answer', { method: 'POST', body: JSON.stringify(body) }).then(poll).catch(() => {});
  };
  const renderAsk = (p) => {
    if (!p) {
      if (!ask.hidden) { ask.hidden = true; askKey = ''; askId = ''; askStep = 0; askAnswers = {}; askPicked = new Set(); requestAnimationFrame(fitWindow); }
      return;
    }
    const key = JSON.stringify([snap.lang, p.id, askStep]);
    if (key === askKey && !ask.hidden) return; // keep the focus while someone types
    if (p.id !== soundedPerm) { soundedPerm = p.id; play('need'); }
    if (p.id !== askId) { askId = p.id; askStep = 0; askAnswers = {}; askPicked = new Set(); }
    askKey = JSON.stringify([snap.lang, p.id, askStep]);
    const q = p.questions[askStep];
    $('ak-title').textContent = TXT.ask;
    $('ak-count').textContent = p.questions.length > 1 ? (askStep + 1) + '/' + p.questions.length : '';
    $('ak-name').replaceChildren(agTag(p.agent), p.name || p.session.slice(0, 8));
    $('ak-host').textContent = p.host;
    $('ak-head').textContent = q.header || '';
    $('ak-head').hidden = !q.header;
    $('ak-q').textContent = q.question + (q.multi ? ' (' + TXT.multi + ')' : '');
    const opts = $('ak-opts');
    opts.replaceChildren();
    for (const o of q.options || []) {
      const b = el('button', 'ctl', o.label);
      b.type = 'button';
      if (o.description) b.append(el('small', null, o.description));
      b.title = o.description || o.label;
      b.addEventListener('click', (e) => {
        e.stopPropagation();
        if (!q.multi) return answer(p, o.label);
        if (askPicked.has(o.label)) askPicked.delete(o.label); else askPicked.add(o.label);
        b.setAttribute('aria-pressed', String(askPicked.has(o.label)));
      });
      opts.append(b);
    }
    $('ak-text').value = '';
    $('ak-text').placeholder = TXT.other;
    $('ak-send').textContent = TXT.send;
    $('ak-skip').textContent = TXT.skip;
    $('ak-form').onsubmit = (e) => {
      e.preventDefault();
      const t = $('ak-text').value.trim();
      const picked = (q.options || []).map((o) => o.label).filter((l) => askPicked.has(l));
      const text = t ? (picked.length ? picked.concat(t) : [t]).join(', ') : picked.join(', ');
      if (text) answer(p, text);
    };
    $('ak-skip').onclick = () => {
      perms = perms.filter((x) => x.id !== p.id);
      renderPerm();
      fetch('/ui/permissions/decide', { method: 'POST', body: JSON.stringify({ ID: p.id, Choice: 'skip' }) }).then(poll).catch(() => {});
    };
    ask.hidden = false;
    requestAnimationFrame(fitWindow);
  };

  // ---- toast ----
  const showToast = (s) => {
    if (s.status === 'need' && perms.some((p) => p.host === s.host && p.session === s.id)) return; // the permission card already asks
    const who = (s.name || s.id.slice(0, 8)) + ' · ' + s.host, title = { need: TXT.tNeed, done: TXT.tDone, error: TXT.tError }[s.status];
    // A finished session shows what Claude said, on both lines (the name stays in the tooltip and the notification).
    if (s.status === 'done' && s.summary) show('done', s.summary, '', title + ' · ' + who, s.agent);
    else show(s.status, title, who, '', s.agent);
  };
  const show = (kind, title, sub, tip, agent) => {
    play(kind === 'need' || kind === 'done' || kind === 'error' ? kind : 'done');
    toast.className = 'tt tt-' + kind + (sub ? '' : ' tt-one');
    toast.title = tip || '';
    $('tt-title').replaceChildren(...(agent ? [agTag(agent)] : []), title);
    $('tt-title').style.color = COLOR[kind];
    $('tt-sub').textContent = sub;
    toast.hidden = false;
    requestAnimationFrame(fitWindow);
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => { toast.hidden = true; requestAnimationFrame(fitWindow); }, 6000);
  };
  const detectToast = (sessions) => {
    const now = new Map(sessions.map((s) => [s.host + '/' + s.id, s.status]));
    if (seen) {
      let pick = null;
      for (const s of sessions) {
        const was = seen.get(s.host + '/' + s.id);
        if (was !== s.status && (s.status === 'need' || s.status === 'done' || s.status === 'error')) pick = s;
      }
      if (pick) showToast(pick);
    }
    seen = now;
  };

  // The backend sets alerted only after an outage outlasts its grace period, so a quick reconnect stays silent.
  let tunSeen = null;
  const detectTunnelToast = (tunnels) => {
    const now = new Map(tunnels.map((t) => [t.host, t.alerted]));
    if (tunSeen) {
      for (const t of tunnels) {
        const was = tunSeen.get(t.host);
        if (!was && t.alerted) show('error', TXT.tDown, t.host + (t.lastErr ? ' · ' + t.lastErr : ''));
        else if (was && !t.alerted) show('done', TXT.tUp, t.host);
      }
    }
    tunSeen = now;
  };

  // ---- polling ----
  const poll = async () => {
    try {
      const [res, pres] = await Promise.all([
        fetch('/api/state', { cache: 'no-store' }),
        fetch('/ui/permissions', { cache: 'no-store' }).catch(() => null),
      ]);
      snap = await res.json();
      perms = pres && pres.ok ? (await pres.json()) || [] : [];
      snap.sessions = snap.sessions || [];
      TXT = STR[snap.lang] || STR.en;
      applyFlip(snap.flip); // also after a drag, when the app re-places the open panel
      if (snap.scale && snap.scale !== scale) {
        scale = snap.scale;
        document.documentElement.style.setProperty('--s', scale);
        requestAnimationFrame(fitWindow);
      }
      theme = snap.theme || 'mochi';
      sound = snap.sound || 'mid';
      if (document.documentElement.dataset.theme !== theme) document.documentElement.dataset.theme = theme;
      if (menuSeen !== null && snap.menu !== menuSeen) { view = 'settings'; pinned = true; hover = false; } // tray asked for the settings
      menuSeen = snap.menu;
      snap.tunnels = snap.tunnels || [];
      snap.hooks = snap.hooks || [];
      detectToast(snap.sessions);
      renderPerm();
      detectTunnelToast(snap.tunnels);
      if (snap.top !== top) {
        const prev = top;
        top = snap.top;
        if (prev === null) { setBadge(top); setAnim(top === 'done' ? 'idle_happy' : top); }
        else transition(prev, top);
      }
      showPanel();
    } catch (_) { /* app is starting or restarting: try again next tick */ }
  };
  setInterval(poll, 400);
  poll();

  // ---- interaction ----
  const stack = $('stack');
  stack.addEventListener('mouseenter', () => { clearTimeout(hoverTimer); hoverTimer = setTimeout(() => { hover = true; showPanel(); }, 120); });
  stack.addEventListener('mouseleave', () => { clearTimeout(hoverTimer); hoverTimer = setTimeout(() => { hover = false; showPanel(); }, 500); });
  // Dragging is native: we ask Wails to hand the mouse to the window manager
  // ourselves (its own --wails-draggable handler never fires in this page).
  // The page then gets no events until the drop, so the first mouse event with
  // the button up again tells us it happened.
  $('wrap').addEventListener('mousedown', (e) => { if (e.button === 0) { pressed = true; dragMoved = false; } });
  window.addEventListener('mousemove', (e) => {
    if (e.buttons & 1) {
      if (pressed && !dragging) { window._wails?.invoke('wails:drag'); dragging = dragMoved = true; resume = anim; clearTimeout(animTimer); setAnim('drag'); }
    } else {
      pressed = false;
      if (dragging) { dragging = false; setAnim(resume || top || 'sleep'); }
    }
  }, true);
  pet.addEventListener('click', () => { // click: poke, and pin or unpin the panel
    if (dragMoved) { dragMoved = false; return; } // that was a drop, not a click
    clearTimeout(hoverTimer);
    // Hovering already opens the panel, so a click while it is open must close it: drop hover too.
    if (hover || pinned) hover = pinned = false; else pinned = true;
    showPanel();
    if (anim === 'poke') return;
    play('poke');
    const back = anim;
    clearTimeout(animTimer);
    setAnim('poke');
    animTimer = setTimeout(() => setAnim(back), len('poke'));
  });
  $('gear').addEventListener('click', () => { // settings view of the panel and back
    view = view === 'settings' ? 'list' : 'settings';
    pinned = true;
    showPanel();
    requestAnimationFrame(fitWindow);
  });
  fitWindow();
  scheduleShape();
})();
