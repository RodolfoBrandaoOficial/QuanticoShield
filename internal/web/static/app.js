'use strict';
// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
const $ = (s, r = document) => r.querySelector(s);
const NS = 'http://www.w3.org/2000/svg';
function h(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (k === 'class') e.className = v;
    else if (k === 'style') { for (const d of String(v).split(';')) { const i = d.indexOf(':'); if (i > 0) e.style.setProperty(d.slice(0, i).trim(), d.slice(i + 1).trim()); } }
    else if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (v !== false && v != null) e.setAttribute(k, v);
  }
  for (const c of kids.flat()) if (c != null && c !== false) e.append(c.nodeType ? c : document.createTextNode(String(c)));
  return e;
}
function svg(paths, cls) {
  const s = document.createElementNS(NS, 'svg');
  s.setAttribute('viewBox', '0 0 24 24'); if (cls) s.setAttribute('class', cls);
  for (const d of paths) { const p = document.createElementNS(NS, 'path'); p.setAttribute('d', d); s.append(p); }
  return s;
}
const IC = {
  smart: ['M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z', 'M9 12l2 2 4-4'],
  scan: ['M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z', 'M12 8v5', 'M12 16h.01'],
  realtime: ['M3 12h4l3-8 4 16 3-8h4'],
  net: ['M12 3a9 9 0 100 18 9 9 0 000-18z', 'M3 12h18', 'M12 3c3 3 3 15 0 18', 'M12 3c-3 3-3 15 0 18'],
  audit: ['M4 5h16v14H4z', 'M8 10l2 2-2 2', 'M13 14h3'],
  quarantine: ['M4 8h16v12H4z', 'M3 4h18v4H3z', 'M10 13h4'],
  update: ['M20 12a8 8 0 10-2.5 5.8', 'M20 5v7h-7'],
  history: ['M12 8v4l3 2', 'M3 12a9 9 0 109-9 9 9 0 00-7 3.5', 'M3 4v4h4'],
  assistant: ['M12 3l1.8 4.6L18 9l-4.2 1.4L12 15l-1.8-4.6L6 9l4.2-1.4z', 'M18 15l.8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8z'],
  clean_sistema: ['M4 20h16', 'M9 20V9l6-5 2 2-5 6', 'M14 14l4 6'],
  clean_mail: ['M3 6h18v12H3z', 'M3 7l9 6 9-6'],
  clean_lixo: ['M5 7h14', 'M9 7V4h6v3', 'M7 7l1 13h8l1-13', 'M10 11v6', 'M14 11v6'],
  privacy: ['M12 3a4 4 0 014 4v2H8V7a4 4 0 014-4z', 'M6 9h12v11H6z', 'M12 13v3'],
  startup: ['M13 3L5 14h6l-1 7 8-11h-6z'],
  maint: ['M14.7 6.3a4 4 0 00-5.4 5.4L4 17l3 3 5.3-5.3a4 4 0 005.4-5.4l-2.4 2.4-2.6-.6-.6-2.6z'],
  apps: ['M4 4h7v7H4z', 'M13 4h7v7h-7z', 'M4 13h7v7H4z', 'M16.5 13v7', 'M13 16.5h7'],
  updater: ['M20 12a8 8 0 10-2.5 5.8', 'M20 5v7h-7'],
  ext: ['M10 4h4v3a2 2 0 104 0V4h2v6h-3a2 2 0 100 4h3v6h-6v-3a2 2 0 10-4 0v3H4v-6h3a2 2 0 100-4H4V4z'],
  space: ['M11 4a7 7 0 100 14 7 7 0 000-14z', 'M16 16l5 5', 'M11 8v3l2 2'],
  large: ['M4 5h16v14H4z', 'M4 10h16', 'M8 14h5'],
  shred: ['M4 4h16v8H4z', 'M6 15v5', 'M10 15v3', 'M14 15v5', 'M18 15v3'],
  about: ['M12 21a9 9 0 100-18 9 9 0 000 18z', 'M12 11v5', 'M12 7.5v.01'],
  settings: ['M12 15a3 3 0 100-6 3 3 0 000 6z', 'M19 12l2-1-2-4-2 1-2-1-1-2h-4l-1 2-2 1-2-1-2 4 2 1v2l-2 1 2 4 2-1 2 1 1 2h4l1-2 2-1 2 1 2-4-2-1z'],
};
const NAV = [
  ['smart', 'Análise Inteligente', null],
  ['assistant', 'Assistente'],
  ['Limpeza'],
  ['clean_sistema', 'Sistema'], ['clean_mail', 'Anexos do Mail'], ['clean_lixo', 'Lixeira'],
  ['Proteção'],
  ['scan', 'Remoção de Malware'], ['realtime', 'Tempo Real'], ['quarantine', 'Quarentena'], ['privacy', 'Privacidade'],
  ...PERF_NAV,
  ['Velocidade'],
  ['startup', 'Otimização'], ['maint', 'Manutenção'],
  ['Aplicativos'],
  ['apps', 'Desinstalador'], ['updater', 'Atualizador'], ['ext', 'Extensões'],
  ['Arquivos'],
  ['space', 'Lupa de Espaço'], ['large', 'Fundo do Baú'], ['shred', 'Triturador'],
  ['Sistema'],
  ['net', 'Rede'], ['audit', 'Auditoria (SSH, processos)'],
  ['Mais'],
  ['update', 'Bases de Vírus'], ['history', 'Histórico'], ...PERF_NAV_MORE, ['settings', 'Configurações'], ['about', 'Sobre'],
];
const TITLE = Object.fromEntries(NAV.filter(n => n[1]).map(n => [n[0], n[1]]));

async function api(path, body) {
  const o = body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const r = await fetch('/api/' + path, o);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || r.statusText);
  return j;
}
function toast(t) { const d = h('div', {}, t); $('#toast').append(d); setTimeout(() => d.remove(), 5000); }
const fmt = n => n >= 1e9 ? (n / 1e9).toFixed(1) + ' GB' : n >= 1e6 ? (n / 1e6).toFixed(1) + ' MB' : n >= 1e3 ? (n / 1e3).toFixed(0) + ' KB' : n + ' B';
const dt = s => { const d = new Date(s); return isNaN(d) || d.getFullYear() < 2000 ? '—' : d.toLocaleString('pt-BR'); };
const tag = (s, t) => h('span', { class: 'tag t-' + s }, t || s);

