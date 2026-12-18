'use strict';
// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
// Componentes do design v2: doca com o botão redondo, ilustrações grandes, introdução, bolhas, animações.

(function () { try { if (new URLSearchParams(location.search).get('app') === '1') sessionStorage.setItem('qbapp', '1'); if (sessionStorage.getItem('qbapp') === '1') document.documentElement.classList.add('appmode'); } catch (e) { } })();
const sleep = ms => new Promise(r => setTimeout(r, ms));

// ---------- doca (botão redondo fixo na parte de baixo) ----------
const dock = {
  el: () => document.getElementById('dockbtn'),
  // state: off | idle | ready | run   (det = progresso determinado 0..1)
  set(o) {
    const b = this.el(), d = $('#dock'); if (!b) return;
    d.classList.toggle('hidden', !!o.hidden);
    b.className = 'dockbtn ' + (o.state || 'idle') + (o.p != null ? ' det' : '');
    b.disabled = (o.state === 'off');
    if (o.p != null) b.style.setProperty('--p', Math.max(0, Math.min(1, o.p)));
    $('#docklabel').textContent = o.label || 'Analisar';
    b.onclick = o.onclick || null;
    $('#dockinfo').replaceChildren(...(o.info ? [h('b', {}, o.info[0]), ...(o.info[1] ? [h('span', {}, o.info[1])] : [])] : []));
  },
  hide() { this.set({ hidden: true, state: 'off' }); },
};
function setBack(text, fn) { const b = $('#back'); b.hidden = !text; b.textContent = text || ''; b.onclick = fn || null; }
function setSearch(fn) { const s = $('#search'); s.hidden = !fn; s.value = ''; s.oninput = fn ? () => fn(s.value.toLowerCase()) : null; }

