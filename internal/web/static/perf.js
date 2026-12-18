'use strict';
// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
// Departamento "Desempenho e saúde": visão geral, memória (limpeza normal/forçada), processos, bateria,
// erros do sistema e a tela Personalizar. Só lê o sistema; as ações (limpar, encerrar) pedem confirmação.

const PERF_NAV = [
  ['Desempenho'],
  ['perf', 'Visão geral'], ['memory', 'Memória'], ['procs', 'Processos'], ['battery', 'Bateria e energia'], ['events', 'Erros e eventos'],
];
const PERF_NAV_MORE = [['customize', 'Personalizar']];
const PERF_IC = {
  perf: ['M3 12h4l3-8 4 16 3-8h4'],
  memory: ['M4 8h16v8H4z', 'M8 8v8', 'M12 8v8', 'M16 8v8', 'M6 16v2', 'M10 16v2', 'M14 16v2', 'M18 16v2'],
  procs: ['M4 5h16v4H4z', 'M4 11h16v4H4z', 'M4 17h10v2H4z'],
  battery: ['M3 8h15v8H3z', 'M18 10.5h2v3h-2', 'M12 9.5l-2.5 3H12l-1 2.5'],
  events: ['M12 3l9.5 16.5h-19z', 'M12 10v4', 'M12 17h.01'],
  customize: ['M4 7h10', 'M18 7h2', 'M4 17h2', 'M10 17h10', 'M16 4.5v5', 'M8 14.5v5'],
};

const GB = n => (n / 1073741824).toLocaleString('pt-BR', { maximumFractionDigits: 1 }) + ' GB';
const MBGB = n => n >= 1073741824 ? GB(n) : Math.round(n / 1048576) + ' MB';
const SPD = b => b >= 1048576 ? (b / 1048576).toFixed(1) + ' MB/s' : Math.max(0, Math.round(b / 1024)) + ' KB/s';
const UP = hrs => hrs >= 48 ? Math.floor(hrs / 24) + ' dias ' + Math.floor(hrs % 24) + ' h' : hrs >= 1 ? Math.floor(hrs) + ' h ' + Math.round((hrs % 1) * 60) + ' min' : Math.round(hrs * 60) + ' min';
const MINS = m => m >= 60 ? Math.floor(m / 60) + ' h ' + (m % 60) + ' min' : m + ' min';
const isMac = () => /Mac/i.test(navigator.platform || '');

function pbar(label, val, total, cls, right) {
  const f = h('div', { class: 'pfill ' + (cls || '') });
  f.style.width = Math.max(0, Math.min(100, total ? 100 * val / total : 0)) + '%';
  return h('div', { class: 'prow' }, h('div', { class: 'plbl' }, h('span', {}, label), h('b', {}, right != null ? right : '')), h('div', { class: 'ptrack' }, f));
}
function meter(pct, cls) {
  const f = h('div', { class: 'pfill ' + (cls || '') });
  f.style.width = Math.max(0, Math.min(100, pct)) + '%';
  return h('div', { class: 'ptrack thin' }, f);
}
function stat(title, value, sub, cls, onclick, pct, icon) {
  const pa = icon && (PERF_IC[icon] || IC[icon]);
  const ic = pa ? h('span', { class: 'sic' }, svg(pa)) : h('span', { class: 'sic' });
  return h('div', { class: 'card stat ' + (cls || '') + (onclick ? ' clk' : ''), onclick },
    h('div', { class: 'shead' }, ic, h('div', { class: 'k' }, title), cls === 'warn' ? h('span', { class: 'dot' }) : null),
    h('div', { class: 'sval' }, value), pct != null ? meter(pct, cls) : null, h('div', { class: 'k ssub' }, sub || ''));
}
const PG = () => (typeof PREFS === 'object' && PREFS) || {};