let page = 'smart', timer = null, st = null;
function go(p) {
  page = p; clearInterval(timer); timer = null; smartAbort = true;
  document.body.dataset.theme = p;
  $('#crumb').textContent = TITLE[p] || '';
  document.querySelectorAll('.nav').forEach(n => n.classList.toggle('on', n.dataset.p === p));
  setBack(null); setSearch(null); dock.hide();
  const v = $('#view'); v.replaceChildren(); v.style.animation = 'none'; void v.offsetWidth; v.style.animation = '';
  VIEWS[p]();
}
let smartAbort = false;
let PREFS = {};
function buildNav() {
  const nav = $('#nav'), hid = new Set((PREFS && PREFS.hidden_pages) || []);
  nav.replaceChildren();
  // esconde telas escolhidas e cabeçalhos de grupo que ficariam vazios
  const vis = NAV.filter((n, i) => {
    if (n[1]) return !hid.has(n[0]);
    for (let j = i + 1; j < NAV.length && NAV[j][1]; j++) if (!hid.has(NAV[j][0])) return true;
    return false;
  });
  for (const n of vis) {
    if (!n[1]) { nav.append(h('div', { class: 'grp' }, n[0])); continue; }
    nav.append(h('button', { class: 'nav' + (n[0] === page ? ' on' : ''), 'data-p': n[0], onclick: () => go(n[0]) }, svg(IC[n[0]]), h('span', {}, n[1]), n[0] === 'audit' ? h('b', { class: 'badge', id: 'b-audit', hidden: true }) : null, n[0] === 'space' ? h('b', { class: 'meta', id: 'm-space' }) : null));
  }
}
function rebuildNav() { buildNav(); }
const shield = () => svg(['M12 2.5l8.5 3.2v6.3c0 5.2-3.6 8.6-8.5 9.9-4.9-1.3-8.5-4.7-8.5-9.9V5.7z'].concat(['M8.3 12.2l2.6 2.6 4.9-5.4']), '');
const ART = {
  smart:    { f: ['M12 2.5l8.5 3.2v6.3c0 5.2-3.6 8.6-8.5 9.9-4.9-1.3-8.5-4.7-8.5-9.9V5.7z'], s: ['M8.3 12.2l2.6 2.6 4.9-5.4'] },
  realtime: { f: ['M12 2.5l8.5 3.2v6.3c0 5.2-3.6 8.6-8.5 9.9-4.9-1.3-8.5-4.7-8.5-9.9V5.7z'], s: ['M6 12h3l1.6-4 2.8 8 1.6-4H18'] },
  scan:     { f: [], s: ['M3.5 10.5a7 7 0 1014 0 7 7 0 10-14 0', 'M15.6 15.6L21 21', 'M7.5 10.5l2 2 3.6-3.8'] },
  quarantine: { f: ['M4 8.5h16V20H4z'], s: ['M3 4h18v4.5H3z', 'M10 13.5h4'] },
  net:      { f: [], s: ['M3 12a9 9 0 1018 0 9 9 0 10-18 0', 'M3 12h18', 'M12 3c3.2 3 3.2 15 0 18', 'M12 3c-3.2 3-3.2 15 0 18'] },
  audit:    { f: ['M3.5 5h17v14h-17z'], s: ['M7 10l2.5 2L7 14', 'M12 14.5h4.5'] },
  update:   { f: ['M7 18a4.5 4.5 0 01-.6-8.96A6 6 0 0118 9.5 4 4 0 0117.5 18z'], s: ['M12 10v6', 'M9.5 13.8L12 16.3l2.5-2.5'] },
  history:  { f: [], s: ['M3 12a9 9 0 109-9 9 9 0 00-7 3.4', 'M12 7.5V12l3 2', 'M3 4v4h4'] },
  assistant: { f: ['M12 3l1.8 4.6L18 9l-4.2 1.4L12 15l-1.8-4.6L6 9l4.2-1.4z'], s: ['M18 15l.8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8z'] },
  clean_sistema: { f: [], s: ['M5 19h14', 'M9 19V9l6-5 2 2-5 6', 'M14 14l4 5'] },
  clean_mail: { f: [], s: ['M3.5 6.5h17v11h-17z', 'M3.5 7.5l8.5 5.5 8.5-5.5'] },
  clean_lixo: { f: [], s: ['M5 7.5h14', 'M9 7.5V4.5h6v3', 'M7 7.5l1 12.5h8l1-12.5', 'M10 11v6', 'M14 11v6'] },
  privacy: { f: ['M6 10h12v10H6z'], s: ['M8.5 10V7a3.5 3.5 0 017 0v3', 'M12 14v3'] },
  startup: { f: ['M13 3L5 14h6l-1 7 8-11h-6z'], s: [] },
  maint: { f: [], s: ['M14.7 6.3a4 4 0 00-5.4 5.4L4 17l3 3 5.3-5.3a4 4 0 005.4-5.4l-2.4 2.4-2.6-.6-.6-2.6z'] },
  apps: { f: ['M4 4h7v7H4z', 'M13 4h7v7h-7z', 'M4 13h7v7H4z'], s: ['M16.5 13v7', 'M13 16.5h7'] },
  updater: { f: [], s: ['M20 12a8 8 0 10-2.5 5.8', 'M20 5v7h-7'] },
  ext: { f: [], s: ['M10 4h4v3a2 2 0 104 0V4h2v6h-3a2 2 0 100 4h3v6h-6v-3a2 2 0 10-4 0v3H4v-6h3a2 2 0 100-4H4V4z'] },
  space: { f: [], s: ['M3.5 10.5a7 7 0 1014 0 7 7 0 10-14 0', 'M15.6 15.6L21 21', 'M10.5 7v3.5l2 2'] },
  large: { f: ['M4 5h16v14H4z'], s: ['M4 10h16', 'M8 14h5'] },
  shred: { f: ['M4 4h16v8H4z'], s: ['M6 15v5', 'M10 15v3', 'M14 15v5', 'M18 15v3'] },
  about: { f: [], s: ['M12 21a9 9 0 100-18 9 9 0 000 18z', 'M12 11v5', 'M12 7.5v.01'] },
  settings: { f: [], s: ['M4 7h10', 'M18 7h2', 'M4 17h2', 'M10 17h10', 'M16 4.5v5', 'M8 14.5v5'] },
};
function orb(cls, name) {
  const a = ART[name || page] || ART.smart, o = h('div', { class: 'orb ' + (cls || '') });
  const s = document.createElementNS(NS, 'svg'); s.setAttribute('viewBox', '0 0 24 24');
  const mk = (d, fill) => { const p = document.createElementNS(NS, 'path'); p.setAttribute('d', d);
    if (fill) { p.setAttribute('fill', 'rgba(255,255,255,.94)'); p.setAttribute('stroke', 'rgba(255,255,255,.94)'); p.setAttribute('stroke-width', '1'); }
    else { p.setAttribute('fill', 'none'); p.setAttribute('stroke', name === 'smart' || a.f.length ? 'rgba(20,70,90,.85)' : '#fff'); p.setAttribute('stroke-width', a.f.length ? '1.5' : '1.7'); }
    p.setAttribute('stroke-linecap', 'round'); p.setAttribute('stroke-linejoin', 'round'); return p; };
  a.f.forEach(d => s.append(mk(d, true))); a.s.forEach(d => s.append(mk(d, false)));
  o.append(s); return o;
}
function gauge(label, pct, sub) {
  const r = 36, c = 2 * Math.PI * r;
  const s = document.createElementNS(NS, 'svg'); s.setAttribute('viewBox', '0 0 84 84');
  const mk = (cls) => { const e = document.createElementNS(NS, 'circle'); e.setAttribute('cx', 42); e.setAttribute('cy', 42); e.setAttribute('r', r); e.setAttribute('class', cls); return e; };
  const fg = mk('fg'); fg.setAttribute('stroke-dasharray', c); fg.setAttribute('stroke-dashoffset', c * (1 - Math.min(100, pct) / 100));
  s.append(mk('bg'), fg);
  return h('div', { class: 'card gauge' }, s, h('div', {}, h('div', { class: 'k' }, label), h('div', { class: 'v' }, Math.round(pct) + '%'), h('div', { class: 'k' }, sub || '')));
}
function feat(title, text) { return h('div', { class: 'feat' }, h('div', { class: 'ic' }, svg(IC.smart.slice(0, 1))), h('div', {}, h('b', {}, title), h('span', {}, text))); }

