'use strict';
// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
// Painel rápido da bandeja (janelinha no Windows/Linux, popover no macOS). Só lê /api/health e dispara ações
// que já existem; a janela principal é aberta pelo próprio programa em segundo plano (/api/openapp).

const NS = 'http://www.w3.org/2000/svg';
const $ = s => document.querySelector(s);
function svg(paths) {
  const s = document.createElementNS(NS, 'svg'); s.setAttribute('viewBox', '0 0 24 24');
  for (const d of paths) { const p = document.createElementNS(NS, 'path'); p.setAttribute('d', d); s.append(p); }
  return s;
}
function h(tag, attrs, ...kids) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) { if (k === 'onclick') e.onclick = v; else if (v !== false && v != null) e.setAttribute(k, v); }
  for (const c of kids) if (c != null) e.append(c.nodeType ? c : document.createTextNode(c));
  return e;
}
const IC = {
  disk: ['M4 7a2 2 0 012-2h12a2 2 0 012 2v10a2 2 0 01-2 2H6a2 2 0 01-2-2z', 'M4 14h16', 'M16.5 16.5h.01'],
  ram: ['M4 8h16v8H4z', 'M8 8v8', 'M12 8v8', 'M16 8v8', 'M6 16v2', 'M10 16v2', 'M14 16v2', 'M18 16v2'],
  bat: ['M3 8h15v8H3z', 'M18 10.5h2v3h-2', 'M12 9.5l-2.5 3H12l-1 2.5'],
  cpu: ['M7 7h10v10H7z', 'M10 10h4v4h-4z', 'M9 3v3', 'M15 3v3', 'M9 18v3', 'M15 18v3', 'M3 9h3', 'M3 15h3', 'M18 9h3', 'M18 15h3'],
  net: ['M3 12a9 9 0 1018 0 9 9 0 10-18 0', 'M3 12h18', 'M12 3c3.2 3 3.2 15 0 18', 'M12 3c-3.2 3-3.2 15 0 18'],
  shield: ['M12 2.5l8.5 3.2v6.3c0 5.2-3.6 8.6-8.5 9.9-4.9-1.3-8.5-4.7-8.5-9.9V5.7z', 'M8.3 12.2l2.6 2.6 4.9-5.4'],
  clock: ['M12 21a9 9 0 100-18 9 9 0 000 18z', 'M12 7v5l3 2'],
  gear: ['M12 15a3 3 0 100-6 3 3 0 000 6z', 'M19 12l2-1-2-4-2 1-2-1-1-2h-4l-1 2-2 1-2-1-2 4 2 1v2l-2 1 2 4 2-1 2 1 1 2h4l1-2 2-1 2 1 2-4-2-1z'],
  app: ['M4 5h16v11H4z', 'M9 20h6', 'M12 16v4'],
  spark: ['M12 3l1.8 4.6L18 9l-4.2 1.4L12 15l-1.8-4.6L6 9l4.2-1.4z', 'M18 15l.8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8z'],
};
const gb = n => (n / 1073741824).toLocaleString('pt-BR', { maximumFractionDigits: 2 }) + ' GB';
const speed = b => b >= 1048576 ? (b / 1048576).toFixed(1) + ' MB/s' : Math.max(0, Math.round(b / 1024)) + ' KB/s';
const uptxt = h => h >= 48 ? Math.floor(h / 24) + ' dias' : h >= 1 ? Math.floor(h) + ' h ' + Math.round((h % 1) * 60) + ' min' : Math.round(h * 60) + ' min';
const kindOf = os => os === 'darwin' ? 'Mac' : os === 'windows' ? 'PC' : 'computador';
function toast(t) { const d = h('div', {}, t); $('#toast').append(d); setTimeout(() => d.remove(), 4000); }

async function api(path, body) {
  const o = body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const r = await fetch('/api/' + path, o);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) { const e = new Error(j.error || r.statusText); e.status = r.status; throw e; }
  return j;
}
// abre a janela principal; se o programa não puder abrir (modo serviço), navega aqui mesmo
async function openApp(page) {
  try { await api('openapp', { page: page || '' }); }
  catch (e) { location.href = '/?app=1' + (page ? '&page=' + encodeURIComponent(page) : ''); }
}

function tile(icon, title, sub, o) {
  o = o || {};
  return h('div', { class: 'card tile' + (o.wide ? ' wide' : '') },
    h('div', { class: 'top' }, svg(icon), h('b', {}, title)),
    o.val ? h('span', { class: 'val ' + (o.valCls || '') }, o.val) : null,
    sub != null ? h('div', { class: 'sub ' + (o.subCls || '') }, sub) : null,
    o.extra || null,
    o.act ? h('button', { class: 'act', onclick: o.onact }, o.act) : null);
}