// ---------------------------------------------------------------- lista de processos (usada em 3 telas)
function procTable(list, o) {
  o = o || {};
  const rows = list.map(p => h('tr', {},
    h('td', {}, h('b', {}, p.name), h('div', { class: 'k' }, (p.user ? p.user + ' · ' : '') + 'pid ' + p.pid)),
    h('td', { class: 'nw' }, p.cpu.toFixed(1) + '%'), h('td', { class: 'nw' }, MBGB(p.mem), meter(Math.min(100, 100 * p.mem / (o.maxMem || (list[0] ? Math.max(...list.map(x => x.mem)) : 1))))),
    o.noAct ? null : h('td', {}, p.protected
      ? h('span', { class: 'k', title: p.why || '' }, '🔒 ' + (p.why ? 'protegido' : ''))
      : h('button', { class: 'btn ghost', onclick: () => killProc(p, o.after) }, 'Encerrar'))));
  return h('table', { class: 'tbl' }, h('tr', {}, h('th', {}, 'Programa'), h('th', {}, 'CPU'), h('th', {}, 'Memória'), o.noAct ? null : h('th', {}, '')), ...rows);
}
async function killProc(p, after) {
  if (!confirm('Fechar "' + p.name + '"?\n\nTrabalho não salvo nele pode ser perdido.')) return;
  try {
    await api('perf/kill', { pid: p.pid, force: false });
    toast('Pedi para "' + p.name + '" fechar.');
    setTimeout(async () => {
      if (after) await after();
      // ainda aberto? oferece forçar
      try { const l = await api('perf/procs?by=mem&n=200'); if (l.some(x => x.pid === p.pid) && confirm('"' + p.name + '" não fechou. Forçar o encerramento agora?')) { await api('perf/kill', { pid: p.pid, force: true }); toast('Encerrado.'); if (after) await after(); } } catch (e) { }
    }, 2500);
  } catch (e) { toast(e.message); }
}

// ---------------------------------------------------------------- Visão geral
async function perfOverview() {
  const v = $('#view'), box = h('div'), tops = h('div');
  v.append(...head('Desempenho e saúde', 'Como o computador está agora: processador, memória, disco, bateria, rede e há quanto tempo está ligado.'), box, h('h2', {}, 'Quem mais consome agora'), tops);
  const draw = async () => {
    let d; try { d = await api('perf/overview'); } catch (e) { box.replaceChildren(h('div', { class: 'card' }, e.message)); return; }
    const P = d.prefs || PG(), m = d.mem || {}, b = d.battery || {};
    const diskFreePct = d.disk_total ? 100 * d.disk_free / d.disk_total : 100;
    const cards = [
      stat('Processador', Math.round(d.cpu.pct) + '%', d.cpu.info.cores + ' núcleos' + (d.cpu.info.load[0] ? ' · carga ' + d.cpu.info.load[0].toFixed(2) : '') + (d.cpu.temp_c > 0 ? ' · ' + Math.round(d.cpu.temp_c) + '°C' : ''), d.cpu.pct > 90 || (d.cpu.temp_c >= P.warn_temp_c) ? 'warn' : '', () => go('procs'), d.cpu.pct, 'procs'),
      stat('Memória', Math.round(m.pressure || 0) + '%', GB(m.used) + ' em uso de ' + GB(m.total), (m.pressure || 0) > P.warn_ram_pct ? 'warn' : '', () => go('memory'), m.pressure || 0, 'memory'),
      stat('Disco', GB(d.disk_free), 'livres de ' + GB(d.disk_total), diskFreePct < P.warn_disk_pct ? 'warn' : '', () => go('space'), 100 - diskFreePct, 'space'),
      b.present ? stat('Bateria', b.percent + '%', (b.charging ? 'carregando' : b.full ? 'carregada' : 'na bateria') + (b.verdict ? ' · saúde ' + b.verdict.toLowerCase() : ''), b.percent <= P.warn_battery_pct && !b.charging ? 'warn' : '', () => go('battery'), b.percent, 'battery')
        : stat('Energia', 'Tomada', 'sem bateria neste computador', '', null, null, 'battery'),
      stat('Rede', d.net.known ? '↓ ' + SPD(d.net.down_bps) : '…', d.net.known ? '↑ ' + SPD(d.net.up_bps) : 'medindo', '', () => go('net'), null, 'net'),
      stat('Tempo ligado', d.uptime_hours > 0 ? UP(d.uptime_hours) : '—', d.boot && d.uptime_hours > 0 ? 'desde ' + dt(d.boot) : 'o sistema não informa', P.uptime_warn_days && d.uptime_hours > P.uptime_warn_days * 24 ? 'warn' : '', null, null, 'history'),
    ];
    const tips = [];
    if (P.uptime_warn_days && d.uptime_hours > P.uptime_warn_days * 24) tips.push('Ligado há ' + Math.floor(d.uptime_hours / 24) + ' dias: reiniciar libera memória e aplica atualizações.');
    if ((m.pressure || 0) > P.warn_ram_pct) tips.push('A memória está quase toda em uso: faça uma limpeza em Memória ou feche programas pesados.');
    if (diskFreePct < P.warn_disk_pct) tips.push('Pouco espaço livre em disco: use a Lupa de Espaço e a Limpeza.');
    if (b.present && b.health_pct > 0 && b.health_pct < 80) tips.push('A bateria está com ' + Math.round(b.health_pct) + '% da capacidade original.');
    box.replaceChildren(h('div', { class: 'cards' }, ...cards), tips.length ? h('div', { class: 'card' }, h('b', {}, 'Sugestões'), ...tips.map(t => h('div', { class: 'k tip' }, '• ' + t))) : h('div', { class: 'card ok' }, '✔ Tudo dentro dos seus limites. (Ajuste os limites em Personalizar.)'));
  };
  const drawTop = async () => {
    try {
      const [a, c] = await Promise.all([api('perf/procs?by=mem&n=5'), api('perf/procs?by=cpu&n=5')]);
      tops.replaceChildren(h('div', { class: 'two' }, h('div', {}, h('div', { class: 'k' }, 'Mais memória'), procTable(a, { noAct: true })), h('div', {}, h('div', { class: 'k' }, 'Mais processador'), procTable(c, { noAct: true }))),
        h('div', { style: 'margin-top:10px' }, h('button', { class: 'btn ghost', onclick: () => go('procs') }, 'Ver todos os processos')));
    } catch (e) { tops.replaceChildren(h('div', { class: 'card' }, e.message)); }
  };
  await draw(); drawTop();
  timer = setInterval(() => { draw(); drawTop(); }, 5000);
}