async function refresh() {
  try { st = await api('status'); { const vv = $('#ver'); if (vv && st.version) vv.textContent = 'v' + st.version; } const b = $('#b-audit'); if (b) { b.hidden = !st.audit_crit; b.textContent = st.audit_crit; } } catch (e) { toast(e.message); } return st; }

const VIEWS = {
  async smart() {
    const v = $('#view'); await refresh();
    if (st.last_scan && st.last_scan.state === 'running') { dock.set({ state: 'run', label: 'Parar' }); return runSmart(true); }
    const crit = st.audit_crit, thr = st.last_scan ? (st.last_scan.threats || []).length : 0;
    const bad = crit > 0 || thr > 0, cls = bad ? 'bad' : (!st.realtime ? 'mid' : '');
    const ab = art('smart', cls);
    v.append(h('div', { class: 'intro' },
      h('div', {},
        h('h1', {}, bad ? 'Atenção: há itens para revisar' : (st.realtime ? 'Seu sistema está protegido' : 'Proteção em tempo real desligada')),
        h('p', { class: 'sub' }, 'Verificação rápida de malware, webshells, mineradores, reverse shells e túneis SSH, usando todas as bases de assinaturas carregadas.'),
        h('div', { class: 'irow', style: 'animation-delay:.15s' }, h('div', { class: 'ic' }, svg(FEATIC.b)), h('div', {}, h('b', {}, 'Assinaturas'), h('span', {}, `${st.db.hash_sigs.toLocaleString('pt-BR')} hashes · ${st.db.body_sigs.toLocaleString('pt-BR')} padrões · ${st.db.yara_rules} regras YARA · ${st.db.bad_ips.toLocaleString('pt-BR')} IPs`))),
        h('div', { class: 'irow', style: 'animation-delay:.27s' }, h('div', { class: 'ic' }, svg(FEATIC.c)), h('div', {}, h('b', {}, 'Última atualização das bases'), h('span', {}, dt(st.last_update)))),
        h('div', { class: 'irow', style: 'animation-delay:.39s' }, h('div', { class: 'ic' }, svg(FEATIC.d)), h('div', {}, h('b', {}, 'Auditoria do sistema'), h('span', {}, st.audit_time && dt(st.audit_time) !== '—' ? `${st.audit_crit} crítico(s) e ${st.audit_warn} aviso(s) em ${dt(st.audit_time)}` : 'ainda não executada')))),
      ab),
      h('div', { class: 'cards' },
        gauge('Processador', st.res.cpu || 0, 'uso agora'),
        gauge('Memória', st.res.ram || 0, st.res.ram_total ? fmt(st.res.ram_used) + ' de ' + fmt(st.res.ram_total) : ''),
        h('div', { class: 'card' }, h('div', { class: 'k' }, 'Quarentena'), h('div', { class: 'v' }, st.quarantined), h('div', { class: 'k' }, 'arquivo(s) isolado(s)')),
        h('div', { class: 'card' }, h('div', { class: 'k' }, 'Tempo real'), h('div', { class: 'v' }, st.realtime ? 'Ativo' : 'Desligado'), h('div', { class: 'k' }, 'v' + st.version))),
      await smartRecs());
    dock.set({ state: 'idle', label: 'Analisar', onclick: runSmart });
  },

  async scan() {
    const v = $('#view'), s0 = await refresh(), L = s0.last_scan;
    if (L && L.state === 'running') { v.append(h('div', { id: 'scanbox' })); setBack('Recomeçar', () => go('scan')); renderScan(L); pollScan(); return; }
    // reabriu o app com ameaças pendentes: continua de onde parou
    if (L && (L.threats || []).length) { v.append(h('div', { id: 'scanbox' })); setBack('Nova análise', () => { v.replaceChildren(); scanIntro(); }); renderScan(L); return; }
    scanIntro();
  },

  realtime() {
    const v = $('#view');
    const sw = h('button', { class: 'sw' + (st && st.realtime ? ' on' : ''), 'aria-label': 'alternar', onclick: async () => { const on = !sw.classList.contains('on'); try { await api('realtime', { On: on }); sw.classList.toggle('on', on); toast(on ? 'Proteção em tempo real ativada' : 'Proteção desativada'); } catch (e) { toast(e.message); } } }, h('i'));
    v.append(h('div', { class: 'hero' }, h('div', {}, h('h1', {}, 'Proteção em Tempo Real'),
      h('p', { class: 'sub' }, 'Vigia continuamente as pastas configuradas (temporários, sites, downloads) e analisa arquivos novos ou alterados.'),
      h('div', { class: 'set' }, h('div', {}, 'Proteção ativa', h('span', {}, 'Verificação a cada alguns segundos, sem uso de drivers')), sw),
      feat('Isolamento automático', 'Opcional em Configurações: apenas malware confirmado é isolado, e é sempre possível restaurar.')),
      art(page)));
    const mons = h('div', { class: 'mons' }), feed = h('div', { class: 'feed' });
    v.append(h('h2', {}, 'Guardião de intrusos'), h('p', { class: 'sub' }, 'Compara o sistema a cada 20 segundos e avisa só do que mudou. Somente leitura: nada é bloqueado sem você decidir.'), mons, h('h2', {}, 'Alertas ao vivo'), feed);
    const load = async () => { try {
      const g = await api('guard'); if (page !== 'realtime') return;
      mons.replaceChildren(...g.monitors.map(m => h('div', { class: 'mon' + (g.on ? '' : ' off') }, h('b', {}, h('i'), m.name), h('span', {}, m.detail), m.alerts ? h('em', {}, m.alerts + ' alerta(s)') : null, m.os ? h('span', {}, 'Sistema: ' + m.os) : null)));
      feed.replaceChildren(...(g.events.length ? g.events.slice().reverse().map(e => h('div', { class: 'fe ' + e.level }, h('time', {}, new Date(e.time).toLocaleTimeString('pt-BR')), h('span', {}, e.text))) : [h('div', { class: 'k' }, g.on ? 'Nenhum alerta até agora. Tudo tranquilo.' : 'Ligue a proteção em tempo real para ativar o guardião.')]));
    } catch (e) { } };
    load(); timer = setInterval(load, 4000);
    refresh();
  },

  async quarantine() {
    const v = $('#view'); const box = h('div'); let ord = 'date-';
    v.append(h('h1', {}, 'Quarentena'), h('p', { class: 'sub' }, 'Arquivos isolados ficam criptografados (AES-256-GCM) e sem permissão de execução.'), box);
    const draw = async () => {
      const l = ((await api('quarantine')) || []).sort(cmpFor(ord, i => ({ size: i.size, name: i.name, path: i.original, date: Date.parse(i.time) || 0 }))); box.replaceChildren();
      if (!l.length) { box.append(h('div', { class: 'card' }, 'Nenhum arquivo em quarentena.')); return; }
      box.append(h('div', { class: 'lhead' }, h('span', {}), sortSel(['date-', 'date+', 'size-', 'size+', 'name+', 'name-', 'path+'], ord, o => { ord = o; draw(); })), h('table', { class: 'tbl' }, h('tr', {}, ...['Detecção', 'Arquivo original', 'Tamanho', 'Data', ''].map(x => h('th', {}, x))),
        ...l.map(i => h('tr', {}, h('td', {}, i.name), h('td', { class: 'mono' }, i.original), h('td', {}, fmt(i.size)), h('td', {}, dt(i.time)),
          h('td', {}, h('div', { class: 'row' },
            h('button', { class: 'btn ghost', onclick: async () => { if (!confirm('Restaurar este arquivo ao local original? Ele continua sendo uma ameaça.')) return; try { await api('quarantine/restore', { id: i.id }); toast('Restaurado'); draw(); } catch (e) { toast(e.message); } } }, 'Restaurar'),
            h('button', { class: 'btn red', onclick: async () => { if (!confirm('Apagar definitivamente?')) return; try { await api('quarantine/delete', { ID: i.id }); draw(); } catch (e) { toast(e.message); } } }, 'Apagar')))))));
    };
    draw();
  },

  async net() {
    const v = $('#view'); const box = h('div');
    const reload = async () => {
      try {
        const d = await api('net'); box.replaceChildren();
        box.append(h('h2', {}, 'Alertas de rede'), findingsTable(d.findings || []),
          h('h2', {}, `Conexões (${(d.conns || []).length})`),
          h('table', { class: 'tbl' }, h('tr', {}, ...['Proto', 'Local', 'Remoto', 'Estado', 'Processo'].map(x => h('th', {}, x))),
            ...(d.conns || []).filter(c => c.state !== 'UNCONN' || c.lport < 1024).slice(0, 300).map(c => h('tr', {}, h('td', {}, c.proto), h('td', { class: 'mono' }, c.laddr + ':' + c.lport), h('td', { class: 'mono' }, c.rport ? c.raddr + ':' + c.rport : '—'), h('td', {}, c.state), h('td', {}, (c.proc || '?') + (c.pid ? ' (' + c.pid + ')' : ''))))));
      } catch (e) { toast(e.message); }
    };
    v.append(h('h1', {}, 'Rede'), h('p', { class: 'sub' }, 'Conexões estabelecidas e portas abertas, com checagem de reverse shell, mineração e IPs em listas de reputação.'), box);
    reload(); timer = setInterval(reload, 8000);
  },

  async audit() {
    const v = $('#view'); const box = h('div');
    const run = async (b) => { b.disabled = true; b.textContent = 'Analisando...'; try { const d = await api('audit', {}); draw(d); refresh(); } catch (e) { toast(e.message); } b.disabled = false; b.textContent = 'Auditar agora'; };
    const draw = d => { box.replaceChildren(); box.append(h('p', { class: 'sub' }, 'Última: ' + dt(d.time)), findingsTable(d.findings || [])); };
    const btn = h('button', { class: 'btn', onclick: e => run(e.currentTarget) }, 'Auditar agora');
    v.append(h('h1', {}, 'Auditoria do Sistema'), h('p', { class: 'sub' }, 'Processos suspeitos, túneis SSH reversos (-R), configuração do sshd, chaves autorizadas, força bruta, cron/systemd/inicialização, hosts e SUID fora do lugar.'), h('div', { style: 'margin:10px 0' }, btn), box);
    try { draw(await api('audit/last')); } catch (e) { }
  },

  async update() {
    const v = $('#view'); await refresh(); const box = h('div');
    const btn = h('button', { class: 'btn', onclick: async e => { const b = e.currentTarget; b.disabled = true; b.textContent = 'Baixando...'; try { const r = await api('update', {}); box.replaceChildren(rep(r)); refresh(); } catch (er) { toast(er.message); } b.disabled = false; b.textContent = 'Atualizar agora'; } }, 'Atualizar agora');
    const rep = r => h('div', { class: 'card' }, h('b', {}, `${(r.updated || []).length} atualizada(s), ${(r.unchanged || []).length} sem mudança`), ...(r.updated || []).map(x => h('div', { class: 'mono' }, '✔ ' + x)), ...(r.skipped || []).map(x => h('div', { class: 'mono' }, '— ' + x)), ...(r.errors || []).map(x => h('div', { class: 'mono', style: 'color:#ffb3b3' }, '✖ ' + x)));
    v.append(h('div', { class: 'hero' }, h('div', {}, h('h1', {}, 'Bases de Vírus'),
      h('p', { class: 'sub' }, 'ClamAV (main/daily), regras YARA da comunidade, listas de IPs maliciosos (Feodo, Emerging Threats, CINS) e MalwareBazaar (com chave própria). Download somente por HTTPS.'),
      feat('Em uso', `${st.db.hash_sigs.toLocaleString('pt-BR')} hashes · ${st.db.body_sigs.toLocaleString('pt-BR')} padrões · ${st.db.yara_rules} regras YARA · ${st.db.bad_ips.toLocaleString('pt-BR')} IPs`),
      feat('Última atualização', dt(st.last_update)), h('div', { style: 'margin-top:14px' }, btn), box),
      art(page)));
  },

  async history() {
    const v = $('#view'); const box = h('div');
    v.append(h('div', { class: 'lhead' }, h('h1', {}, 'Histórico de Proteção'), reportBtn()), box);
    const draw = async () => { const ev = ((await api('events')) || []).reverse(); box.replaceChildren(h('table', { class: 'tbl' }, h('tr', {}, ...['Quando', 'Nível', 'Tipo', 'Evento'].map(x => h('th', {}, x))), ...ev.map(e => h('tr', {}, h('td', {}, dt(e.time)), h('td', {}, tag(e.level)), h('td', {}, e.kind), h('td', { class: 'mono' }, e.text))))); };
    draw(); timer = setInterval(draw, 6000);
  },

  async about() {
    const v = $('#view'); const d = await api('about');
    const row = (k, val) => [h('dt', {}, k), h('dd', {}, val)];
    v.append(h('h1', {}, 'Sobre o QuanticoShield'),
      h('div', { class: 'card' }, h('h2', {}, `QuanticoShield ${d.version}`), h('p', { class: 'sub' }, 'Antivírus, guardião de intrusos e ferramentas de manutenção. Gratuito e de código aberto (licença ' + d.license + ').'),
        h('dl', { class: 'about' },
          ...row('Desenvolvido por', `${d.company} · ${d.developer}`), ...row('Site da empresa', d.site), ...row('Site do produto', d.product_site), ...row('Código no GitHub', d.repo),
          ...row('Sistema', `${d.os}/${d.arch} · ${d.go}`), ...row('Computador', d.host), ...row('Dados e quarentena em', d.data_dir),
          ...row('Bases de vírus', `${d.db.hashes.toLocaleString('pt-BR')} hashes · ${d.db.patterns.toLocaleString('pt-BR')} padrões · ${d.db.yara} regras YARA · ${d.db.ips.toLocaleString('pt-BR')} IPs`),
          ...row('Apoie o projeto (Pix)', d.pix))),
      ...(d.windows_security ? [h('h2', {}, 'Segurança do Windows'), h('pre', { class: 'mono card' }, d.windows_security),
        h('p', { class: 'sub' }, 'O QuanticoShield convive com o Microsoft Defender. Só a própria Microsoft permite que um antivírus se torne o padrão do Windows (programa de parceiros); por isso o Defender continua ativo ao lado do QuanticoShield.')] : []),
      h('div', { style: 'margin-top:12px' }, reportBtn('⬇ Baixar relatório (.log)')));
  },

  async settings() {
    const v = $('#view'); const c = await api('settings');
    const toggle = (key, title, sub) => { const sw = h('button', { class: 'sw' + (c[key] ? ' on' : ''), 'aria-label': title, onclick: async () => { const on = !sw.classList.contains('on'); try { await api('settings/save', { [key]: on }); sw.classList.toggle('on', on); c[key] = on; } catch (e) { toast(e.message); } } }, h('i')); return h('div', { class: 'set' }, h('div', {}, title, h('span', {}, sub)), sw); };
    const ex = h('textarea', {}, (c.exclusions || []).join('\n'));
    const ips = h('textarea', {}, (c.allow_ips || []).join('\n'));
    const hrs = h('input', { type: 'number', min: 0, max: 720, value: c.auto_update_hours });
    v.append(h('h1', {}, 'Configurações'),
      toggle('auto_quarantine', 'Isolar malware confirmado automaticamente', 'Somente detecções de severidade "malware"; suspeitos nunca são movidos'),
      toggle('net_monitor', 'Monitorar rede em segundo plano', 'Alerta no histórico sobre reverse shell, mineração e IPs maliciosos'),
      toggle('scan_archives', 'Analisar dentro de arquivos compactados', 'zip, gz, tar com limites anti-bomba'),
      toggle('heuristics', 'Heurística', 'Nome/caminho, PE/ELF empacotados, scripts em pastas de upload'),
      h('div', { class: 'set' }, h('div', {}, 'Atualizar bases a cada (horas)', h('span', {}, '0 = manual')), hrs),
      h('h2', {}, 'Exclusões (um caminho por linha)'), ex,
      h('h2', {}, 'IPs confiáveis (clientes/NAT conhecidos, um por linha)'), ips,
      await twofaCard(),
      h('h2', {}, 'Relatório'), h('p', { class: 'sub' }, 'Gera um arquivo .log com o que foi localizado (varredura, auditoria, alertas do guardião e quarentena) para você enviar a quem está ajudando.'), h('div', {}, reportBtn()),
      h('div', { style: 'margin-top:12px' }, h('button', { class: 'btn', onclick: async () => { try { await api('settings/save', { exclusions: ex.value.split('\n'), allow_ips: ips.value.split('\n'), auto_update_hours: parseInt(hrs.value || '0', 10) }); toast('Configurações salvas'); } catch (e) { toast(e.message); } } }, 'Salvar')));
  },
};