let busy = false, refreshMs = 0, tm = null;
async function load() {
  let d;
  try { d = await api('health'); }
  catch (e) { document.body.classList.add('off'); $('#lvl').textContent = 'parado'; $('#model').textContent = 'O QuanticoShield não está respondendo.'; return; }
  document.body.classList.remove('off');
  document.body.className = 'lvl-' + d.level;
  $('#kind').textContent = kindOf(d.os);
  $('#lvl').textContent = d.label;
  $('#model').textContent = d.model || d.host;
  $('#model').title = d.reasons && d.reasons.length ? d.reasons.join(' · ') : '';

  const pct = d.disk_total ? 100 * d.disk_free / d.disk_total : 100;
  const b = d.battery || {};
  const n = d.net || {};
  const B = {
    disk: () => tile(IC.disk, d.os === 'darwin' ? 'macOS' : d.os === 'windows' ? 'Windows' : 'Disco',
      'Disponíveis: ' + gb(d.disk_free), { subCls: pct < d.warn_disk_pct ? 'warn' : '', act: 'Liberar', onact: () => openApp('space') }),
    memory: () => tile(IC.ram, 'Memória', 'Pressão: ' + Math.round(d.ram_pct) + '% (' + d.ram_pressure.toLowerCase() + ')',
      { subCls: d.ram_pct > d.warn_ram_pct ? 'warn' : '', act: 'Limpar', onact: cleanMem }),
    battery: () => b.present
      ? tile(IC.bat, 'Bateria', b.full ? 'Totalmente carregada' : b.charging ? 'Carregando' : 'Usando a bateria',
        { val: b.percent + '%', valCls: b.percent <= d.warn_battery_pct && !b.charging ? 'warn' : '', subCls: b.percent <= d.warn_battery_pct && !b.charging ? 'warn' : '', act: 'Detalhes', onact: () => openApp('battery') })
      : tile(IC.bat, 'Energia', 'Ligado na tomada'),
    cpu: () => tile(IC.cpu, 'CPU', 'Carga: ' + Math.round(d.cpu_pct) + '%', { val: d.temp_c > 0 ? Math.round(d.temp_c) + '°C' : '', valCls: d.temp_c >= d.warn_temp_c ? 'warn' : '', act: 'Processos', onact: () => openApp('procs') }),
    net: () => tile(IC.net, 'Rede', n.known ? null : 'medindo…', {
      extra: n.known ? h('div', { class: 'net' }, h('span', {}, h('i', {}, '↑'), speed(n.up_bps)), h('span', {}, h('i', {}, '↓'), speed(n.down_bps))) : null,
      act: 'Ver conexões', onact: () => openApp('net') }),
    uptime: () => tile(IC.clock, 'Tempo ligado', d.uptime_hours > 0 ? uptxt(d.uptime_hours) : 'não informado', { act: 'Ver saúde', onact: () => openApp('perf') }),
    protection: () => {
      const sw = h('button', { class: 'sw' + (d.realtime ? ' on' : ''), role: 'switch', 'aria-checked': d.realtime ? 'true' : 'false', 'aria-label': 'Proteção em tempo real', onclick: toggleRT });
      return h('div', { class: 'card tile' },
        h('div', { class: 'top' }, svg(IC.shield), h('b', {}, 'Proteção')),
        h('div', { class: 'row' }, h('div', { class: 'sub ' + (d.realtime ? 'ok' : 'warn') }, d.realtime ? 'Tempo real ligado' : 'Tempo real desligado'), sw),
        h('div', { class: 'sub ' + (d.threats || d.audit_crit ? 'crit' : '') }, d.threats ? d.threats + ' ameaça(s) pendente(s)' : d.audit_crit ? d.audit_crit + ' alerta(s) crítico(s)' : 'Nada pendente'));
    },
  };
  const order = Array.isArray(d.tray_cards) ? d.tray_cards : ['disk', 'memory', 'battery', 'cpu', 'net', 'protection'];
  const cards = order.filter(id => B[id]).map(id => B[id]());
  if (refreshMs !== (d.refresh_sec || 4) * 1000) { refreshMs = (d.refresh_sec || 4) * 1000; clearInterval(tm); tm = setInterval(load, refreshMs); }
  $('#grid').replaceChildren(...cards);

  const r = d.recommendation;
  $('#rec').hidden = false;
  $('#recic').replaceChildren(svg(IC.spark));
  $('#rect').textContent = r.title; $('#rectx').textContent = r.text;
  const btn = $('#recbtn'); btn.textContent = r.button; btn.disabled = false;
  btn.onclick = async () => {
    if (r.action === 'flash') { btn.disabled = true; try { await api('scan/start', { mode: 'flash' }); toast('Análise iniciada.'); } catch (e) { toast('Não consegui iniciar: ' + e.message); } await openApp('smart'); }
    else if (r.action === 'realtime') { await toggleRT(); }
    else if (r.action === 'cleanmem') { await cleanMem(); }
    else openApp(r.page || '');
  };
}
async function cleanMem() {
  if (busy) return; busy = true; toast('Limpando a memória…');
  try {
    const r = await api('mem/clean', { mode: 'normal', prompt: false });
    if (r.needs_admin && r.steps.every(x => !x.ok)) toast('Precisa de permissão de administrador. Abra Memória no aplicativo para continuar.');
    else toast(r.freed > 0 ? 'Memória liberada: ' + (r.freed / 1048576 >= 1024 ? gb(r.freed) : Math.round(r.freed / 1048576) + ' MB') : 'Memória já estava otimizada.');
  } catch (e) { toast('Não consegui limpar: ' + e.message); }
  busy = false; load();
}
async function toggleRT() {
  if (busy) return; busy = true;
  try {
    const cur = $('.sw') && $('.sw').classList.contains('on');
    await api('realtime', { On: !cur });
    toast(!cur ? 'Proteção em tempo real ligada.' : 'Proteção em tempo real desligada.');
  } catch (e) { toast('Não consegui alterar: ' + e.message); }
  busy = false; load();
}

$('#fapp').append(svg(IC.app)); $('#fset').append(svg(IC.gear));
$('#fapp').onclick = $('#fopen').onclick = () => openApp('');
$('#fset').onclick = () => openApp('settings');
// janelinha da bandeja: some ao clicar fora (a janela principal não tem esse comportamento)
window.addEventListener('blur', () => setTimeout(() => { if (!document.hasFocus()) window.close(); }, 250));
document.addEventListener('keydown', e => { if (e.key === 'Escape') window.close(); });
load();