// ---------------------------------------------------------------- Memória
async function perfMemory() {
  const v = $('#view'), info = h('div'), result = h('div'), list = h('div');
  v.append(...head('Memória', 'Veja o que está usando a memória e libere o que não precisa. Nada é fechado sem você escolher.'), info, h('div', { class: 'row' }, h('button', { class: 'btn', id: 'mclean' }, 'Limpar memória'), h('button', { class: 'btn red', id: 'mforce' }, 'Limpeza forçada')), result, h('h2', {}, 'Quem mais usa memória'), list);
  const drawInfo = async () => {
    const d = await api('perf/overview'), m = d.mem;
    info.replaceChildren(h('div', { class: 'cards' }, gauge('Pressão da memória', m.pressure || 0, GB(m.used) + ' em uso de ' + GB(m.total))),
      h('div', { class: 'card' },
        pbar('Em uso por programas', m.used, m.total, (m.pressure || 0) > (PG().warn_ram_pct || 90) ? 'warn' : '', GB(m.used)),
        pbar('Cache (o sistema devolve sozinho quando precisa)', m.cached, m.total, 'cache', GB(m.cached)),
        pbar('Livre', m.free, m.total, 'free', GB(m.free)),
        m.swap_total ? pbar('Arquivo de troca (swap)', m.swap_used, m.swap_total, m.swap_used > m.swap_total * .6 ? 'warn' : '', GB(m.swap_used) + ' de ' + GB(m.swap_total)) : null,
        h('p', { class: 'k' }, 'Cache não é desperdício: ele deixa tudo mais rápido e é devolvido na hora que um programa pede. A limpeza serve para quando a memória está apertada.')));
  };
  const drawList = async () => { try { list.replaceChildren(procTable(await api('perf/procs?by=mem&n=12'), { after: async () => { await drawList(); await drawInfo(); } })); } catch (e) { list.replaceChildren(h('div', { class: 'card' }, e.message)); } };
  const showResult = (r) => {
    const gained = r.freed > 0;
    result.replaceChildren(h('div', { class: 'card ' + (gained ? 'ok' : '') },
      h('b', {}, gained ? 'Memória liberada: ' + MBGB(r.freed) : 'A memória já estava bem aproveitada'),
      h('div', { class: 'k' }, 'Livre antes: ' + GB(r.before.free) + ' → depois: ' + GB(r.after.free) + ' · disponível: ' + GB(r.before.available) + ' → ' + GB(r.after.available)),
      ...r.steps.map(s => h('div', { class: 'step' + (s.ok ? '' : ' bad') }, (s.ok ? '✔ ' : '✖ ') + s.name + (s.note ? ' — ' + s.note : ''))),
      r.needs_admin && isMac() ? h('button', { class: 'btn', onclick: () => run(r.mode, true) }, 'Pedir a senha do macOS e tentar de novo') : null),
      r.suggest && r.suggest.length ? h('div', { class: 'card' }, h('b', {}, 'Programas que mais seguram memória'), h('div', { class: 'k' }, 'Se não está usando algum deles, feche aqui. Eu nunca fecho nada sozinho.'),
        procTable(r.suggest, { after: async () => { await drawList(); await drawInfo(); } })) : null);
  };
  const run = async (mode, prompt) => {
    if (mode === 'forced' && !prompt && !confirm('Limpeza forçada vai mais fundo no sistema (cache completo, páginas modificadas e swap) e pode deixar o computador mais lento por alguns segundos enquanto o cache é refeito.\n\nNenhum programa será fechado. Continuar?')) return;
    if (isMac() && !prompt && !confirm('O macOS vai pedir sua senha de administrador para liberar a memória em cache. Continuar?')) return;
    const bn = $('#mclean'), bf = $('#mforce'); bn.disabled = bf.disabled = true;
    result.replaceChildren(h('div', { class: 'card' }, mode === 'forced' ? 'Fazendo a limpeza forçada… (pode levar alguns segundos)' : 'Limpando a memória…'));
    try { showResult(await api('mem/clean', { mode, prompt: !!(prompt || isMac()) })); } catch (e) { result.replaceChildren(h('div', { class: 'card' }, e.message)); }
    bn.disabled = bf.disabled = false; drawInfo(); drawList();
  };
  $('#mclean').onclick = () => run('normal', false); $('#mforce').onclick = () => run('forced', false);
  await drawInfo(); drawList();
  timer = setInterval(() => { drawInfo(); }, 6000);
}