function findingsTable(list) {
  if (!list.length) return h('div', { class: 'card' }, 'Nada encontrado.');
  return h('table', { class: 'tbl' }, h('tr', {}, ...['', 'Módulo', 'Achado', 'Detalhe'].map(x => h('th', {}, x))),
    ...list.map(f => h('tr', {}, h('td', {}, tag(f.sev)), h('td', { class: 'nw' }, f.module), h('td', {}, f.title), h('td', { class: 'mono' }, f.detail || ''))));
}

async function startScan(mode, p) {
  try {
    const body = { mode }; if (mode === 'custom') body.paths = (p || '').split(';').map(s => s.trim()).filter(Boolean);
    await api('scan/start', body); toast('Varredura iniciada'); pollScan();
  } catch (e) { toast(e.message); }
}
function pollScan() {
  clearInterval(timer); let done = false;
  const tick = async () => { try { const s = await api('scan/status'); renderScan(s); if (s.state !== 'running') { clearInterval(timer); refresh(); if (!done) { done = true; sfx.play((s.threats || []).length ? 'alert' : 'ok'); } } } catch (e) { clearInterval(timer); } };
  tick(); timer = setInterval(tick, 700);
}
function renderScan(s) {
  const box = $('#scanbox'); if (!box) return; box.replaceChildren();
  const run = s.state === 'running', n = (s.threats || []).length;
  if (run) dock.set({ state: 'run', label: 'Parar', info: [(s.files || 0).toLocaleString('pt-BR') + ' arquivos', fmt(s.bytes || 0)], onclick: async () => { await api('scan/cancel', {}); } });
  else dock.set({ state: n ? 'ready' : 'idle', label: n ? 'Isolar' : 'Analisar', onclick: n ? async () => { try { const r = await api('quarantine/add', { all: true }); toast(r.isolados + ' arquivo(s) isolado(s)'); refresh(); } catch (e) { toast(e.message); } } : () => go('scan') });
  box.append(h('div', { class: 'card' }, h('b', {}, run ? 'Analisando…' : (s.state === 'cancelled' ? 'Varredura cancelada' : (n ? `${n} ameaça(s) encontrada(s)` : 'Nenhuma ameaça encontrada'))),
    h('div', { class: 'bar' }, h('i', { style: 'width:' + (run ? '60' : '100') + '%;' + (run ? 'animation:none' : '') })),
    h('div', { class: 'k' }, `${(s.files || 0).toLocaleString('pt-BR')} arquivos · ${fmt(s.bytes || 0)} · ${s.errors || 0} erro(s)`), run ? h('div', { class: 'mono k' }, s.current || '') : null));
  if (n && !run) renderThreats(box, s);
  else if (n) box.append(h('p', { class: 'k' }, `${n} ameaça(s) até agora… os resultados aparecem agrupados por pasta ao terminar.`));
}

