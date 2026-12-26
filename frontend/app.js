// Pet UI: polls the local API, plays the Mochi animations, shows the session
// panel and toasts, and asks the app to resize the window to fit.
(() => {
  const T = { // frames, ms per frame (docs/design-source/MOCHI-README.md)
    sleep: [4, 400], working: [6, 150], need: [6, 120], done: [8, 100], idle_happy: [4, 500],
    error: [6, 80], error_hold: [2, 600], wake: [4, 100], drag: [2, 150], poke: [3, 100], hover: [2, 300],
    hungry: [4, 500], eat: [6, 100], doze: [4, 400], // v0.7 moods
    whip_hit: [4, 80], run: [6, 70], strike: [4, 500], shake: [4, 100], // v0.8 whip
    exhausted: [4, 400], full: [4, 250], burp: [6, 100], stretch: [6, 150], drink: [6, 120], // v0.9 care
    work_read: [6, 200], work_edit: [6, 100], work_bash: [6, 120], work_web: [6, 150], confetti: [8, 100], // v0.10: props, confetti,
    night_work: [6, 200], night_sleep: [4, 400], night_yawn: [6, 150], sweat: [4, 150], // night owl, overload
  };
  const TOOLPOSE = { read: 'work_read', edit: 'work_edit', run: 'work_bash', search: 'work_web' };
  const WORKFAM = new Set(['working', 'doze', 'full', 'night_work', ...Object.values(TOOLPOSE)]); // poses of a working pet that follow the session
  const COLOR = { sleep: '#8A93A6', working: '#5B9DFF', need: '#FFA94D', done: '#43D18B', error: '#FF7A7A', idle: '#8A93A6', remind: '#43D18B' };
  const STR = {
    vi: { need: 'Cần bạn', working: 'Đang làm', done: 'Xong', error: 'Lỗi', idle: 'Ngủ', count: (n) => n + ' phiên', none: 'Chưa có phiên nào',
          tNeed: 'Cần bạn xác nhận', tDone: 'Đã hoàn tất', tError: 'Gặp lỗi',
          up: 'Thông', connecting: 'Đang nối', down: 'Ngắt', ssh: 'ĐƯỜNG SSH', tDown: 'Mất kết nối SSH', tUp: 'Đã nối lại SSH', s: 'giây', m: 'phút', h: 'giờ',
          gear: 'Cài đặt', back: 'Xong', settings: 'CÀI ĐẶT', lang: 'Ngôn ngữ', size: 'Cỡ thú cưng', theme: 'Giao diện', sound: 'Âm thanh 8-bit', off: 'Tắt', low: 'Nhỏ', mid: 'Vừa', high: 'Lớn',
          ask: 'CÂU HỎI', other: 'Hoặc gõ câu trả lời…', send: 'Gửi', skip: 'Trả lời ở terminal', multi: 'Chọn nhiều, rồi bấm Gửi',
          tHungry: 'Đói quá. Cho xin 1 task', whip: 'Cầm roi (Shift+bấm: quất nhanh)', quit: 'Tắt Mochi', bye: 'Tạm biệt!', real: 'Roi thật', chat: 'CHÁT!', tHurry: (n) => 'Claude đã nhận Hurry ' + n,
          strike: ['Đình công!', 'Đình công!', 'Đình công!', 'Đừng bán mạng cho tư bản'], tIdle: (n) => 'Mochi · rảnh ' + n + ' phút', tTest: 'Test xanh. Deal with it.',
          hungry: 'Mochi đói (phút)', doze: 'Ngủ gật (phút)', lunch: 'Nhắc ăn trưa', leave: 'Nhắc giờ về', cost: 'Hiện chi phí ~$', on: 'Bật',
          today: 'Hôm nay', turn: 'Lượt này', whole: 'Cả phiên', io: 'Vào / ra', cache: 'Cache đọc / ghi', est: 'Ước tính', tok: 'tok',
          priceNote: 'Giá API tham khảo theo model của phiên. Gói Pro/Max không trả theo token.',
          tLow: (p) => 'Quota còn ' + p + '%', tLowSub: (t) => (t ? 'Hồi lúc ' + t : 'Sắp hết rồi'), tExh: 'Hết quota rồi, nghỉ chút', resets: (t) => 'Hồi lúc ' + t,
          tBurp: 'Claude vừa quên bớt', tBurpSub: 'Nhắc lại ý chính nhé', tBreak: 'Đứng dậy vươn vai đi!', tWater: 'Uống ngụm nước nào', chipDone: 'Xong', chipLater: 'Để sau', chipDrank: 'Đã uống',
          lowQuota: 'Quota thấp (%)', breakMin: 'Giải lao (phút)', waterMin: 'Uống nước (phút)',
          step: 'Chỉnh giờ (15 phút)',
          night: 'Cú đêm từ (giờ)', overload: 'Báo quá tải (%)', tNight: 'Khuya rồi, ngủ thôi', tNightSub: 'Code mai vẫn còn đó', note: 'Ghi chú', notePh: 'Nhắc khi phiên này xong…', noteTip: 'Có ghi chú cho phiên này',
          tPush: 'Đã push, ăn mừng!', tCommit: 'Đã commit, ăn mừng!', tRam: (p) => 'RAM đầy ' + p + '%', tCpu: (p) => 'CPU chạy ' + p + '%', noteBy: 'Mày dặn tao nhắc',
          jump: 'Mở', jumpTip: 'Nhảy tới cửa sổ của phiên này', tNoWin: 'Không thấy cửa sổ', tNoWinSub: 'Hãy mở nó bằng tay', autostart: 'Khởi động cùng máy', debug: 'Ghi log gỡ lỗi', updates: 'Báo bản mới', tUpdate: (v) => 'Có bản mới ' + v, tUpdateSub: 'Bấm để tải', updRow: (v) => 'Có bản mới ' + v + ' · bấm để tải', version: (v) => 'Phiên bản ' + v, check: 'Kiểm tra bản mới', checking: 'Đang kiểm tra…', latest: 'Đang là bản mới nhất', get: (v) => 'Tải bản ' + v, checkFail: 'Lỗi, bấm thử lại', using: (v) => 'bạn đang dùng ' + v,
          hooksMissing: 'Thiếu hook', hooksRun: 'Chạy lại', hooksOn: 'trên', perm: 'XIN QUYỀN', allow: 'Cho phép', deny: 'Từ chối', always: 'Luôn cho phép', mode: 'Chuyển chế độ', dirs: 'Thêm thư mục', last: 'Tin nhắn cuối' },
    en: { need: 'Needs you', working: 'Working', done: 'Done', error: 'Error', idle: 'Idle', count: (n) => n + (n === 1 ? ' session' : ' sessions'), none: 'No sessions yet',
          tNeed: 'Needs your attention', tDone: 'Finished', tError: 'Hit an error',
          up: 'Up', connecting: 'Connecting', down: 'Down', ssh: 'SSH TUNNELS', tDown: 'SSH tunnel is down', tUp: 'SSH tunnel is back', s: 's', m: 'm', h: 'h',
          gear: 'Settings', back: 'Done', settings: 'SETTINGS', lang: 'Language', size: 'Pet size', theme: 'Theme', sound: '8-bit sound', off: 'Off', low: 'Low', mid: 'Mid', high: 'High',
          ask: 'QUESTION', other: 'Or type a reply…', send: 'Send', skip: 'Reply in terminal', multi: 'Pick several, then Send',
          tHungry: 'Hungry. Feed me a task.', whip: 'Whip (Shift+click: quick hit)', quit: 'Quit Mochi', bye: 'Bye!', real: 'Real whip', chat: 'WHAP!', tHurry: (n) => 'Claude got Hurry ' + n,
          strike: ['On strike!', 'On strike!', 'On strike!', 'Fair pay for bots!'], tIdle: (n) => 'Mochi · ' + n + ' min idle', tTest: 'Tests green. Deal with it.',
          hungry: 'Hungry after (min)', doze: 'Doze after (min)', lunch: 'Lunch reminder', leave: 'Leave reminder', cost: 'Show cost ~$', on: 'On',
          today: 'Today', turn: 'This turn', whole: 'Whole session', io: 'In / out', cache: 'Cache read / write', est: 'Estimate', tok: 'tok',
          priceNote: 'Reference API prices for the session model. Pro/Max plans are not billed per token.',
          tLow: (p) => p + '% quota left', tLowSub: (t) => (t ? 'Resets ' + t : 'Running low'), tExh: 'Out of quota, resting', resets: (t) => 'Resets ' + t,
          tBurp: 'Claude just forgot a bit', tBurpSub: 'Repeat the key points', tBreak: 'Time to stretch!', tWater: 'Sip some water', chipDone: 'Done', chipLater: 'Later', chipDrank: 'Drank',
          lowQuota: 'Low quota (%)', breakMin: 'Stretch (min)', waterMin: 'Water (min)',
          step: 'Change time (15 min)',
          night: 'Night owl from (h)', overload: 'Overload alert (%)', tNight: "It's late, go to bed", tNightSub: 'The code can wait', note: 'Note', notePh: 'Remind me when this one is done…', noteTip: 'This session has a note',
          tPush: 'Pushed, party time!', tCommit: 'Committed, party time!', tRam: (p) => 'RAM at ' + p + '%', tCpu: (p) => 'CPU at ' + p + '%', noteBy: 'You asked me to remind',
          jump: 'Open', jumpTip: 'Jump to this session\'s window', tNoWin: 'No window found', tNoWinSub: 'Open it by hand', autostart: 'Start on login', debug: 'Debug logging', updates: 'Update alerts', tUpdate: (v) => 'New version ' + v, tUpdateSub: 'Click to download', updRow: (v) => 'New version ' + v + ' · click to download', version: (v) => 'Version ' + v, check: 'Check for updates', checking: 'Checking…', latest: 'Up to date', get: (v) => 'Get version ' + v, checkFail: 'Failed, try again', using: (v) => 'you run ' + v,
          hooksMissing: 'Missing hooks', hooksRun: 'Run again', hooksOn: 'on', perm: 'PERMISSION', allow: 'Allow', deny: 'Deny', always: 'Always allow', mode: 'Switch mode to', dirs: 'Add directory', last: 'Last message' },
  };
  let TXT = STR.en; // switched to the app language (AGENTCHI_LANG / LANG) after the first poll

  const $ = (id) => document.getElementById(id);
  const bub = $('bub'), glw = $('glw'), gl = $('gl');
  const pet = $('pet'), badge = $('badge'), panel = $('panel'), rows = $('rows'), toast = $('toast');
  let top = null, anim = null, animTimer = null, snap = { top: 'sleep', sessions: [], tunnels: [] }, perms = [];
  // v0.9 care state: a drink is due (water bubble), the quota is low (battery bubble), the work streak and the reminders' clocks.
  const care = { heat: false, water: false, low: false, streakStart: 0, seenActive: 0, breakFor: 0, breakSnooze: 0, lastWater: Date.now(), waterSnooze: 0, waterSince: 0, lowFor: new Set(), burps: null };
  let quitTimer = 0, reversing = false, quitSent = false; // shutdown animation (see the quit button)
  let view = 'list', menuSeen = null, scale = 3, theme = 'mochi', sound = 'mid', hover = false, pinned = false, hoverTimer = null, toastTimer = null, seen = null, lastSize = '', extras = {}, toastAct = null, checked = ''; // checked: '', 'busy', 'latest' or 'failed' (the Check button)

  // ---- 8-bit sounds: square-wave beeps made with Web Audio, no sound files ----
  // Each sound is [frequency Hz, length s, wave] notes played one after another.
  const SFX = {
    need: [[880, 0.09, 'square'], [1320, 0.14, 'square']],
    done: [[523, 0.08, 'square'], [659, 0.08, 'square'], [784, 0.08, 'square'], [1047, 0.18, 'square']],
    error: [[220, 0.14, 'sawtooth'], [165, 0.14, 'sawtooth'], [110, 0.26, 'sawtooth']],
    poke: [[988, 0.05, 'square'], [1319, 0.08, 'square']],
    pop: [[330, 0.04, 'square'], [660, 0.05, 'square']],
    burp: [[140, 0.09, 'sawtooth'], [110, 0.07, 'sawtooth'], [180, 0.12, 'sawtooth']],
    gulp: [[420, 0.05, 'square'], [300, 0.05, 'square'], [420, 0.05, 'square'], [300, 0.05, 'square'], [520, 0.09, 'square']],
    remind: [[660, 0.07, 'square'], [880, 0.07, 'square'], [660, 0.07, 'square']],
    cheer: [[392, 0.06, 'square'], [523, 0.06, 'square'], [659, 0.06, 'square'], [784, 0.06, 'square'], [1047, 0.2, 'square']],
    yawn: [[330, 0.14, 'triangle'], [262, 0.14, 'triangle'], [196, 0.24, 'triangle']],
    heat: [[880, 0.05, 'sawtooth'], [988, 0.05, 'sawtooth'], [880, 0.05, 'sawtooth'], [988, 0.05, 'sawtooth']],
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
  // The whip effects (v0.8) sit on top of the real state: `real` is what the pet would show without them. A state change
  // while they play waits for their end, except need and error, which always win.
  const WHIP = new Set(['whip_hit', 'run', 'strike', 'shake']), PRIO = new Set(['need', 'need_ask', 'error', 'error_hold', 'exhausted']);
  let real = 'sleep', fxActive = false;
  const setAnim = (name, fromFx) => {
    if (!fromFx) {
      real = name;
      if (quitTimer || quitSent) return; // the pet is dissolving: the real state shows if the shutdown is cancelled
      if (fxActive) { if (PRIO.has(name)) stopFx(true); else return; }
    }
    if (dragging && name !== 'drag') { resume = name; return; } // a state change mid-drag shows once the drag ends
    anim = name; pet.className = 'sp p-' + name;
    showBubble(name);
  };
  // The bubble over the pet's head: food and zzz belong to their pose; a pending drink and a low quota show on a quiet pet.
  const NOBUB = new Set(['need', 'need_ask', 'error', 'error_hold', 'exhausted', 'drink', 'stretch', 'burp', 'full', 'eat', 'wake', 'drag', 'confetti', 'sweat', 'night_yawn', ...WHIP]);
  const showBubble = (name) => {
    const b = name === 'hungry' ? 'food' : name === 'doze' ? 'zzz' : NOBUB.has(name) ? '' : care.heat ? 'heat' : care.water ? 'water' : care.low ? 'battery' : '';
    bub.hidden = !b; bub.className = 'bub' + (b ? ' bub-' + b : '');
  };
  const setBadge = (k) => { if (k === 'exhausted') k = 'error'; badge.className = 'bd b-' + k + ' c-' + k; }; // exhausted wears the error badge
  const len = (a) => T[a][0] * T[a][1];
  const run = (list, i = 0) => { // [[anim, ms|null], ...]; null = stay
    const [a, ms] = list[i];
    setAnim(a);
    if (ms != null && i + 1 < list.length) animTimer = setTimeout(() => run(list, i + 1), ms);
  };
  const transition = (prev, next) => {
    clearTimeout(animTimer);
    setBadge(next);
    if (fxActive && next !== 'working' && (fxMode === 'run' || fxMode === 'hit')) stopFx(true); // the turn is over: no more running
    const list = [];
    if (real === 'exhausted' && next !== 'exhausted') list.push(['wake', len('wake')]); // the quota is back, or a new prompt came: wake up first
    else if (real === 'hungry' && next !== 'sleep') list.push(['eat', len('eat')], ['idle_happy', 2000]); // fed: a new prompt arrived
    else if ((prev === 'sleep' || real === 'doze' || real === 'night_sleep') && next !== 'sleep') list.push(['wake', len('wake')]);
    if (next === 'exhausted') list.push(['exhausted', null]);
    else if (next === 'done') list.push(['done', len('done')], ['idle_happy', 8000], ['sleep', null]);
    else if (next === 'error') list.push(['error', len('error')], ['error_hold', null]);
    else list.push([next, null]);
    run(list);
  };

  // ---- v0.7 moods: hungry when idle for long in working hours, dozing on a long turn, sunglasses after a passing test ----
  const moods = () => snap.moods || {};
  const inWorkHours = (d = new Date()) => {
    if (d.getDay() === 0 || d.getDay() === 6) return false;
    const [lh, lm] = (moods().leaveAt || '17:30').split(':').map(Number);
    const m = d.getHours() * 60 + d.getMinutes();
    return m >= 9 * 60 && m < lh * 60 + lm;
  };
  const idleMin = () => Math.floor((Date.now() - Date.parse(snap.lastActive || 0)) / 60000);
  const isHungry = () => !!moods().hungry && !!snap.lastActive && idleMin() >= moods().hungry && inWorkHours();
  // A turn that has been working for a long time without a pause: the oldest working session decides.
  const isDozy = () => {
    if (!moods().doze) return false;
    const w = snap.sessions.filter((s) => s.status === 'working').map((s) => Date.parse(s.since));
    return w.length > 0 && Date.now() - Math.min(...w) >= moods().doze * 60000;
  };
  // Steady states only: sleep <-> hungry (fed with eat when work arrives) and working <-> doze.
  const refreshMood = () => {
    if (dragging || top === null) return;
    if (fxActive) return;
    if (anim === 'sleep' && isNight()) setAnim('night_sleep'); // pyjamas and a pillow
    else if (anim === 'night_sleep' && !isNight()) setAnim('sleep');
    else if (anim === 'night_sleep' && top !== 'sleep') setAnim(steady());
    else if (anim === 'sleep' && isHungry()) setAnim('hungry');
    else if (anim === 'hungry' && !isHungry()) { clearTimeout(animTimer); run([['eat', len('eat')], ['idle_happy', 2000], ['sleep', null]]); }
    else if (anim === 'full' && !isCompacting() && top !== 'working') { clearTimeout(animTimer); setAnim(baseAnim()); } // no burp came (PostCompact lost): just sit up
    else if (WORKFAM.has(anim) && top === 'working') syncWork();
  };
  // ---- v0.10: what the working pet shows. Compacting > pyjamas (night) > the prop of the tool in use > doze > working.
  // A pose is held for a moment so quick tool changes do not flicker; need and error never wait (they come from transition).
  const HOLD_MS = 1500;
  let poseAt = 0;
  const activeTool = () => {
    const w = snap.sessions.filter((s) => s.status === 'working' && TOOLPOSE[s.tool]);
    return w.length ? TOOLPOSE[w[0].tool] : '';
  };
  const workPose = () => (isCompacting() ? 'full' : isNight() ? 'night_work' : activeTool() || (isDozy() ? 'doze' : 'working'));
  const syncWork = () => {
    if (dragging || fxActive) return;
    const want = workPose();
    if (want === anim) return;
    if (anim !== 'full' && want !== 'full' && Date.now() - poseAt < HOLD_MS) return;
    poseAt = Date.now();
    setAnim(want);
  };
  // What the pet shows when nothing else plays, for the current state.
  const steady = () => (top === 'working' ? workPose() : top === 'sleep' && isNight() ? 'night_sleep' : baseAnim());
  const nightFrom = () => { const n = moods().night; return n === undefined ? -1 : n; };
  const isNight = (d = new Date()) => {
    const nf = nightFrom(), h = d.getHours();
    if (nf < 0) return false;
    return h < 5 || (nf >= 5 && h >= nf);
  };
  const isCompacting = () => snap.sessions.some((s) => s.compacting);
  const baseAnim = () => (top === 'done' ? 'idle_happy' : top || 'sleep'); // what the pet shows when nothing else plays
  setInterval(refreshMood, 5000);

  // Sunglasses: strips drop (6 x 100 ms, then hold the last frame) and off (4 x 100 ms). The overlay follows the pet's eyes:
  // tags.json of the theme gives an [dx, dy] per pet frame (in sprite pixels), read again on every frame.
  const tags = {};
  const loadTags = (t) => {
    if (tags[t]) return;
    tags[t] = {};
    fetch('assets/themes/' + t + '/tags.json').then((r) => r.json()).then((a) => { tags[t] = Object.fromEntries(a.map((x) => [x.name, x])); }).catch(() => { delete tags[t]; });
  };
  let gState = 'none', gAt = 0, gRaf = 0, gStrip = '';
  const petFrame = () => {
    const [n, ms] = T[anim] || [1, 100];
    const a = pet.getAnimations ? pet.getAnimations()[0] : null;
    return Math.floor((a ? Number(a.currentTime) : performance.now()) / ms) % n;
  };
  const drawGlasses = () => {
    gRaf = 0;
    if (gState === 'none') { glw.hidden = true; return; }
    if (WHIP.has(anim) || anim === 'work_read' || anim === 'night_sleep') { glw.hidden = true; gRaf = requestAnimationFrame(drawGlasses); return; } // the whip sprites have no eye offsets; the reader wears its own glasses and the sleeper has its eyes shut
    const age = Math.floor((performance.now() - gAt) / 100);
    let strip = 'pet_glasses_drop', i = Math.min(age, 5);
    if (gState === 'off') {
      strip = 'pet_glasses_off'; i = age;
      if (i > 3) { gState = 'none'; glw.hidden = true; return; }
    }
    glw.hidden = false;
    if (strip !== gStrip || gl.dataset.theme !== theme) {
      gStrip = strip; gl.dataset.theme = theme;
      gl.style.backgroundImage = 'url(assets/themes/' + theme + '/pet/' + strip + '.png)';
    }
    const off = ((tags[theme] || {})[anim] || {}).glassesOffsets;
    const [dx, dy] = (off && off[petFrame() % off.length]) || [0, 0];
    gl.style.left = 'calc(var(--s) * ' + dx + 'px)';
    gl.style.top = 'calc(var(--s) * ' + dy + 'px)';
    gl.style.backgroundPositionX = 'calc(var(--pet) * ' + -i + ')';
    gRaf = requestAnimationFrame(drawGlasses);
  };
  const setGlasses = (want, first) => {
    if (want && (gState === 'none' || gState === 'off')) { gState = first ? 'hold' : 'drop'; gAt = first ? 0 : performance.now(); return true; }
    if (!want && (gState === 'drop' || gState === 'hold')) { gState = 'off'; gAt = performance.now(); return true; }
    return false;
  };


  // ---- v0.8 whip: hits are counted by the app (bursts, combo, strike: internal/whip); this only plays what it answers ----
  const wind = $('wind'), hitTx = $('hit'), comboTx = $('combo'), sign = $('sign'), wrapEl = $('wrap');
  let whipOn = false, fxMode = null, fxTimer = null, runEnd = 0, strikeTimer = null, shakeTimer = null, labelTimer = null, comboTimer = null, lastSound = 0;
  // A hit follows the design team's timeline (themes/mochi/tags.json, whip_lash): 0 ms the whip starts (8 x 40 ms), 100 ms the
  // first crack of whip.wav, 160 ms the whip reaches Mochi (frame 4): impact sparks, whip_hit and "CHAT!", 270 ms the second
  // crack (1.08x), 320 ms the whip is gone, 400 ms the sparks, 480 ms the hit is over.
  // The file is decoded for Web Audio, which works wherever the beeps do (an audio element is refused by some webviews).
  let whipBuf = null;
  const HIT_MS = 480, IMPACT_MS = 160, CRACKS = [[100, 1], [270, 1.08]];
  const loadWhip = () => {
    fetch('assets/themes/mochi/sfx/whip.wav').then((r) => r.arrayBuffer()).then((b) => {
      actx = actx || new (window.AudioContext || window.webkitAudioContext)();
      return actx.decodeAudioData(b);
    }).then((buf) => { whipBuf = buf; }).catch(() => { setTimeout(loadWhip, 3000); });
  };
  loadWhip();
  const playWhip = () => {
    const g = GAIN[sound];
    if (!g) return;
    if (!whipBuf) return play('poke', sound); // not decoded yet: a beep instead
    try {
      if (actx.state === 'suspended') actx.resume();
      for (const [ms, rate] of CRACKS) {
        const src = actx.createBufferSource(), v = actx.createGain();
        src.buffer = whipBuf; src.playbackRate.value = rate;
        v.gain.value = Math.min(1, g * 4); // the same three steps as the beeps: 0.16, 0.4, 0.88
        src.connect(v).connect(actx.destination);
        src.start(actx.currentTime + ms / 1000);
      }
    } catch (_) { /* no audio device: stay silent */ }
  };
  // The whip layer (96x48 frames at (-32,-16), flipped when the window grows to the right) and the impact sparks (32x32 at (0,4)).
  const lash = $('lash'), impact = $('impact');
  let hitTimers = [];
  const later = (ms, fn) => { hitTimers.push(setTimeout(fn, ms)); };
  const clearHit = () => { hitTimers.forEach(clearTimeout); hitTimers = []; lash.hidden = impact.hidden = true; lash.className = impact.className = ''; };
  const restart = (e) => { e.hidden = false; e.className = ''; void e.offsetWidth; e.className = 'go'; };
  const label = (txt, ms = 700) => { hitTx.textContent = txt; hitTx.hidden = false; clearTimeout(labelTimer); labelTimer = setTimeout(() => { hitTx.hidden = true; }, ms); };
  const showCombo = (n) => { clearTimeout(comboTimer); comboTx.hidden = n < 2; if (n >= 2) { comboTx.textContent = 'x' + n; comboTimer = setTimeout(() => { comboTx.hidden = true; }, 1500); } };
  function stopFx(keepAnim) { // back to the real state; keepAnim: the caller sets the next animation itself
    clearTimeout(fxTimer); clearTimeout(strikeTimer); clearTimeout(shakeTimer);
    clearHit();
    fxActive = false; fxMode = null; runEnd = 0;
    wind.hidden = true; sign.hidden = true; hitTx.hidden = true; comboTx.hidden = true;
    wrapEl.classList.remove('lap');
    if (!keepAnim) setAnim(real);
    scheduleShape();
  }
  const fxAnim = (name) => { fxActive = true; setAnim(name, true); };
  const startRun = () => { // run on the spot until runEnd, with the wind behind
    fxMode = 'run'; fxAnim('run'); wind.hidden = false;
    clearTimeout(fxTimer);
    fxTimer = setTimeout(() => stopFx(), Math.max(0, runEnd - Date.now()));
  };
  const startLap = () => { // idle: one lap around the spot, then look at the user with a "?"
    fxMode = 'lap'; fxAnim('run'); wind.hidden = false; wrapEl.classList.add('lap');
    clearTimeout(fxTimer);
    fxTimer = setTimeout(() => {
      wrapEl.classList.remove('lap'); wind.hidden = true;
      fxMode = 'look'; fxAnim('idle_happy'); label('?', 2000);
      fxTimer = setTimeout(() => stopFx(), 2000);
    }, 1400);
  };
  const startStrike = () => {
    clearHit(); clearTimeout(fxTimer); clearTimeout(shakeTimer); clearTimeout(strikeTimer);
    wind.hidden = true; comboTx.hidden = true; hitTx.hidden = true; wrapEl.classList.remove('lap');
    fxMode = 'strike'; fxAnim('strike');
    const lines = TXT.strike;
    sign.textContent = lines[Math.floor(Math.random() * lines.length)];
    sign.hidden = false;
    strikeTimer = setTimeout(() => { // the strike is over: wake up, then the real state
      sign.hidden = true; fxMode = 'wake'; fxAnim('wake');
      fxTimer = setTimeout(() => stopFx(), len('wake'));
    }, 10000);
    scheduleShape();
  };
  const shake = () => { // a hit during the strike: shake the head, then sit again
    if (fxMode !== 'strike') return;
    fxAnim('shake');
    clearTimeout(shakeTimer);
    shakeTimer = setTimeout(() => { if (fxMode === 'strike') fxAnim('strike'); }, len('shake'));
  };
  const onWhip = (r) => {
    playWhip();
    if (PRIO.has(real) && !fxActive) return; // need and error stay on top: only the sound
    if (r.shake) return shake();
    if (r.strike) return startStrike();
    if (fxMode === 'strike' || fxMode === 'wake') return;
    if (real === 'hungry') { show('need', TXT.tHungry, TXT.tIdle(idleMin()), '', null, 3000, true); return; } // hungry: no running, only the bubble
    const working = real === 'working' || real === 'doze';
    clearTimeout(fxTimer); clearHit();
    wrapEl.classList.remove('lap');
    fxMode = 'hit'; fxActive = true; wind.hidden = true;
    restart(lash);
    later(IMPACT_MS, () => { restart(impact); fxAnim('whip_hit'); label(TXT.chat, 900); showCombo(r.combo); });
    later(320, () => { lash.hidden = true; });
    later(400, () => { impact.hidden = true; });
    if (working) runEnd = Math.max(runEnd, Date.now() + HIT_MS) + 3000; // 3 s of running, 3 s more for every hit
    fxTimer = setTimeout(() => { if (working) startRun(); else startLap(); }, HIT_MS);
  };
  const hitPet = (session) => {
    $('whip').blur();
    document.documentElement.classList.add('snap');
    setTimeout(() => document.documentElement.classList.remove('snap'), 150);
    return fetch('/api/whip', { method: 'POST', body: JSON.stringify({ Session: session || '' }) })
      .then((r) => r.json()).then(onWhip).catch(() => {});
  };
  const setWhip = (on) => {
    whipOn = on;
    document.documentElement.classList.toggle('whip', on);
    $('whip').setAttribute('aria-pressed', String(on));
  };
  $('whip').addEventListener('click', (e) => { e.stopPropagation(); setWhip(!whipOn); });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape' && whipOn) setWhip(false); });
  document.addEventListener('contextmenu', (e) => { if (whipOn) { e.preventDefault(); setWhip(false); } });

  // ---- window sizing: the app resizes the window, anchored bottom-right ----
  // How big a CSS pixel really is here, for the app to convert sizes (Windows display scale and text size).
  const pageScale = () => ({ DPR: window.devicePixelRatio || 1, VW: window.innerWidth, VH: window.innerHeight });
  const fitWindow = () => {
    const s = $('stack');
    const w = Math.ceil(s.offsetWidth) + 32, h = Math.ceil(s.offsetHeight) + 48;
    const key = w + 'x' + h;
    if (key === lastSize) return;
    lastSize = key;
    fetch('/api/window', { method: 'POST', body: JSON.stringify({ W: w, H: h, ...pageScale() }) })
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
    for (const id of ['wrap', 'badge', 'panel', 'perm', 'ask', 'chips', 'toast', 'minis']) {
      const e = $(id);
      if (e.hidden) continue;
      const r = e.getBoundingClientRect();
      if (r.width && r.height) rects.push({ X: Math.floor(r.left) - pad, Y: Math.floor(r.top) - pad, W: Math.ceil(r.width) + 2 * pad, H: Math.ceil(r.height) + 2 * pad });
    }
    const key = JSON.stringify(rects);
    if (key === lastShape) return;
    lastShape = key;
    // 503: the window is not on screen yet. Forget this shape and try again shortly.
    fetch('/api/shape', { method: 'POST', body: JSON.stringify({ Rects: rects, ...pageScale() }) })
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
  const lastClock = { Lunch: '', Leave: '' }; // the time a reminder had before it was switched off
  const pad2 = (n) => String(n).padStart(2, '0');
  const stepClock = (hhmm, d) => { const [h, m] = hhmm.split(':').map(Number), t = (((h * 60 + m + d) % 1440) + 1440) % 1440; return pad2(Math.floor(t / 60)) + ':' + pad2(t % 60); };
  // [-] 12:00 [+] [Off]: the minus and plus buttons move the reminder by 15 minutes (and switch it on); the last button toggles it.
  const clockRow = (id, key, at, def) => {
    const g = $(id), prop = key.toLowerCase() + 'At';
    g.replaceChildren();
    if (at) lastClock[key] = at;
    const set = (v) => { // optimistic: the time shows at once, the poll confirms
      const to = v === '' ? lastClock[key] : v; // switching on again: the time it had
      snap.moods = snap.moods || {};
      snap.moods[prop] = v === 'off' ? '' : to || def;
      settingsKey = ''; renderSettings();
      save({ [key]: v === 'off' ? 'off' : to || '' });
    };
    const step = (sign, text) => {
      const b = el('button', 'ctl step', text);
      b.type = 'button'; b.title = TXT.step;
      b.addEventListener('click', (e) => { e.stopPropagation(); set(stepClock(at || lastClock[key] || def, sign * 15)); });
      return b;
    };
    const tm = el('span', 'tm' + (at ? '' : ' off'), at || lastClock[key] || def);
    const on = el('button', 'ctl', at ? TXT.on : TXT.off);
    on.type = 'button';
    on.setAttribute('aria-pressed', String(!!at));
    on.addEventListener('click', (e) => { e.stopPropagation(); set(at ? 'off' : ''); });
    g.append(step(-1, '-'), tm, step(1, '+'), on);
  };
  const renderSettings = () => {
    const mo = moods();
    const key = [snap.lang, scale, theme, sound, mo.hungry, mo.doze, mo.lunch, mo.leave, mo.lunchAt, mo.leaveAt, mo.cost, (snap.whip || {}).real, mo.lowQuota, mo.break, mo.water, mo.updates, mo.debug, mo.night, mo.overload, extras.autostart, extras.version, extras.update && extras.update.version, checked].join();
    if (key === settingsKey && $('g-lang').childElementCount) return; // keep the buttons while the pointer is on them
    settingsKey = key;
    $('l-lang').textContent = TXT.lang;
    $('l-size').textContent = TXT.size;
    $('l-theme').textContent = TXT.theme;
    $('l-sound').textContent = TXT.sound;
    $('l-hungry').textContent = TXT.hungry;
    $('l-doze').textContent = TXT.doze;
    $('l-lunch').textContent = TXT.lunch;
    $('l-leave').textContent = TXT.leave;
    $('l-quota').textContent = TXT.lowQuota;
    $('l-break').textContent = TXT.breakMin;
    $('l-water').textContent = TXT.waterMin;
    $('l-night').textContent = TXT.night;
    $('l-load').textContent = TXT.overload;
    $('l-cost').textContent = TXT.cost;
    $('l-real').textContent = TXT.real;
    $('l-auto').textContent = TXT.autostart;
    $('l-upd').textContent = TXT.updates;
    $('l-dbg').textContent = TXT.debug;
    const mins = (list, cur, key) => choice($('g-' + key), list.map((v) => [v, v < 0 ? TXT.off : String(v)]), cur === 0 ? -1 : cur, (v) => save({ [key === 'hungry' ? 'Hungry' : 'Doze']: v }));
    mins([-1, 30, 45, 60], mo.hungry, 'hungry');
    mins([-1, 5, 10, 15, 30], mo.doze, 'doze');
    const onoff = (id, on, onPick) => choice($(id), [[false, TXT.off], [true, TXT.on]], !!on, onPick);
    clockRow('g-lunch', 'Lunch', mo.lunchAt, '12:00');
    clockRow('g-leave', 'Leave', mo.leaveAt, '17:30');
    const careChoice = (id, list, cur, key) => choice($(id), list.map((v) => [v, v < 0 ? TXT.off : String(v)]), cur || -1, (v) => save({ [key]: v }));
    careChoice('g-quota', [-1, 10, 25, 50], mo.lowQuota, 'LowQuota');
    careChoice('g-break', [-1, 45, 60, 90, 120], mo.break, 'Break');
    careChoice('g-water', [-1, 30, 45, 60, 90], mo.water, 'Water');
    choice($('g-night'), [[-1, TXT.off], [22, '22'], [23, '23'], [0, '0']], mo.night === 0 ? 0 : (mo.night === undefined ? 23 : mo.night), (v) => save({ Night: v === 0 ? 24 : v })); // 0 is midnight; the app stores 24
    careChoice('g-load', [-1, 80, 90, 95], mo.overload, 'Overload');
    onoff('g-cost', mo.cost, (v) => save({ HideCost: !v }));
    versionRow();
    $('l-auto').parentElement.hidden = extras.autostart === undefined;
    onoff('g-auto', extras.autostart, (v) => { extras.autostart = v; settingsKey = ''; renderSettings(); fetch('/ui/autostart', { method: 'POST', body: JSON.stringify({ on: v }) }).then(poll).catch(() => {}); });
    onoff('g-upd', mo.updates, (v) => save({ UpdateCheck: v }));
    onoff('g-dbg', mo.debug, (v) => save({ Debug: v }));
    onoff('g-real', (snap.whip || {}).real, (v) => save({ RealWhip: v }));
    choice($('g-lang'), LANGS, snap.lang, (v) => save({ Lang: v }));
    choice($('g-size'), SIZES, scale, (v) => save({ Scale: v }));
    choice($('g-theme'), THEMES, theme, (v) => save({ Theme: v }));
    // Picking a level plays a sample at that level. The click is also the user gesture some webviews need before they allow sound.
    choice($('g-sound'), LEVELS.map((l) => [l, TXT[l]]), sound, (v) => { play('done', v); save({ Sound: v }); });
  };
  const num = (x) => String(x).replace('.', snap.lang === 'vi' ? ',' : '.');
  const tok = (n) => n >= 1e6 ? num((n / 1e6).toFixed(1)) + 'M' : n >= 1e3 ? Math.round(n / 1e3) + 'k' : String(n);
  const usd = (c) => '~$' + num(c.toFixed(2));
  const tokens = (u) => u.in + u.out + u.cacheRead + u.cacheWrite;
  const clock = (iso) => { // mm:ss, or h:mm:ss after an hour
    const sec = Math.max(0, Math.floor((Date.now() - Date.parse(iso)) / 1000)), h = Math.floor(sec / 3600), m = Math.floor(sec / 60) % 60, ss = sec % 60;
    const p = (n) => String(n).padStart(2, '0');
    return h ? h + ':' + p(m) + ':' + p(ss) : p(m) + ':' + p(ss);
  };
  const dur = (iso) => {
    const min = Math.max(0, Math.floor((Date.now() - Date.parse(iso)) / 60000));
    return min >= 60 ? Math.floor(min / 60) + ' ' + TXT.h + ' ' + (min % 60) + ' ' + TXT.m : min + ' ' + TXT.m;
  };
  const expanded = new Set(); // sessions whose last message is open
  let rowsKey = '';
  const skey = (s) => s.host + '/' + s.id;
  // The note of a session: typed here, kept by the app, shown again as a toast when the session finishes. Enter saves.
  const noteDraft = new Map();
  const noteBox = (s) => {
    const k = skey(s), d = el('div', 'nb');
    const i = el('input'); i.type = 'text'; i.maxLength = 52; i.autocomplete = 'off'; i.spellcheck = false;
    i.placeholder = TXT.notePh; i.dataset.k = k; i.value = noteDraft.has(k) ? noteDraft.get(k) : (s.note || '');
    i.addEventListener('input', () => noteDraft.set(k, i.value));
    const saveNote = () => {
      if ((i.value.trim()) === (s.note || '')) { noteDraft.delete(k); return; }
      noteDraft.delete(k);
      fetch('/ui/note', { method: 'POST', body: JSON.stringify({ host: s.host, id: s.id, text: i.value }) }).then(poll).catch(() => {});
    };
    i.addEventListener('keydown', (e) => { e.stopPropagation(); if (e.key === 'Enter') { saveNote(); i.blur(); } });
    i.addEventListener('blur', saveNote);
    i.addEventListener('click', (e) => e.stopPropagation());
    d.append(el('small', 'gy', TXT.note), i);
    return d;
  };
  const buildRows = () => {
    const focused = document.activeElement && document.activeElement.dataset ? document.activeElement.dataset.k : null; // keep typing through a rebuild
    rows.replaceChildren();
    if (extras.update) {
      const u = el('div', 'hint upd', TXT.updRow(extras.update.version));
      u.addEventListener('click', openUpdate);
      if (extras.version) u.append(el('small', 'gy', TXT.using(extras.version)));
      if (extras.apt) u.append(el('code', null, 'sudo apt update && sudo apt install --only-upgrade agentchi'));
      rows.append(u);
    }
    if (!snap.sessions.length) rows.append(el('div', 'empty', TXT.none));
    for (const s of snap.sessions) {
      const more = true; // every session opens: the note box is always there
      const open = more && expanded.has(skey(s));
      const r = el('div', (more ? 'rw pk-able' : 'rw') + (extras.jump ? ' jm' : ''));
      const k = s.status === 'idle' ? 'sleep' : s.status;
      const b = el('i', 'bd b-' + k + ' c-' + k);
      const nm = el('span', 'nm');
      nm.append(agTag(s.agent), s.name || s.id.slice(0, 8));
      if (s.note) { const n = el('i', 'nt'); n.title = TXT.noteTip + ': ' + s.note; nm.append(n); }
      nm.append(el('small', 'gy', s.host + (s.usage ? ' · ' + tok(tokens(s.usage)) + ' ' + TXT.tok : '') + (more ? (open ? '  [-]' : '  [+]') : '')));
      const st = el('span', null, TXT[s.status] || s.status);
      st.style.color = COLOR[s.status] || '#fff';
      let ag;
      if (s.status === 'working') { // the turn clock, counting up
        ag = el('small', 'gy', clock(s.turn || s.since));
        ag.dataset.clock = s.turn || s.since;
        ag.style.color = COLOR.working;
      } else {
        ag = el('small', 'gy', ago(s.since));
        ag.dataset.since = s.since;
      }
      r.append(b, nm, st, ag);
      if (extras.jump) {
        const j = el('button', 'ctl sm jb', TXT.jump);
        j.type = 'button'; j.title = TXT.jumpTip;
        j.addEventListener('click', (e) => { e.stopPropagation(); jump(s); });
        r.append(j);
      }
      r.addEventListener('click', (e) => { if (whipOn && s.status === 'working' && !e.target.closest('.jb')) { e.stopImmediatePropagation(); hitPet(skey(s)); } }, true);
      if (more) r.addEventListener('click', () => {
        if (expanded.has(skey(s))) expanded.delete(skey(s)); else expanded.add(skey(s));
        rowsKey = ''; renderPanel(); requestAnimationFrame(fitWindow);
      });
      rows.append(r);
      if (open) {
        const pk = el('div', 'pk');
        const kv = (k, v, cls) => { const d = el('div', 'kv' + (cls ? ' ' + cls : '')); d.append(el('b', null, k), el('span', null, v)); pk.append(d); return d; };
        const turn = s.status === 'working' ? kv(TXT.turn, clock(s.turn || s.since), 'on') : null;
        if (turn) turn.lastChild.dataset.clock = s.turn || s.since;
        kv(TXT.whole, dur(s.started));
        if (s.usage) {
          kv(TXT.io, tok(s.usage.in + s.usage.cacheRead + s.usage.cacheWrite) + ' / ' + tok(s.usage.out));
          kv(TXT.cache, tok(s.usage.cacheRead) + ' / ' + tok(s.usage.cacheWrite));
          if (moods().cost) { kv(TXT.est, usd(s.usage.cost)); pk.append(el('small', 'gy', TXT.priceNote)); }
        }
        if (s.last) { pk.append(el('small', 'gy', TXT.last), document.createTextNode(s.last)); }
        pk.append(noteBox(s));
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
    if (focused) { const i = rows.querySelector('input[data-k="' + focused.replace(/"/g, '') + '"]'); if (i) { i.focus(); i.setSelectionRange(i.value.length, i.value.length); } }
  };
  const renderFoot = () => { // today's total under the sessions
    const t = snap.today || {}, show = view !== 'settings' && t.tokens > 0;
    $('foot').hidden = !show;
    if (!show) return;
    $('ft-l').textContent = TXT.today;
    $('ft-r').textContent = tok(t.tokens) + ' ' + TXT.tok + (moods().cost ? ' · ' + usd(t.cost) : '');
  };
  const renderPanel = () => {
    const st = view === 'settings';
    $('rows').hidden = st;
    if (st) $('foot').hidden = true;
    $('settings').hidden = !st;
    $('title').textContent = st ? TXT.settings : 'AGENTCHI';
    $('count').textContent = st ? '' : TXT.count(snap.sessions.length);
    // Closed: a gear icon (the label is its tooltip); in Settings: the text button that goes back.
    if ($('gear').dataset.st !== String(st)) {
      $('gear').dataset.st = String(st); $('gear').classList.toggle('ic', !st);
      $('gear').innerHTML = st ? '' : '<i class="wi wi-gear"></i>'; if (st) $('gear').textContent = TXT.back;
    }
    $('gear').title = st ? '' : TXT.gear;
    if (st) $('gear').textContent = TXT.back;
    $('whip').title = TXT.whip;
    $('whip').hidden = st;
    $('quit').title = TXT.quit;
    $('quit').hidden = st;
    if (st) { rowsKey = ''; return renderSettings(); }
    settingsKey = '';
    // Rebuild the rows only when something shown changed, so a click is never lost to a re-render and the
    // peek keeps its scroll position. The "ago" texts are refreshed in place.
    const key = JSON.stringify([snap.lang, snap.sessions.map((s) => [s.host, s.agent, s.id, s.name, s.status, s.since, s.turn, s.started, s.usage ? [s.usage.out, s.usage.in, s.usage.cacheRead, Math.round(s.usage.cost * 100)] : 0, s.last ? (expanded.has(skey(s)) ? s.last : 1) : 0]),
      snap.sessions.map((s) => s.note || ''),
      snap.tunnels.map((t) => [t.host, t.state, t.lastErr, t.since]), snap.hooks, moods().cost, !!extras.jump, extras.update ? extras.update.version : '']);
    if (key !== rowsKey) { rowsKey = key; buildRows(); }
    for (const e of rows.querySelectorAll('[data-since]')) e.textContent = ago(e.dataset.since);
    for (const e of rows.querySelectorAll('[data-clock]')) e.textContent = clock(e.dataset.clock);
    renderFoot();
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
    const pend = perms, p = pend[0];
    renderAsk(p && p.kind === 'question' ? p : null);
    if (p && p.kind === 'question') { perm.hidden = true; permKey = ''; return; }
    if (!p) {
      if (!perm.hidden) { perm.hidden = true; permKey = ''; requestAnimationFrame(fitWindow); }
      return;
    }
    if (p.id !== soundedPerm) { soundedPerm = p.id; play('need'); }
    const key = JSON.stringify([snap.lang, pend.length, p.id]);
    if (key === permKey && !perm.hidden) return; // keep the buttons while the pointer is on them
    permKey = key;
    $('pm-title').textContent = TXT.perm;
    $('pm-count').textContent = pend.length > 1 ? '1/' + pend.length : '';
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
    if (s.status === 'error' && s.exhausted) { show('error', TXT.tExh, s.until ? TXT.resets(hhmm(s.until)) : '', '', s.agent); return; }
    const who = (s.name || s.id.slice(0, 8)) + ' · ' + s.host, title = { need: TXT.tNeed, done: TXT.tDone, error: TXT.tError }[s.status];
    // A finished session shows what Claude said, on both lines (the name stays in the tooltip and the notification).
    if (s.status === 'done' && s.summary) show('done', s.summary, '', title + ' · ' + who, s.agent);
    else show(s.status, title, who, '', s.agent);
    if (extras.jump) onToastClick(() => jump(s));
  };
  // Raise the window of a session (Claude Desktop, or the terminal that shows its folder).
  const jump = async (s) => {
    let r = {};
    try { r = await (await fetch('/ui/jump', { method: 'POST', body: JSON.stringify({ host: s.host, id: s.id }) })).json(); } catch (e) { r = { error: String(e) }; }
    if (r.error) show('error', TXT.tNoWin, TXT.tNoWinSub, r.error, null, 5000, true);
  };
  // A newer release: one toast per version (remembered), and a row in the panel until the app is updated.
  const detectUpdate = () => {
    const u = extras.update;
    if (!u) return;
    let seenV = '';
    try { seenV = localStorage.getItem('agentchi.updateSeen') || ''; } catch (e) { /* storage may be off */ }
    if (seenV === u.version) return;
    try { localStorage.setItem('agentchi.updateSeen', u.version); } catch (e) { /* ignore */ }
    show('remind', TXT.tUpdate(u.version), TXT.tUpdateSub, '', null, 15000);
    onToastClick(openUpdate);
  };
  const checkUpdate = async () => {
    checked = 'busy'; settingsKey = ''; renderSettings();
    let r = {};
    try { r = await (await fetch('/ui/update/check', { method: 'POST' })).json(); } catch (e) { r = { error: String(e) }; }
    checked = r.error ? 'failed' : r.update ? '' : 'latest';
    if (!r.error) extras.update = r.update;
    settingsKey = ''; renderSettings();
  };
  // [Check for updates] in Settings: the button says how the check went, and downloads when there is a newer one.
  const versionRow = () => {
    $('l-ver').parentElement.hidden = !extras.version;
    $('l-ver').textContent = TXT.version(extras.version);
    const g = $('g-ver');
    g.replaceChildren();
    if (!extras.canCheck) return;
    const u = extras.update;
    const b = el('button', 'ctl', checked === 'busy' ? TXT.checking : u ? TXT.get(u.version) : checked === 'latest' ? TXT.latest : checked === 'failed' ? TXT.checkFail : TXT.check);
    b.type = 'button';
    b.disabled = checked === 'busy';
    if (u) b.setAttribute('aria-pressed', 'true');
    b.addEventListener('click', (e) => { e.stopPropagation(); if (u) openUpdate(); else checkUpdate(); });
    g.append(b);
  };
  const openUpdate = () => fetch('/ui/update/open', { method: 'POST' }).catch(() => {});
  const chipsEl = $('chips');
  const show = (kind, title, sub, tip, agent, ms = 6000, silent = false, chips = null) => {
    if (!silent) play(kind === 'need' || kind === 'done' || kind === 'error' ? kind : kind === 'remind' ? 'remind' : 'done');
    chipsEl.replaceChildren();
    for (const [label, fn] of chips || []) { // buttons under the toast: one tap answers and closes it
      const b = el('button', 'ctl', label);
      b.type = 'button';
      b.addEventListener('click', (e) => { e.stopPropagation(); hideToast(); fn(); });
      chipsEl.append(b);
    }
    chipsEl.hidden = !chips;
    toast.className = 'tt tt-' + kind + (sub ? '' : ' tt-one');
    toast.title = tip || '';
    $('tt-title').replaceChildren(...(agent ? [agTag(agent)] : []), title);
    $('tt-title').style.color = COLOR[kind];
    $('tt-sub').textContent = sub;
    toast.hidden = false;
    requestAnimationFrame(fitWindow);
    toastAct = null; // the caller may set it right after: a click on the toast then does that
    toast.classList.remove('tt-act');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(hideToast, ms);
  };
  const onToastClick = (fn) => { toastAct = fn; toast.classList.add('tt-act'); };
  const hideToast = () => { clearTimeout(toastTimer); toast.hidden = true; chipsEl.hidden = true; chipsEl.replaceChildren(); requestAnimationFrame(fitWindow); };
  toast.addEventListener('click', () => { const fn = toastAct; hideToast(); if (fn) fn(); });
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

  // Sunglasses on a passing test, and the lunch / leave reminders the app sends.
  let remindSeq = null;
  const detectMoods = (first) => {
    const want = snap.sessions.some((s) => s.glasses);
    if (setGlasses(want, first)) {
      if (!gRaf) gRaf = requestAnimationFrame(drawGlasses);
      if (want && !first && moods().testToast) {
        const s = snap.sessions.filter((x) => x.glasses).sort((a, b) => Date.parse(b.turn || 0) - Date.parse(a.turn || 0))[0];
        show('done', TXT.tTest, (s.name || s.id.slice(0, 8)) + ' · ' + s.host);
      }
    }
    const r = snap.remind || { seq: 0 };
    if (remindSeq !== null && r.seq !== remindSeq && r.title) {
      show('remind', r.title, r.sub, '', null, 15000);
      if (!fxActive && (real === 'sleep' || real === 'hungry')) { // Mochi perks up for a moment, unless something more important shows
        clearTimeout(animTimer);
        run([['wake', len('wake')], ['idle_happy', 3000], ['sleep', null]]);
      }
    }
    remindSeq = r.seq;
  };

  // The real whip: a toast when Claude got a Hurry (once per delivery).
  let whipSeq = null;
  const detectWhip = () => {
    const w = snap.whip || { seq: 0 };
    if (whipSeq !== null && w.seq !== whipSeq && w.level) show('done', TXT.tHurry(w.level), '', '', null, 4000, true);
    whipSeq = w.seq;
  };

  // ---- v0.9 care: quota, a full belly, tiny Mochis for subagents, stretch and water reminders ----
  const hhmm = (iso) => { const d = new Date(iso); return pad2(d.getHours()) + ':' + pad2(d.getMinutes()); };
  const effTop = () => (snap.top === 'error' && snap.exhausted ? 'exhausted' : snap.top);

  // Tiny Mochis (16x16 frames, drawn at the pet's scale): pop in, work, then wave and pop out. At most 3, then "+N".
  const MINI = { pop: ['mini_pop', 4, 80], work: ['mini_working', 4, 150], wave: ['mini_wave', 4, 120] };
  const minisEl = $('minis'), mini = new Map(); // agent id -> { el, timer }
  const playMini = (m, [strip, n, ms], opt = {}) => { // frames by timer: loop, play once (then onEnd), or backwards
    clearInterval(m.timer);
    let i = opt.reverse ? n - 1 : 0;
    const draw = () => { m.el.style.backgroundImage = 'url(assets/themes/' + theme + '/pet/' + strip + '.png)'; m.el.style.backgroundPositionX = 'calc(var(--s) * 16px * ' + -i + ')'; };
    draw();
    m.timer = setInterval(() => {
      i += opt.reverse ? -1 : 1;
      if (i < 0 || i >= n) {
        if (opt.loop) i = 0;
        else { clearInterval(m.timer); if (opt.onEnd) opt.onEnd(); return; }
      }
      draw();
    }, ms);
  };
  const miniIn = (id) => {
    const m = { el: el('i', 'mn'), timer: 0, leaving: false };
    mini.set(id, m);
    minisEl.prepend(m.el);
    play('pop');
    playMini(m, MINI.pop, { onEnd: () => playMini(m, MINI.work, { loop: true }) });
    requestAnimationFrame(fitWindow);
  };
  const miniOut = (id) => {
    const m = mini.get(id);
    if (!m || m.leaving) return;
    m.leaving = true;
    playMini(m, MINI.wave, { onEnd: () => { play('pop'); playMini(m, MINI.pop, { reverse: true, onEnd: () => { m.el.remove(); mini.delete(id); renderMore(); requestAnimationFrame(fitWindow); } }); } });
  };
  let moreN = 0;
  const renderMore = () => {
    let e = $('mn-more');
    if (moreN > 0 && !e) { e = el('i', 'mn-more'); e.id = 'mn-more'; minisEl.append(e); }
    if (e) { e.textContent = '+' + moreN; e.hidden = moreN <= 0; }
  };
  const syncMinis = () => {
    const ids = snap.sessions.flatMap((x) => x.subagents || []);
    const show = ids.slice(0, 3);
    moreN = ids.length - show.length;
    for (const id of [...mini.keys()]) if (!show.includes(id)) miniOut(id);
    for (const id of show) if (!mini.has(id)) miniIn(id);
    renderMore();
  };

  // Quota: the exhausted pose shows the time the quota is back; a low quota gets the battery bubble and one toast per window.
  const lim = $('lim');
  const detectQuota = () => {
    const sess = snap.sessions.find((x) => x.exhausted && x.until);
    lim.hidden = !(real === 'exhausted' && sess) || !panel.hidden;
    if (!lim.hidden) lim.textContent = TXT.resets(hhmm(sess.until));
    const th = moods().lowQuota, q = snap.quota;
    let low = null;
    if (th && q && !snap.exhausted) {
      for (const [name, w] of [['fiveHour', q.fiveHour], ['sevenDay', q.sevenDay]]) {
        if (w && 100 - w.used <= th && (!low || w.used > low.used)) low = { name, ...w };
      }
    }
    const was = care.low;
    care.low = !!low;
    if (low) {
      const key = low.name + low.resetsAt;
      if (!care.lowFor.has(key)) { // once per window and reset time; the first look after a start counts too
        care.lowFor.add(key);
        show('need', TXT.tLow(Math.max(0, Math.round(100 - low.used))), TXT.tLowSub(hhmm(low.resetsAt)), '', null, 8000);
      }
    }
    if (was !== care.low) showBubble(anim);
  };

  // Compaction: the pet gets full, then burps once when Claude is done (the toast reminds you to repeat the key points).
  const detectCompact = () => {
    const now = new Map(snap.sessions.map((x) => [x.host + '/' + x.id, x.burps || 0]));
    if (care.burps) {
      let burped = false;
      for (const [k, n] of now) if (n > (care.burps.get(k) || 0)) burped = true;
      if (burped) {
        show('done', TXT.tBurp, TXT.tBurpSub, '', null, 7000, true);
        play('burp');
        if (!fxActive && !PRIO.has(real)) { clearTimeout(animTimer); run([['burp', len('burp')], [baseAnim(), null]]); }
      }
    }
    care.burps = now;
  };

  // Stretch and water reminders. "Working" means events within the last 10 minutes; a gap that long ends the streak.
  const ACTIVE_MS = 10 * 60000;
  const detectCareTimers = () => {
    const now = Date.now(), la = Date.parse(snap.lastActive || 0) || 0;
    if (!la) return;
    if (!care.streakStart) care.streakStart = la;
    if (care.seenActive && la !== care.seenActive && la - care.seenActive >= ACTIVE_MS) care.streakStart = la;
    care.seenActive = la;
    const active = now - la < ACTIVE_MS || snap.sessions.some((x) => x.status === 'working');
    if (!active) { care.streakStart = 0; return; } // the break happened by itself
    const bm = moods().break;
    if (bm && care.breakFor !== care.streakStart && now - care.streakStart >= bm * 60000 && now >= care.breakSnooze) {
      care.breakFor = care.streakStart;
      const done = () => { care.streakStart = Date.now(); care.breakFor = 0; };
      const later = () => { care.breakFor = 0; care.breakSnooze = Date.now() + 15 * 60000; };
      show('remind', TXT.tBreak, '', '', null, 30000, false, [[TXT.chipDone, done], [TXT.chipLater, later]]);
      if (!fxActive && !PRIO.has(real)) { clearTimeout(animTimer); run([['stretch', 3 * len('stretch')], [baseAnim(), null]]); }
    }
    const wm = moods().water;
    if (wm && !care.water && now - care.lastWater >= wm * 60000 && now >= care.waterSnooze) {
      care.water = true; care.waterSince = now;
      showBubble(anim);
      const drank = () => {
        care.water = false; care.lastWater = Date.now(); showBubble(anim);
        play('gulp');
        if (!fxActive && !PRIO.has(real)) { clearTimeout(animTimer); run([['drink', len('drink')], [baseAnim(), null]]); }
      };
      const later = () => { care.water = false; care.waterSnooze = Date.now() + 10 * 60000; showBubble(anim); };
      show('remind', TXT.tWater, '', '', null, 30000, false, [[TXT.chipDrank, drank], [TXT.chipLater, later]]);
    }
    if (care.water && now - care.waterSince > 5 * 60000) { care.water = false; care.waterSnooze = now + 10 * 60000; showBubble(anim); } // nobody answered
  };

  // ---- v0.10: confetti on a commit or push, the night owl, an overloaded machine, notes handed back ----
  // One steady pose after a one-shot: back to what the state shows now.
  const playOnce = (name, then) => { clearTimeout(animTimer); run([[name, len(name)], [then || steady(), null]]); };
  const calm = () => !fxActive && !dragging && !PRIO.has(real) && !quitTimer && !quitSent; // need and error always win
  const confEl = $('conf');
  let confTimer = 0;
  const confetti = () => { // the paper layer: 8 frames of 100 ms on top of the pet (themes/mochi/ui/fx_confetti.png)
    confEl.hidden = false; confEl.className = ''; void confEl.offsetWidth; confEl.className = 'go';
    clearTimeout(confTimer);
    confTimer = setTimeout(() => { confEl.hidden = true; confEl.className = ''; }, len('confetti') + 100);
  };
  const detectCheers = () => {
    const now = new Map(snap.sessions.map((x) => [x.host + '/' + x.id, x.cheers || 0]));
    if (care.cheers) {
      let kind = '', who = null;
      for (const x of snap.sessions) if ((x.cheers || 0) > (care.cheers.get(x.host + '/' + x.id) || 0)) { kind = x.cheerKind; who = x; }
      if (kind && calm()) {
        show('done', kind === 'push' ? TXT.tPush : TXT.tCommit, (who.name || who.id.slice(0, 8)) + ' · ' + who.host, '', who.agent, 4000, true);
        play('cheer');
        playOnce('confetti');
        confetti();
      }
    }
    care.cheers = now;
  };
  // Night owl: from the chosen hour to 05:00 the pet wears pyjamas (see refreshMood and workPose). While you are still working
  // it yawns once, and again every hour, with a toast to go to bed.
  const YAWN_EVERY = 60 * 60000;
  const detectNight = () => {
    if (!isNight()) { care.yawnAt = 0; return; }
    const la = Date.parse(snap.lastActive || 0) || 0;
    const busy = snap.sessions.some((x) => x.status === 'working') || Date.now() - la < 10 * 60000;
    if (!busy || (care.yawnAt && Date.now() - care.yawnAt < YAWN_EVERY) || !calm()) return;
    care.yawnAt = Date.now();
    show('remind', TXT.tNight, TXT.tNightSub, '', null, 12000, true);
    play('yawn');
    playOnce('night_yawn');
  };
  // An overloaded machine: the pet sweats for a few seconds and a toast names the program; then the heat bubble stays until it is over.
  let loadSeq = null;
  const detectLoad = () => {
    const l = snap.load || {};
    const heat = !!l.active;
    if (heat !== care.heat) { care.heat = heat; showBubble(anim); }
    if (loadSeq !== null && l.seq !== loadSeq && l.active) {
      const mb = l.value || 0, use = l.kind === 'cpu' ? Math.round(mb) + '%' : (mb >= 1024 ? num((mb / 1024).toFixed(1)) + ' GB' : Math.round(mb) + ' MB');
      show('need', l.kind === 'cpu' ? TXT.tCpu(l.pct) : TXT.tRam(l.pct), l.proc ? l.proc + ' · ' + use : '', '', null, 10000, true);
      play('heat');
      if (calm()) { clearTimeout(animTimer); run([['sweat', 4000], [steady(), null]]); }
    }
    loadSeq = l.seq || 0;
  };
  // A note the user wrote comes back, once, when its session finishes.
  let noteSeen = null;
  const detectNotes = () => {
    const now = new Map(snap.sessions.map((x) => [skey(x), x.remindSeq || 0]));
    if (noteSeen) {
      for (const x of snap.sessions) {
        if ((x.remindSeq || 0) > (noteSeen.get(skey(x)) || 0) && x.reminded) {
          show('remind', x.reminded, '', TXT.noteBy + ' · ' + (x.name || x.id.slice(0, 8)) + ' · ' + x.host, null, 15000);
          if (extras.jump) onToastClick(() => jump(x));
        }
      }
    }
    noteSeen = now;
  };

  // ---- polling ----
  const poll = async () => {
    try {
      const [res, pres, xres] = await Promise.all([
        fetch('/api/state', { cache: 'no-store' }),
        fetch('/ui/permissions', { cache: 'no-store' }).catch(() => null),
        fetch('/ui/extras', { cache: 'no-store' }).catch(() => null),
      ]);
      snap = await res.json();
      extras = xres && xres.ok ? (await xres.json()) || {} : {};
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
      loadTags(theme);
      sound = snap.sound || 'mid';
      if (document.documentElement.dataset.theme !== theme) document.documentElement.dataset.theme = theme;
      if (menuSeen !== null && snap.menu !== menuSeen) { view = 'settings'; pinned = true; hover = false; } // tray asked for the settings
      menuSeen = snap.menu;
      snap.tunnels = snap.tunnels || [];
      snap.hooks = snap.hooks || [];
      detectToast(snap.sessions);
      detectUpdate();
      detectQuota();
      detectCompact();
      detectCareTimers();
      detectCheers();
      detectLoad();
      detectNight();
      detectNotes();
      syncMinis();
      detectMoods(top === null);
      detectWhip();
      renderPerm();
      detectTunnelToast(snap.tunnels);
      if (effTop() !== top) {
        const prev = top;
        top = effTop();
        if (prev === null) { setBadge(top); setAnim(top === 'done' ? 'idle_happy' : top); }
        else transition(prev, top);
      }
      refreshMood();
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
      if (pressed && !dragging) { window._wails?.invoke('wails:drag'); stopFx(true); dragging = dragMoved = true; resume = real; clearTimeout(animTimer); setAnim('drag'); }
    } else {
      pressed = false;
      if (dragging) { dragging = false; setAnim(resume || top || 'sleep'); }
    }
  }, true);
  pet.addEventListener('click', (e) => { // click: poke, and pin or unpin the panel; with the whip in hand (or Shift) it is a hit
    if (dragMoved) { dragMoved = false; return; } // that was a drop, not a click
    if (whipOn || e.shiftKey) { hitPet(); return; }
    clearTimeout(hoverTimer);
    // Hovering already opens the panel, so a click while it is open must close it: drop hover too.
    if (hover || pinned) hover = pinned = false; else pinned = true;
    showPanel();
    if (real === 'hungry') { show('need', TXT.tHungry, TXT.tIdle(idleMin()), '', null, 3000, true); return; } // no poke, no sound
    if (real === 'poke' || fxActive) return;
    play('poke');
    const back = real;
    clearTimeout(animTimer);
    setAnim('poke');
    animTimer = setTimeout(() => setAnim(back), len('poke'));
  });
  // Shutdown: Mochi dissolves (pet_vanish, 8 frames of 90 ms), then the app quits (POST /ui/quit, webview only).
  // Clicking the pet meanwhile cancels it: the frames play backwards to the real state.
  let vFrame = 0;
  const vShow = (i) => { vFrame = i; pet.style.backgroundPositionX = 'calc(var(--pet) * ' + -i + ')'; };
  const vStep = (dir, done) => {
    quitTimer = setTimeout(() => {
      const n = vFrame + dir;
      if (n < 0 || n > 7) { quitTimer = 0; done(); return; }
      vShow(n); vStep(dir, done);
    }, 90);
  };
  const cancelQuit = () => {
    clearTimeout(quitTimer);
    reversing = true;
    vStep(-1, () => { reversing = false; pet.style.backgroundPositionX = ''; setAnim(real); });
  };
  $('quit').addEventListener('click', (e) => {
    e.stopPropagation();
    if (quitTimer || quitSent) return;
    hover = pinned = false; showPanel();
    stopFx(true); clearTimeout(animTimer);
    show('done', TXT.bye, '', '', null, 900, true);
    play('done');
    anim = 'vanish'; pet.className = 'sp p-vanish'; showBubble('vanish');
    vShow(0);
    vStep(1, () => { quitSent = true; setTimeout(() => fetch('/ui/quit', { method: 'POST' }).catch(() => { quitSent = false; cancelQuit(); }), 90); });
  });
  pet.addEventListener('click', (e) => { if (quitTimer && !reversing && !quitSent) { e.stopImmediatePropagation(); cancelQuit(); } }, true);
  $('gear').addEventListener('click', () => { // settings view of the panel and back
    view = view === 'settings' ? 'list' : 'settings';
    checked = checked === 'busy' ? checked : '';
    pinned = true;
    showPanel();
    requestAnimationFrame(fitWindow);
  });
  fitWindow();
  scheduleShape();
})();