// ---------------------------------------------------------------- Processos
async function perfProcs() {
  const v = $('#view'), box = h('div'); let by = 'mem', q = '';
  const search = h('input', { type: 'search', placeholder: 'Filtrar por nome', oninput: e => { q = e.target.value.toLowerCase(); draw(); } });
  const sel = h('select', { onchange: e => { by = e.target.value; draw(); } }, h('option', { value: 'mem' }, 'Ordenar por memória'), h('option', { value: 'cpu' }, 'Ordenar por processador'));
  v.append(...head('Processos', 'Todos os programas em execução, do que mais pesa para o que menos pesa. Os protegidos (sistema, sessão e o próprio QuanticoShield) não podem ser fechados.'), h('div', { class: 'row' }, search, sel), box);
  const draw = async () => {
    try { let l = await api('perf/procs?by=' + by + '&n=120'); if (q) l = l.filter(p => p.name.toLowerCase().includes(q) || String(p.pid) === q); box.replaceChildren(procTable(l, { after: draw })); }
    catch (e) { box.replaceChildren(h('div', { class: 'card' }, e.message)); }
  };
  await draw(); timer = setInterval(draw, 5000);
}

// ---------------------------------------------------------------- Bateria
async function perfBattery() {
  const v = $('#view'), box = h('div');
  v.append(...head('Bateria e energia', 'Carga, saúde (desgaste), ciclos e temperatura.'), box);
  const draw = async () => {
    let b; try { b = await api('perf/battery'); } catch (e) { box.replaceChildren(h('div', { class: 'card' }, e.message)); return; }
    if (!b.present) { box.replaceChildren(h('div', { class: 'card' }, 'Este computador não tem bateria (ou o sistema não a informa). Está ligado na tomada.')); return; }
    const P = PG(), tips = [], cards = [];
    cards.push(stat('Carga', b.percent + '%', b.full ? 'totalmente carregada' : b.charging ? 'carregando' : 'usando a bateria', b.percent <= P.warn_battery_pct && !b.charging ? 'warn' : ''));
    if (b.minutes_left >= 0 && !b.on_ac) cards.push(stat('Tempo restante', MINS(b.minutes_left), 'estimativa do sistema'));
    if (b.health_pct > 0) cards.push(stat('Saúde', Math.round(b.health_pct) + '%', (b.verdict || '') + (b.full_mwh ? ' · ' + b.full_mwh + ' de ' + b.design_mwh + (isMac() ? ' mAh' : ' mWh') : ''), b.health_pct < 80 ? 'warn' : ''));
    if (b.cycles >= 0) cards.push(stat('Ciclos de carga', String(b.cycles), b.cycles > 1000 ? 'acima do esperado' : b.cycles > 500 ? 'uso intenso' : 'normal', b.cycles > 1000 ? 'warn' : ''));
    if (b.temp_c > 0) cards.push(stat('Temperatura', Math.round(b.temp_c) + '°C', b.temp_c > 40 ? 'quente' : 'normal', b.temp_c > 45 ? 'warn' : ''));
    if (b.health_pct > 0 && b.health_pct < 80) tips.push('A capacidade caiu para ' + Math.round(b.health_pct) + '% da original: a bateria dura menos. Considere trocar.');
    if (b.cycles > 1000) tips.push('Passou de 1000 ciclos, que é a vida útil típica de baterias de notebook.');
    if (b.temp_c > 45) tips.push('Bateria quente: evite deixar o computador sobre cobertor ou no sol.');
    if (b.percent >= 95 && b.on_ac) tips.push('Para prolongar a vida útil, evite deixar sempre em 100% na tomada (use o limite de carga do fabricante, se houver).');
    box.replaceChildren(h('div', { class: 'cards' }, ...cards), tips.length ? h('div', { class: 'card' }, h('b', {}, 'Dicas'), ...tips.map(t => h('div', { class: 'k tip' }, '• ' + t))) : h('div', { class: 'card ok' }, '✔ Bateria em bom estado.'));
  };
  await draw(); timer = setInterval(draw, 15000);
}