// Itens contaminados: pastas com mais de 3 viram um cartão (ver / abrir / quarentena / apagar a pasta); o resto vai na tabela.
async function renderThreats(box, s) {
  let G = { groups: [], singles: s.threats.map((_, i) => i) };
  try { const r = await api('scan/groups'); if (r && r.groups) G = r; } catch (e) { }
  if ($('#scanbox') !== box) return;
  let ord = 'size-';
  const body = h('div');
  const draw = () => {
    body.replaceChildren();
    G.groups.map((g, gi) => [g, gi]).sort(cmpFor(ord, ([g]) => ({ size: g.size, name: baseName(g.dir), path: g.dir, date: 0 }))).forEach(([g, gi]) => body.append(groupCard(g, gi, s.threats)));
    const sing = G.singles.slice().sort(cmpFor(ord, i => ({ size: s.threats[i].size, name: s.threats[i].name, path: s.threats[i].path, date: Date.parse(s.threats[i].time) || 0 })));
    if (sing.length) body.append(h('table', { class: 'tbl' }, h('tr', {}, ...['Severidade', 'Detecção', 'Arquivo', 'Motor', ''].map(x => h('th', {}, x))),
      ...sing.map(i => { const d = s.threats[i]; return h('tr', {}, h('td', {}, tag(d.severity)), h('td', {}, d.name), h('td', { class: 'mono' }, d.path), h('td', {}, d.engine), h('td', {}, h('button', { class: 'btn ghost', onclick: async () => { try { await api('quarantine/add', { index: i }); toast('Isolado'); } catch (e) { toast(e.message); } } }, 'Isolar'))); })));
  };
  box.append(h('div', { class: 'row lhead', style: 'margin:10px 0' },
    h('div', { class: 'row' }, h('button', { class: 'btn', onclick: async () => { try { const r = await api('quarantine/add', { all: true }); toast(r.isolados + ' arquivo(s) isolado(s)'); } catch (e) { toast(e.message); } } }, 'Isolar tudo na quarentena'), reportBtn()),
    sortSel(['size-', 'size+', 'name+', 'name-', 'path+', 'date-', 'date+'], ord, o => { ord = o; draw(); })), body);
  draw();
}
// baixar o relatório .log do que foi localizado (para enviar a quem está ajudando)
function reportBtn(label) { return h('a', { class: 'btn ghost', href: '/api/report', download: '', onclick: () => sfx.play('pop') }, label || '⬇ Baixar relatório (.log)'); }
function groupCard(g, gi, threats) {
  const base = g.dir.split(/[\\/]/).filter(Boolean).pop() || g.dir;
  const list = h('div', { class: 'glist', hidden: true }, ...g.items.map(i => { const d = threats[i]; return h('div', { class: 'grow' }, tag(d.severity), h('span', { class: 'nm' }, d.path.split(/[\\/]/).pop()), h('span', { class: 'k' }, d.name + ' · ' + d.engine), h('button', { class: 'btn ghost', onclick: async () => { try { await api('quarantine/add', { index: i }); toast('Isolado'); } catch (e) { toast(e.message); } } }, 'Isolar')); }));
  const card = h('div', { class: 'gcard' + (g.risk === 'high' ? ' high' : '') });
  const done = txt => { card.classList.add('done'); card.querySelectorAll('button').forEach(b => b.disabled = true); card.querySelector('.gstate').textContent = txt; };
  const act = async (action, extra) => { try { return await api('scan/group', Object.assign({ index: gi, dir: g.dir, action }, extra || {})); } catch (e) { toast(e.message); return null; } };
  const clean = g.clean_files ? `${g.clean_files.toLocaleString('pt-BR')}${g.partial ? '+' : ''} arquivo(s) limpo(s) também estão nesta pasta` : 'só tem arquivos contaminados';
  card.append(
    h('div', { class: 'ghead' }, h('div', { class: 'tile' }, svg(ICON_DIR)), h('div', { class: 'nm' }, h('b', {}, `${g.count} itens contaminados em “${base}”`), h('span', { class: 'mono' }, g.dir), h('span', {}, `${fmt(g.size)} contaminados · ${clean}`)), h('div', { class: 'gstate k' }, g.risk === 'high' ? 'Cuidado: pasta com muitos arquivos legítimos' : '')),
    h('div', { class: 'gact' },
      h('button', { class: 'btn ghost', onclick: () => { list.hidden = !list.hidden; } }, 'Ver arquivos'),
      h('button', { class: 'btn ghost', onclick: async () => { if (await act('open')) toast('Pasta aberta no gerenciador de arquivos'); } }, 'Abrir pasta'),
      h('button', { class: 'btn', onclick: async () => { const r = await act('quarantine'); if (r) { toast(r.isolados + ' item(ns) isolado(s)'); done('Isolados na quarentena (reversível)'); } } }, 'Isolar todos'),
      g.can_trash ? h('button', { class: 'btn red', onclick: async () => {
        let msg = `Mover a pasta INTEIRA para a lixeira?\n\n${g.dir}\n\n• ${g.count} itens contaminados serão guardados antes na quarentena (dá para restaurar).\n• ${clean}. Eles também irão para a lixeira.`;
        if (g.risk === 'high') { const t = prompt(msg + `\n\nHá muitos arquivos legítimos aqui. Para confirmar, digite o nome da pasta: ${base}`); if (t === null) return; var name = t; }
        else if (!confirm(msg)) return;
        const r = await act('trash', { confirm: true, confirm_name: name || '' }); if (r) { toast('Pasta movida para a lixeira'); done('Pasta na lixeira · itens isolados na quarentena'); } } }, 'Apagar pasta inteira…') : h('span', { class: 'k', title: g.why }, 'Apagar pasta: indisponível — ' + (g.why || '')),
    ), list);
  return card;
}