// ---------- ilustração grande (forma + glifo) ----------
const SHAPES = {
  circle: '<circle cx="100" cy="100" r="92"/>',
  squircle: '<rect x="14" y="22" width="172" height="156" rx="40"/>',
  octagon: '<path d="M64 10h72l54 54v72l-54 54H64L10 136V64z" stroke-linejoin="round" stroke-width="14" stroke="url(#G)"/>',
  triangle: '<path d="M100 14L186 164H14z" stroke-linejoin="round" stroke-width="22" stroke="url(#G)"/>',
};
const SHAPE_OF = { smart: 'circle', clean_sistema: 'circle', clean_mail: 'squircle', clean_lixo: 'circle', scan: 'triangle', privacy: 'octagon', startup: 'circle', maint: 'squircle', apps: 'squircle', updater: 'circle', ext: 'circle', space: 'circle', large: 'squircle', shred: 'squircle', assistant: 'circle', realtime: 'circle', net: 'circle', audit: 'squircle', quarantine: 'squircle', update: 'circle', history: 'circle', settings: 'circle', about: 'circle' };
let gid = 0;
function art(key, extraCls) {
  const a = ART[key] || ART.smart, id = 'g' + (++gid), shape = SHAPES[SHAPE_OF[key] || 'circle'].replace(/url\(#G\)/g, `url(#${id})`);
  const glyph = [...a.f.map(d => `<path d="${d}" fill="#fff" stroke="#fff" stroke-width="1" stroke-linejoin="round"/>`), ...a.s.map(d => `<path d="${d}" fill="none" stroke="${a.f.length ? 'rgba(20,70,90,.85)' : '#fff'}" stroke-width="${a.f.length ? 1.4 : 1.7}" stroke-linecap="round" stroke-linejoin="round"/>`)].join('');
  const box = h('div', { class: 'artbox' + (extraCls ? ' ' + extraCls : '') });
  box.innerHTML = `<div class="artglow"></div><div class="artbig"><svg viewBox="0 0 200 200"><defs><linearGradient id="${id}" x1="0" y1="0" x2="1" y2="1"><stop offset="0" class="s1"/><stop offset="1" class="s2"/></linearGradient><radialGradient id="${id}h" cx=".3" cy=".2" r=".7"><stop offset="0" stop-color="#fff" stop-opacity=".55"/><stop offset="1" stop-color="#fff" stop-opacity="0"/></radialGradient></defs><g fill="url(#${id})">${shape}</g><g fill="url(#${id}h)">${shape}</g><g transform="translate(58 58) scale(3.5)">${glyph}</g></svg></div>`;
  return box;
}
function miniArt(key, cls) { const b = art(key); b.classList.add(cls || 'ico'); return b.querySelector('.artbig'); }

// ---------- introdução (como nas telas do vídeo) ----------
const FEATIC = { a: ['M4 6h16', 'M4 12h16', 'M4 18h10'], b: ['M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z'], c: ['M5 12l4 4 10-10'], d: ['M12 8v5', 'M12 16h.01', 'M12 3a9 9 0 100 18 9 9 0 000-18z'] };
function intro(key, title, sub, feats, extra) {
  const left = h('div', {}, h('h1', {}, title), h('p', { class: 'sub' }, sub),
    ...feats.map((f, i) => h('div', { class: 'irow', style: `animation-delay:${.15 + i * .12}s` }, h('div', { class: 'ic' }, svg(FEATIC[f[2] || 'c'])), h('div', {}, h('b', {}, f[0]), h('span', {}, f[1])))), extra || null);
  return h('div', { class: 'intro' }, left, art(key));
}

// ---------- números animados ----------
function countUp(el, to, f, ms) {
  const t0 = performance.now(); ms = ms || 900;
  const step = t => { const k = Math.min(1, (t - t0) / ms), e = 1 - Math.pow(1 - k, 3); el.textContent = f(to * e); if (k < 1) requestAnimationFrame(step); };
  requestAnimationFrame(step);
}

// ---------- ícones de pasta/arquivo ----------
const ICON_DIR = ['M3 7a2 2 0 012-2h4l2 2h8a2 2 0 012 2v8a2 2 0 01-2 2H5a2 2 0 01-2-2z'];
const ICON_FILE = ['M7 3h7l5 5v13H7z', 'M14 3v5h5'];

// ---------- mapa de bolhas (Lupa de Espaço) ----------
// items: [{name,size,dir,path,files}] · devolve {el, hl(i,on)}; onOpen(item) ao clicar.
function bubbleMap(parent, items, onOpen, onHover) {
  const W = 520, R = 250, cx = W / 2, cy = W / 2;
  const total = items.reduce((a, i) => a + i.size, 0) || 1;
  const wrap = h('div', { class: 'bubbles' }), tip = h('div', { class: 'tip' }); wrap.append(tip);
  const ns = 'http://www.w3.org/2000/svg', s = document.createElementNS(ns, 'svg'); s.setAttribute('viewBox', `0 0 ${W} ${W}`);
  const mk = (t, a) => { const e = document.createElementNS(ns, t); for (const k in a) e.setAttribute(k, a[k]); return e; };
  s.append(mk('circle', { cx, cy, r: R, fill: 'rgba(255,255,255,.06)', stroke: 'rgba(255,255,255,.28)', 'stroke-width': 4 }));
  const inner = R * 0.3; // círculo central = pasta atual
  const top = items.filter(i => i.size > 0).slice(0, 22);
  const maxS = Math.max(1, ...top.map(i => i.size));
  const placed = [], nodes = [];
  const rOf = sz => Math.max(11, Math.min(R * 0.29, R * 0.29 * Math.sqrt(sz / maxS)));
  top.forEach((it, idx) => {
    let r = rOf(it.size), best = null;
    for (let tries = 0; tries < 4 && !best; tries++, r *= 0.82) {
      const lo = inner + r + 6, hi = R - r - 6; if (hi < lo) continue;
      const mid = (lo + hi) / 2, base = idx * 137.508;
      for (let k = 0; k <= (hi - lo) && !best; k += 6) for (const sg of [1, -1]) {
        const rad = mid + sg * k * 0.5; if (rad < lo || rad > hi) continue;
        for (let a = 0; a < 360; a += 5) {
          const ang = (base + a) * Math.PI / 180, x = cx + Math.cos(ang) * rad, y = cy + Math.sin(ang) * rad;
          if (placed.every(p => Math.hypot(p.x - x, p.y - y) >= p.r + r + 4)) { best = { x, y, r }; break; }
        }
        if (best) break;
      }
    }
    if (!best) return;
    placed.push(best);
    const g = mk('g', { class: 'bub' }); g.style.animationDelay = `${idx * 45}ms,${idx * 600}ms`;
    g.append(mk('circle', { class: 'b', cx: best.x, cy: best.y, r: best.r }));
    const ic = best.r * 1.0, sc = ic / 24;
    const gi = mk('g', { transform: `translate(${best.x - ic / 2} ${best.y - ic / 2}) scale(${sc})`, fill: 'none', stroke: '#fff', 'stroke-width': 1.6, 'stroke-linecap': 'round', 'stroke-linejoin': 'round', opacity: .9 });
    (it.dir ? ICON_DIR : ICON_FILE).forEach(d => gi.append(mk('path', { d })));
    g.append(gi);
    if (best.r > 30) { const t = mk('text', { x: best.x, y: best.y + best.r * 0.72 }); t.textContent = it.name.length > 14 ? it.name.slice(0, 13) + '…' : it.name; g.append(t); }
    const show = e => { const b = wrap.getBoundingClientRect(); tip.replaceChildren(h('b', {}, it.name), h('span', {}, fmt(it.size) + (it.dir ? ' · pasta' : ' · arquivo'))); tip.style.left = Math.min(b.width - 160, e.clientX - b.left + 14) + 'px'; tip.style.top = (e.clientY - b.top + 10) + 'px'; tip.style.opacity = 1; };
    g.addEventListener('mousemove', show); g.addEventListener('mouseenter', () => onHover && onHover(idx, true));
    g.addEventListener('mouseleave', () => { tip.style.opacity = 0; onHover && onHover(idx, false); });
    g.addEventListener('click', () => it.dir && onOpen(it));
    s.append(g); nodes[idx] = g;
  });
  // centro: pasta atual
  const cg = mk('g', { class: 'bub' }); cg.style.animationDelay = '0ms,0ms';
  cg.append(mk('circle', { cx, cy, r: inner, fill: 'rgba(255,255,255,.18)', stroke: 'rgba(255,255,255,.7)', 'stroke-width': 3 }));
  const fi = mk('g', { transform: `translate(${cx - 36} ${cy - 46}) scale(3)`, fill: 'rgba(255,255,255,.9)', stroke: 'rgba(40,90,120,.5)', 'stroke-width': .6, 'stroke-linejoin': 'round' });
  ICON_DIR.forEach(d => fi.append(mk('path', { d }))); cg.append(fi);
  const t1 = mk('text', { x: cx, y: cy + 38, class: 'tc1' }); t1.textContent = parent.name.length > 18 ? parent.name.slice(0, 17) + '…' : parent.name;
  const t2 = mk('text', { x: cx, y: cy + 58, class: 'tc2' }); t2.textContent = fmt(total);
  cg.append(t1, t2); s.append(cg);
  wrap.append(s);
  return { el: wrap, hl: (i, on) => nodes[i] && nodes[i].classList.toggle('hl', on) };
}

// ---------- sons (Web Audio, sintetizados; sem arquivos) ----------
const sfx = (() => {
  let ctx = null, on = true;
  try { on = localStorage.getItem('qbsound') !== '0'; } catch (e) { }
  const C = () => { if (!ctx) { const A = window.AudioContext || window.webkitAudioContext; if (!A) return null; try { ctx = new A(); } catch (e) { return null; } } if (ctx.state === 'suspended') ctx.resume().catch(() => { }); return ctx; };
  // [freq, início, duração, tipo, volume, freq final]
  const S = {
    click: [[1100, 0, .04, 'sine', .05, 800]],
    tick: [[1500, 0, .025, 'triangle', .035, 1800]],
    start: [[392, 0, .09, 'sine', .08], [523, .08, .09, 'sine', .08], [659, .16, .14, 'sine', .08]],
    ok: [[523, 0, .12, 'sine', .09], [659, .1, .12, 'sine', .09], [784, .2, .12, 'sine', .09], [1047, .3, .3, 'sine', .09]],
    clean: [[300, 0, .35, 'triangle', .08, 900], [900, .3, .25, 'sine', .07, 1400]],
    warn: [[660, 0, .14, 'triangle', .1], [520, .16, .2, 'triangle', .1]],
    alert: [[880, 0, .13, 'square', .05], [660, .15, .13, 'square', .05], [880, .3, .13, 'square', .05], [660, .45, .2, 'square', .05]],
    pop: [[500, 0, .06, 'sine', .05, 900]],
    error: [[220, 0, .25, 'sawtooth', .05, 140]],
  };
  const play = n => {
    if (!on || !S[n]) return; const c = C(); if (!c) return;
    const t = c.currentTime;
    S[n].forEach(([f, s, d, ty, v, f2]) => {
      const o = c.createOscillator(), g = c.createGain();
      o.type = ty; o.frequency.setValueAtTime(f, t + s); if (f2) o.frequency.exponentialRampToValueAtTime(f2, t + s + d);
      g.gain.setValueAtTime(0.0001, t + s); g.gain.exponentialRampToValueAtTime(v, t + s + 0.01); g.gain.exponentialRampToValueAtTime(0.0001, t + s + d);
      o.connect(g); g.connect(c.destination); o.start(t + s); o.stop(t + s + d + 0.02);
    });
  };
  return { play, get on() { return on; }, toggle() { on = !on; try { localStorage.setItem('qbsound', on ? '1' : '0'); } catch (e) { } if (on) play('ok'); return on; } };
})();
document.addEventListener('click', e => { if (e.target.closest && e.target.closest('button,.nav,.fl,.cbtn') && !e.target.closest('#snd,#dockbtn')) sfx.play('click'); }, true);

// ---------- scanner 3D (canvas): globo de pontos, malha, plano de varredura e satélites ----------
function globe3d(cv, opt) {
  opt = opt || {};
  const dpr = Math.min(2, window.devicePixelRatio || 1), W = opt.size || 340;
  cv.width = W * dpr; cv.height = W * dpr; cv.style.width = W + 'px'; cv.style.height = W + 'px';
  const g = cv.getContext('2d'); g.scale(dpr, dpr);
  const still = window.matchMedia && matchMedia('(prefers-reduced-motion: reduce)').matches;
  const N = 220, P = [];
  for (let i = 0; i < N; i++) { const y = 1 - 2 * (i + .5) / N, r = Math.sqrt(1 - y * y), th = i * 2.39996323; P.push([Math.cos(th) * r, y, Math.sin(th) * r]); }
  const E = []; for (let i = 0; i < N; i++) for (let j = i + 1; j < N; j++) { const dx = P[i][0] - P[j][0], dy = P[i][1] - P[j][1], dz = P[i][2] - P[j][2]; if (dx * dx + dy * dy + dz * dz < .19) E.push([i, j]); }
  const cs = getComputedStyle(document.body); const o1 = (cs.getPropertyValue('--o1') || '').trim() || '#7ff0d0';
  const R = W * .36, cx = W / 2, cy = W / 2, tilt = .42, ct = Math.cos(tilt), st = Math.sin(tilt);
  const rot = (p, a) => { const x = p[0] * Math.cos(a) + p[2] * Math.sin(a), z = -p[0] * Math.sin(a) + p[2] * Math.cos(a); const y = p[1] * ct - z * st, z2 = p[1] * st + z * ct; return [x, y, z2]; };
  const proj = q => { const k = 2.4 / (2.4 - q[2]); return [cx + q[0] * R * k, cy + q[1] * R * k, k]; };
  let raf = 0, alive = true, hot = opt.danger ? 1 : 0;
  const rgba = (a) => { g.globalAlpha = a; };
  function frame(t) {
    if (!alive) return; if (!cv.isConnected) { alive = false; return; }
    g.clearRect(0, 0, W, W);
    const a = still ? .6 : t * .00055, scan = Math.sin(t * .0016) * .92;
    const gl = g.createRadialGradient(cx, cy, R * .1, cx, cy, R * 1.5); gl.addColorStop(0, o1); gl.addColorStop(1, 'rgba(0,0,0,0)');
    g.globalAlpha = .16; g.fillStyle = gl; g.fillRect(0, 0, W, W);
    const Q = P.map(p => rot(p, a)), X = Q.map(proj);
    g.lineWidth = 1; g.strokeStyle = o1;
    for (const [i, j] of E) { const z = (Q[i][2] + Q[j][2]) / 2; g.globalAlpha = .06 + .26 * (z + 1) / 2; g.beginPath(); g.moveTo(X[i][0], X[i][1]); g.lineTo(X[j][0], X[j][1]); g.stroke(); }
    g.fillStyle = o1;
    for (let i = 0; i < N; i++) {
      const z = (Q[i][2] + 1) / 2, near = Math.abs(P[i][1] - scan) < .09; // ponto atingido pelo plano
      g.globalAlpha = near ? 1 : .22 + .7 * z; g.fillStyle = near ? '#fff' : o1;
      g.beginPath(); g.arc(X[i][0], X[i][1], (near ? 3.2 : 1.1 + 1.5 * z) * X[i][2] * .8, 0, 6.2832); g.fill();
    }
    // anel do plano de varredura
    const ry = scan, rr = Math.sqrt(Math.max(0, 1 - ry * ry)); g.beginPath();
    for (let k = 0; k <= 64; k++) { const th = k / 64 * 6.2832, q = rot([Math.cos(th) * rr, ry, Math.sin(th) * rr], a), p = proj(q); k ? g.lineTo(p[0], p[1]) : g.moveTo(p[0], p[1]); }
    g.globalAlpha = .9; g.strokeStyle = '#fff'; g.lineWidth = 1.6; g.stroke();
    // satélites com rastro
    for (let s = 0; s < 3; s++) {
      for (let tr = 0; tr < 14; tr++) {
        const th = t * (.0011 + s * .0004) - tr * .06 + s * 2.1, inc = .5 + s * .55;
        const p0 = [Math.cos(th) * 1.28, Math.sin(th) * 1.28 * Math.sin(inc), Math.sin(th) * 1.28 * Math.cos(inc)], p = proj(rot(p0, a * .4));
        g.globalAlpha = (1 - tr / 14) * .9; g.fillStyle = s === 0 && hot ? '#ff6b6b' : '#fff'; g.beginPath(); g.arc(p[0], p[1], (3.4 - tr * .2) * Math.max(.4, p[2] * .7), 0, 6.2832); g.fill();
      }
    }
    g.globalAlpha = 1;
    if (!still) raf = requestAnimationFrame(frame);
  }
  raf = requestAnimationFrame(frame);
  return { stop() { alive = false; cancelAnimationFrame(raf); }, danger(on) { hot = on ? 1 : 0; } };
}

// ---------- ordenação das listas ----------
const SORT_ALL = [['size-', 'Maior tamanho'], ['size+', 'Menor tamanho'], ['name+', 'Nome A–Z'], ['name-', 'Nome Z–A'], ['date-', 'Mais recente'], ['date+', 'Mais antigo'], ['path+', 'Caminho A–Z']];
function sortSel(keys, cur, on) {
  return h('label', { class: 'sortbox' }, 'Ordenar: ', h('select', { class: 'sortsel', 'aria-label': 'Ordenar lista', onchange: e => on(e.target.value) },
    ...SORT_ALL.filter(o => keys.includes(o[0])).map(o => h('option', { value: o[0], selected: o[0] === cur }, o[1]))));
}
// cmpFor('size-', x => ({size, name, date, path})) -> comparador para Array.sort
function cmpFor(ord, get) {
  const k = ord.slice(0, -1), d = ord.endsWith('+') ? 1 : -1;
  return (a, b) => {
    const x = get(a), y = get(b);
    const r = (k === 'name' || k === 'path') ? String(x[k] || '').localeCompare(String(y[k] || ''), 'pt-BR', { numeric: true, sensitivity: 'base' }) : (x[k] || 0) - (y[k] || 0);
    return r * d;
  };
}
const baseName = p => String(p || '').split(/[\\/]/).filter(Boolean).pop() || String(p || '');

// ---------- temas de cor ----------
const SKINS = [['auto', 'Automático (uma cor por página)'], ['verde', 'Verde'], ['azul', 'Azul'], ['roxo', 'Roxo'], ['laranja', 'Laranja'], ['rosa', 'Rosa'], ['vermelho', 'Vermelho'], ['grafite', 'Grafite (escuro)']];
function applySkin(k) {
  if (!SKINS.some(s => s[0] === k)) k = 'auto';
  if (k === 'auto') delete document.documentElement.dataset.skin; else document.documentElement.dataset.skin = k;
  try { localStorage.setItem('qbskin', k); } catch (e) { }
}
function skinMenu(anchor) {
  const old = document.getElementById('skinmenu'); if (old) { old.remove(); return; }
  let cur = 'auto'; try { cur = localStorage.getItem('qbskin') || 'auto'; } catch (e) { }
  const m = h('div', { id: 'skinmenu', class: 'skinmenu', role: 'menu' }, h('b', {}, 'Tema de cor'),
    ...SKINS.map(([k, t]) => h('button', { class: 'skinopt' + (k === cur ? ' on' : ''), role: 'menuitem', onclick: () => { applySkin(k); sfx.play('pop'); m.remove(); } }, h('i', { class: 'skdot sk-' + k }), t)));
  document.body.append(m);
  const close = e => { if (!m.contains(e.target) && e.target !== anchor) { m.remove(); document.removeEventListener('click', close, true); } };
  setTimeout(() => document.addEventListener('click', close, true), 0);
}
try { applySkin(localStorage.getItem('qbskin') || 'auto'); } catch (e) { }