// ---------------------------------------------------------------- Erros e eventos
async function perfEvents() {
  const v = $('#view'), box = h('div'); let ev = [], lvl = 'all';
  const sel = h('select', { onchange: e => { lvl = e.target.value; draw(); } }, h('option', { value: 'all' }, 'Todos'), h('option', { value: 'critical' }, 'Críticos'), h('option', { value: 'crash' }, 'Travamentos'), h('option', { value: 'error' }, 'Erros'));
  v.append(...head('Erros e eventos', 'Erros, falhas e travamentos recentes registrados pelo sistema (últimos dias). Só leitura: nada é apagado nem enviado.'), h('div', { class: 'row' }, sel), box);
  const draw = () => {
    const l = ev.filter(e => lvl === 'all' || e.level === lvl);
    const bySrc = {}; ev.forEach(e => bySrc[e.source] = (bySrc[e.source] || 0) + 1);
    const top = Object.entries(bySrc).sort((a, b) => b[1] - a[1]).slice(0, 5);
    box.replaceChildren(
      h('div', { class: 'cards' }, stat('Total', String(ev.length), 'eventos recentes'), stat('Críticos', String(ev.filter(e => e.level === 'critical').length), 'falhas graves', ev.some(e => e.level === 'critical') ? 'warn' : ''), stat('Travamentos', String(ev.filter(e => e.level === 'crash').length), 'programas que fecharam sozinhos')),
      top.length ? h('div', { class: 'card' }, h('b', {}, 'Quem mais dá erro'), ...top.map(([s, n]) => h('div', { class: 'k' }, s + ' — ' + n))) : null,
      l.length ? h('table', { class: 'tbl' }, h('tr', {}, h('th', {}, 'Quando'), h('th', {}, ''), h('th', {}, 'Origem'), h('th', {}, 'Mensagem')),
        ...l.map(e => h('tr', {}, h('td', { class: 'nw' }, dt(e.time)), h('td', {}, tag(e.level === 'error' ? 'WARN' : 'CRIT', e.level === 'critical' ? 'CRÍTICO' : e.level === 'crash' ? 'TRAVOU' : 'ERRO')), h('td', { class: 'nw' }, e.source), h('td', { class: 'mono' }, e.message))))
        : h('div', { class: 'card ok' }, '✔ Nenhum evento deste tipo recentemente.'));
  };
  box.replaceChildren(h('div', { class: 'card' }, 'Lendo o registro do sistema…'));
  try { ev = await api('perf/events'); draw(); } catch (e) { box.replaceChildren(h('div', { class: 'card' }, e.message)); }
}