function scanIntro() {
  const v = $('#view'); let mode = 'quick';
  const paths = h('input', { type: 'text', placeholder: '/caminho/da/pasta  (separe vários com ;)', hidden: true, style: 'margin-top:8px' });
  const modes = [['quick', 'Rápida', 'Pastas de risco: temporários, downloads, sites e inicialização'], ['full', 'Profunda', 'Todo o disco (pode demorar)'], ['custom', 'Personalizada', 'Escolha as pastas']];
  const mb = modes.map(m => h('button', { class: 'mode' + (m[0] === mode ? ' on' : ''), onclick: e => { mode = m[0]; mb.forEach(b => b.classList.remove('on')); e.currentTarget.classList.add('on'); paths.hidden = mode !== 'custom'; } }, h('b', {}, m[1]), h('span', {}, m[2])));
  const cfg = h('div', { hidden: true, style: 'margin-top:12px;max-width:520px' }, h('div', { class: 'seg' }, mb), paths);
  v.append(intro('scan', 'Remoção de Malware', 'Realiza um exame abrangente de arquivos, sites e pastas de risco do seu computador.', [
    ['Remove arquivos maliciosos', 'Revisa, examina e isola todas as ameaças encontradas — o scanner nunca executa os arquivos.', 'a'],
    ['Protege o sistema', 'Verifica webshells, mineradores, reverse shells e túneis SSH com ClamAV, YARA e heurísticas.', 'b'],
    ['Análise Profunda', 'Percorre o disco inteiro para uma checagem completa (pode demorar).', 'd']],
    h('div', {}, h('button', { class: 'cbtn', onclick: () => { cfg.hidden = !cfg.hidden; } }, 'Configurar…'), cfg)));
  dock.set({ state: 'idle', label: 'Analisar', onclick: () => { v.replaceChildren(h('div', { id: 'scanbox' })); setBack('Recomeçar', () => go('scan')); startScan(mode, paths.value); } });
}

Object.assign(VIEWS, TOOLVIEWS, PERFVIEWS);
Object.assign(IC, PERF_IC);
$('#assist').addEventListener('click', () => go('assistant')); $('#assist').style.setProperty('cursor', 'pointer');
(() => { const b = $('#skinbtn'); if (b) b.onclick = () => skinMenu(b); })();
(async () => {
  try { PREFS = (await api('prefs')).prefs || {}; } catch (e) { }
  buildNav();
  go((() => { const q = new URLSearchParams(location.search).get('page'); return q && typeof VIEWS[q] === 'function' ? q : 'smart'; })());
  refresh(); setInterval(refresh, 15000);
})();

async function smartRecs() {
  try { const { r, el } = await assistantCard(2); return h('div', {}, h('h2', {}, `Assistente · saúde ${r.score}/100 (${r.grade})`), el, h('p', { class: 'k' }, r.forecast)); }
  catch (e) { return h('div'); }
}

// ---------- Análise Inteligente: analisa → "Veja o que foi encontrado" → executa ----------
async function runSmart(resume) {
  const v = $('#view'); smartAbort = false;
  const live = () => !smartAbort && page === 'smart';
  setBack('Recomeçar', () => go('smart'));
  sfx.play('start');
  const cv = h('canvas'), now = h('div', { class: 'now' }, 'Preparando…'), bar = h('i');
  const names = ['Arquivos de risco e persistência', 'Processos em execução', 'Conexões de rede e portas', 'Cron, inicialização e serviços', 'Itens de início e extensões', 'Lixo e espaço em disco', 'Assinaturas e proteção em tempo real'];
  const rows = names.map(n => h('div', { class: 'chk2' }, h('span', { class: 'st' }, '○'), h('span', {}, n), h('span', { class: 'res' })));
  v.replaceChildren(h('div', { class: 'scanstage' }, h('div', {}, cv), h('div', {}, h('h2', {}, 'Analisando seu sistema…'), now, h('div', { class: 'pbar' }, bar), h('div', { class: 'checks' }, ...rows))));
  const gl = globe3d(cv, { size: 340 });
  dock.set({ state: 'run', label: 'Parar', onclick: () => { smartAbort = true; api('scan/cancel', {}).catch(() => { }); go('smart'); } });
  const mark = (i, text, bad) => { const r = rows[i]; r.classList.remove('on'); r.classList.add('done'); if (bad) r.classList.add('bad'); r.firstChild.textContent = bad ? '⚠' : '✔'; r.lastChild.textContent = text; sfx.play(bad ? 'warn' : 'tick'); bar.style.width = Math.round(rows.filter(x => x.classList.contains('done')).length / rows.length * 100) + '%'; };
  const begin = (i, msg) => { rows[i].classList.add('on'); rows[i].firstChild.replaceChildren(h('i', { class: 'spin' })); now.replaceChildren('Verificando agora: ', h('b', {}, msg)); };
  const short = p => (p || '').length > 70 ? '…' + p.slice(-69) : (p || '');
  let issues = 0, threats = 0, cats = [], startup = 0, cur = '';
  // 1) varredura relâmpago, em paralelo com as outras verificações
  const scanP = (async () => {
    begin(0, 'pontos onde malware se instala');
    try { if (!resume) await api('scan/start', { mode: 'flash' }); } catch (e) { }
    for (let k = 0; live(); k++) {
      await sleep(350); const s = await api('scan/status'); cur = s.current || cur;
      if (s.state !== 'running') { threats = (s.threats || []).length; mark(0, `${(s.files || 0).toLocaleString('pt-BR')} arquivos · ${threats} ameaça(s)`, threats > 0); return s; }
    }
  })().catch(() => { });
  const ticker = setInterval(() => { if (cur && rows[0].classList.contains('on')) now.replaceChildren('Verificando arquivo: ', h('b', {}, short(cur))); }, 250);
  const quick = async (i, kind, label, fmtTxt) => {
    begin(i, label); const t0 = Date.now(); let r = { items: [], count: 0 };
    try { r = await api('quick/' + kind); } catch (e) { }
    const w = 700 - (Date.now() - t0); if (w > 0) await sleep(w); if (!live()) return;
    issues += r.items.length; mark(i, fmtTxt(r), r.items.length > 0);
  };
  try {
    await quick(1, 'procs', 'processos, usuários e linhas de comando', r => `${r.count} processos · ${r.items.length} suspeito(s)`); if (!live()) return;
    await quick(2, 'net', 'portas abertas e conexões ativas', r => `${r.count} conexões · ${r.items.length} alerta(s)`); if (!live()) return;
    await quick(3, 'persist', 'cron, systemd, LaunchAgents e inicialização', r => r.items.length ? `${r.items.length} alerta(s)` : 'sem alterações suspeitas'); if (!live()) return;
    begin(4, 'itens de início e extensões de navegador'); await sleep(600);
    const [su, ex] = await Promise.all([api('tools/startup').catch(() => []), api('tools/extensions').catch(() => [])]);
    startup = (su || []).filter(x => x.scope === 'usuario' && !x.disabled).length; const risky = (ex || []).filter(x => x.risky).length; issues += risky;
    if (!live()) return; mark(4, `${startup} itens · ${(ex || []).length} extensões${risky ? ' · ' + risky + ' com permissões amplas' : ''}`, risky > 0);
    begin(5, 'caches, logs e temporários');
    cats = (await Promise.race([api('tools/junk'), sleep(12000).then(() => null)])) || [];
    if (!live()) return; const junk0 = cats.reduce((a, c) => a + c.size, 0); mark(5, junk0 ? fmt(junk0) + ' recuperáveis' : 'nada relevante', false);
    begin(6, 'bases de vírus e guardião de intrusos'); await sleep(600); await refresh();
    mark(6, `${(st.db.hash_sigs + st.db.body_sigs).toLocaleString('pt-BR')} assinaturas · tempo real ${st.realtime ? 'ligado' : 'DESLIGADO'}`, !st.realtime);
    if (!st.realtime) issues++;
  } catch (e) { toast(e.message); }
  await scanP; clearInterval(ticker); if (!live()) return;
  const bad = threats + issues; gl.danger(bad > 0); bar.style.width = '100%'; now.textContent = 'Análise concluída'; await sleep(700);
  if (!live()) return; sfx.play(bad ? 'alert' : 'ok'); refresh();
  const junk = cats.reduce((a, c) => a + c.size, 0);
  const numLimp = h('div', { class: 'num' }), numProt = h('div', { class: 'num' }, bad ? String(bad) : 'OK'), numVel = h('div', { class: 'num' });
  const col = (i, key, title, sub, num, link, target) => h('div', { class: 'col', style: `animation-delay:${i * .15}s` }, miniArt(key), h('b', {}, title), h('div', { class: 'k' }, sub), num, h('a', { onclick: () => go(target) }, link));
  v.replaceChildren(h('div', { class: 'center' }, h('h1', {}, 'Veja o que foi encontrado'), h('p', { class: 'sub', style: 'margin:0 auto' }, 'Todas as tarefas para manter o computador limpo, seguro e otimizado estão aqui. Execute todas de uma vez.')),
    h('div', { class: 'res3' },
      col(0, 'clean_sistema', 'Limpeza', 'Remove o lixo desnecessário', numLimp, 'Revisar detalhes…', 'clean_sistema'),
      col(1, 'scan', 'Proteção', bad ? 'ameaça(s) e alerta(s) para revisar' : 'Nenhuma ameaça encontrada', numProt, 'Revisar detalhes…', threats ? 'scan' : (issues ? 'audit' : 'scan')),
      col(2, 'startup', 'Velocidade', 'Itens iniciando com o sistema', numVel, 'Revisar detalhes…', 'startup')));
  countUp(numLimp, junk, x => x >= 1073741824 ? (x / 1073741824).toFixed(2).replace('.', ',') + ' GB' : (x / 1048576).toFixed(1).replace('.', ',') + ' MB');
  countUp(numVel, startup, x => String(Math.round(x)));
  const ids = cats.filter(c => c.size > 0 && !c.skipped);
  dock.set({ state: ids.length ? 'ready' : 'idle', label: ids.length ? 'Executar' : 'Analisar', info: ids.length ? [fmt(junk), 'a limpar'] : null, onclick: ids.length ? () => execSmart(ids) : () => go('smart') });
}
async function execSmart(cats) {
  if (!confirm('Limpar ' + cats.map(c => c.name).join(', ') + '? São caches e temporários que os aplicativos recriam.')) return;
  const v = $('#view'), rows = cats.map(c => h('div', { class: 'wrow' }, h('div', { class: 'b g' }, svg(IC.clean_sistema)), h('span', {}, c.name), h('span', { class: 'st' }, h('i', { class: 'spin' }))));
  v.replaceChildren(h('div', { class: 'working' }, art('clean_sistema', 'small'), h('div', {}, h('h2', {}, 'Limpando o Sistema…'), ...rows)));
  dock.set({ state: 'run', label: 'Parar', onclick: null });
  let freed = 0;
  try {
    const res = await api('tools/junk/clean', { ids: cats.map(c => c.id) });
    for (let i = 0; i < rows.length; i++) { await sleep(450); const r = res.find(x => x.id === cats[i].id); freed += r ? r.freed : 0; rows[i].querySelector('.st').replaceChildren(document.createTextNode('✔ ' + fmt(r ? r.freed : 0))); }
  } catch (e) { toast(e.message); }
  sfx.play('clean'); v.querySelector('h2').textContent = 'Concluído: ' + fmt(freed) + ' liberados';
  dock.set({ state: 'idle', label: 'Analisar', onclick: () => go('smart') });
}

// ---------- alertas ao vivo: toast + som quando o guardião/varredura registrar algo ----------
let lastEv = null;
async function watchEvents() {
  try {
    const ev = (await api('events')) || [];
    if (lastEv === null) { lastEv = ev.length ? ev[ev.length - 1].time : ''; }
    else {
      const fresh = ev.filter(e => e.time > lastEv && (e.level === 'crit' || e.level === 'warn'));
      if (ev.length) lastEv = ev[ev.length - 1].time;
      if (fresh.length) { const c = fresh.some(e => e.level === 'crit'); sfx.play(c ? 'alert' : 'warn'); fresh.slice(0, 3).forEach(e => toast((c ? '🚨 ' : '⚠ ') + e.text)); if (fresh.length > 3) toast('…e mais ' + (fresh.length - 3) + ' alerta(s)'); }
    }
  } catch (e) { }
  setTimeout(watchEvents, 4000);
}
(() => { const b = $('#snd'); if (!b) return; const sync = () => { b.classList.toggle('off', !sfx.on); b.textContent = sfx.on ? '🔔' : '🔕'; }; sync(); b.onclick = () => { sfx.toggle(); sync(); }; })();
watchEvents();