// ---------------------------------------------------------------- Personalizar
async function perfCustomize() {
  const v = $('#view'); let r;
  try { r = await api('prefs'); } catch (e) { v.append(h('div', { class: 'card' }, e.message)); return; }
  const P = r.prefs, hidden = new Set(P.hidden_pages || []);
  let tray = (P.tray_cards || []).slice();
  const names = { disk: 'Disco', memory: 'Memória', battery: 'Bateria', cpu: 'Processador e temperatura', net: 'Rede', protection: 'Proteção em tempo real', uptime: 'Tempo ligado' };
  // menu lateral: um interruptor por tela, agrupado por departamento
  const side = h('div', { class: 'card' });
  let grp = null;
  for (const n of NAV) {
    if (!n[1]) { grp = h('div', { class: 'cgrp' }, h('b', {}, n[0])); side.append(grp); continue; }
    if (n[0] === 'settings' || n[0] === 'customize') continue;
    const cb = h('input', { type: 'checkbox', checked: !hidden.has(n[0]), onchange: e => { e.target.checked ? hidden.delete(n[0]) : hidden.add(n[0]); } });
    side.append(h('label', { class: 'copt' }, cb, h('span', {}, n[1])));
  }
  const trayBox = h('div', { class: 'card' });
  const drawTray = () => {
    const all = [...tray, ...r.tray_card_ids.filter(x => !tray.includes(x))];
    trayBox.replaceChildren(...all.map(id => {
      const on = tray.includes(id), i = tray.indexOf(id);
      return h('div', { class: 'copt' }, h('input', { type: 'checkbox', checked: on, onchange: e => { if (e.target.checked) tray.push(id); else tray = tray.filter(x => x !== id); drawTray(); } }), h('span', {}, names[id] || id),
        on ? h('span', { class: 'mv' }, h('button', { class: 'btn ghost', disabled: i === 0, onclick: () => { [tray[i - 1], tray[i]] = [tray[i], tray[i - 1]]; drawTray(); } }, '↑'), h('button', { class: 'btn ghost', disabled: i === tray.length - 1, onclick: () => { [tray[i + 1], tray[i]] = [tray[i], tray[i + 1]]; drawTray(); } }, '↓')) : null);
    }));
  };
  drawTray();
  const num = (key, min, max) => h('input', { type: 'number', min, max, value: P[key], oninput: e => { P[key] = parseInt(e.target.value, 10); } });
  const lim = h('div', { class: 'card' },
    h('div', { class: 'set' }, h('div', {}, 'Avisar disco quando restar menos de (%)', h('span', {}, 'espaço livre')), num('warn_disk_pct', 1, 50)),
    h('div', { class: 'set' }, h('div', {}, 'Avisar memória quando passar de (%)', h('span', {}, 'memória em uso')), num('warn_ram_pct', 50, 99)),
    h('div', { class: 'set' }, h('div', {}, 'Avisar bateria baixa em (%)', h('span', {}, 'só quando não está carregando')), num('warn_battery_pct', 5, 60)),
    h('div', { class: 'set' }, h('div', {}, 'Avisar temperatura acima de (°C)', h('span', {}, 'quando o sistema informa')), num('warn_temp_c', 50, 110)),
    h('div', { class: 'set' }, h('div', {}, 'Sugerir reiniciar após (dias ligado)', h('span', {}, '0 = nunca sugerir')), num('uptime_warn_days', 0, 365)),
    h('div', { class: 'set' }, h('div', {}, 'Atualizar o painel da bandeja a cada (s)', h('span', {}, 'de 2 a 60')), num('panel_refresh_sec', 2, 60)));
  const save = async () => {
    try {
      const out = await api('prefs/save', { ...P, hidden_pages: [...hidden], tray_cards: tray });
      PREFS = out.prefs; rebuildNav(); toast('Preferências salvas.');
    } catch (e) { toast(e.message); }
  };
  v.append(...head('Personalizar', 'Escolha o que aparece e quando o QuanticoShield avisa. Isso só muda a aparência e os avisos — a proteção continua igual.'),
    h('h2', {}, 'Menu lateral'), h('p', { class: 'sub' }, 'Desmarque o que você não usa. Configurações e Personalizar sempre ficam visíveis.'), side,
    h('h2', {}, 'Painel rápido da bandeja'), h('p', { class: 'sub' }, 'Os cartões que aparecem ao clicar no ícone, na ordem que você escolher.'), trayBox,
    h('h2', {}, 'Limites de alerta'), lim,
    h('div', { class: 'row', style: 'margin-top:14px' }, h('button', { class: 'btn', onclick: save }, 'Salvar'), h('button', { class: 'btn ghost', onclick: async () => { if (!confirm('Voltar tudo ao padrão?')) return; try { const o = await api('prefs/reset', {}); PREFS = o.prefs; rebuildNav(); go('customize'); } catch (e) { toast(e.message); } } }, 'Restaurar padrão')));
}

const PERFVIEWS = { perf: perfOverview, memory: perfMemory, procs: perfProcs, battery: perfBattery, events: perfEvents, customize: perfCustomize };
