'use strict';
// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
// Páginas das ferramentas (design v2). Ações destrutivas usam índices/IDs da última análise.

const head = (t, s) => [h('h1', {}, t), h('p', { class: 'sub' }, s)];
const busy = (box, t) => box.replaceChildren(h('div', { class: 'card' }, t || 'Analisando…'));
const checks = () => [...document.querySelectorAll('input.chk:checked')];
const gbfmt = n => fmt(n);

// tela "analisando…" com ilustração pequena e anel verde na doca
async function working(key, title, sub, job, minMs) {
  const v = $('#view'); setBack('Recomeçar', () => go(page));
  v.replaceChildren(h('div', { class: 'working' }, art(key, 'small'), h('div', {}, h('h2', {}, title), h('p', { class: 'sub' }, sub))));
  dock.set({ state: 'run', label: 'Parar', onclick: () => go(page) });
  const t0 = Date.now(), cur = page; let r, err;
  try { r = await job(); } catch (e) { err = e; }
  const w = (minMs || 900) - (Date.now() - t0); if (w > 0) await sleep(w);
  if (page !== cur) throw new Error('cancelado');
  if (err) { toast(err.message); go(page); throw err; }
  return r;
}
function listItem(o, i) {
  return h('div', { class: 'item' + (o.cls ? ' ' + o.cls : ''), style: `animation-delay:${Math.min(i, 14) * 30}ms`, onmouseenter: o.onenter, onmouseleave: o.onleave },
    o.check ? h('input', { type: 'checkbox', class: 'chk', checked: !!o.checked, 'data-i': o.i != null ? o.i : i, 'data-id': o.id || false, onchange: o.onchange }) : null,
    h('div', { class: 'tile', style: o.tile ? 'background:' + o.tile : '' }, svg(o.icon || ICON_DIR)),
    h('div', { class: 'nm' }, h('b', {}, o.name), h('span', {}, o.sub || '')), o.size != null ? h('div', { class: 'sz' }, typeof o.size === 'number' ? fmt(o.size) : o.size) : null,
    o.right || (o.onclick ? h('span', { class: 'chev', onclick: o.onclick }, '›') : null));
}

function cleanPage(group, key, title, sub, feats, emptyMsg) {
  return async function () {
    const v = $('#view');
    v.append(intro(key, title, sub, feats));
    dock.set({ state: 'idle', label: 'Analisar', onclick: async () => {
      let cats; try { cats = await working(key, 'Analisando…', 'Medindo o que pode ser limpo com segurança.', async () => ((await api('tools/junk')) || []).filter(c => c.group === group)); } catch (e) { return; }
      const sel = new Set(cats.filter(c => c.size > 0 && !c.skipped).map(c => c.id));
      const tot = () => cats.filter(c => sel.has(c.id)).reduce((a, c) => a + c.size, 0);
      const draw = () => dock.set({ state: sel.size ? 'ready' : 'off', label: 'Limpar', info: sel.size ? [fmt(tot()), 'selecionado'] : null, onclick: async () => {
        if (!confirm('Limpar os itens selecionados? São caches/temporários que se recriam.')) return;
        const res = await api('tools/junk/clean', { ids: [...sel] }); const f = res.reduce((a, x) => a + x.freed, 0);
        $('#view').replaceChildren(h('div', { class: 'center', style: 'margin-top:60px' }, miniArt(key), h('h1', {}, 'Concluído'), h('p', { class: 'sub', style: 'margin:0 auto' }, fmt(f) + ' liberados.')));
        dock.set({ state: 'idle', label: 'Analisar', onclick: () => go(page) }); } });
      v.replaceChildren(h('div', { class: 'lst' }, h('h1', {}, title), h('p', { class: 'sub' }, cats.length ? 'Selecione o que limpar.' : emptyMsg),
        ...cats.map((c, i) => listItem({ name: c.name, sub: c.desc + (c.skipped ? ' — ' + c.skipped : ''), size: c.size, check: true, checked: sel.has(c.id) && true, id: c.id, icon: IC[key], onchange: e => { e.target.checked ? sel.add(c.id) : sel.delete(c.id); draw(); } }, i))));
      v.querySelectorAll('.chk').forEach((x, i) => { x.disabled = !!cats[i].skipped || cats[i].size === 0; });
      draw();
    } });
  };
}

const TOOLVIEWS = {
  clean_sistema: cleanPage('sistema', 'clean_sistema', 'Sistema', 'Limpe o sistema para obter desempenho máximo e recuperar espaço.', [['Otimize o sistema', 'Remove caches, logs antigos e temporários para liberar espaço e melhorar o desempenho.', 'a'], ['Sem risco para seus arquivos', 'Só pastas conhecidas são tocadas; documentos, fotos e downloads ficam intactos.', 'c']], 'Nada para limpar aqui.'),
  clean_mail: cleanPage('mail', 'clean_mail', 'Anexos do Mail', 'Remove cópias locais de downloads e anexos do app de e-mail.', [['Ganhe espaço em disco local', 'Os anexos continuam no servidor de e-mail; as mensagens não são afetadas.', 'a']], 'Este sistema não tem a pasta de anexos do app Mail (recurso do macOS).'),
  clean_lixo: cleanPage('lixo', 'clean_lixo', 'Lixeira', 'Esvazie a lixeira do usuário de uma vez.', [['Esvazie a Lixeira de uma vez', 'Você não precisa procurar e esvaziar cada lixeira individualmente.', 'a'], ['Recupere espaço', 'Itens que você apagou continuam ocupando disco até a lixeira ser esvaziada.', 'c']], 'Sem lixeira para esvaziar.'),

  async space() {
    const v = $('#view'); let hist = [], fwd = [], cur = '', items = [], cl = null;
    const path = h('div', { class: 'path' }), bk = h('button', { disabled: true }, '‹'), fw = h('button', { disabled: true }, '›');
    const list = h('div', { class: 'lst' }), mapBox = h('div', { class: 'bubbles' }), disk = h('div', { class: 'disk' });
    v.append(h('div', { class: 'lens' }, h('div', { class: 'left' }, h('div', { class: 'navrow' }, bk, fw, path), list, disk), mapBox));
    setBack('Recomeçar', () => go('space'));
    api('system').then(s => { if (s.disk_total) { const used = s.disk_total - s.disk_free; disk.replaceChildren(h('div', {}, 'Volume: ' + fmt(s.disk_total) + ' · ' + fmt(used) + ' em uso'), h('div', { class: 'bar' }, h('i', { style: 'width:' + Math.round(used / s.disk_total * 100) + '%' }))); const m = $('#m-space'); if (m) m.textContent = fmt(s.disk_total); } }).catch(() => { });
    const load = async (p, push) => {
      list.replaceChildren(h('div', { class: 'k', style: 'padding:14px' }, 'Medindo…')); mapBox.replaceChildren();
      dock.set({ state: 'run', label: '…', hidden: false });
      try {
        const r = await api('tools/space', { path: p || '' }); if (page !== 'space') return;
        if (push && cur) { hist.push(cur); fwd = []; } cur = r.path; items = r.items; path.textContent = cur; bk.disabled = !hist.length; fw.disabled = !fwd.length;
        list.replaceChildren(...items.slice(0, 120).map((it, i) => listItem({ name: it.name, sub: it.dir ? it.files.toLocaleString('pt-BR') + ' itens' : 'arquivo', size: it.size, icon: it.dir ? ICON_DIR : ICON_FILE, tile: it.dir ? '' : 'linear-gradient(135deg,#b0c4d8,#7a93ad)', cls: 'row' + i, onenter: () => cl && cl.hl(i, true), onleave: () => cl && cl.hl(i, false), onclick: it.dir ? () => load(it.path, true) : null }, i)));
        cl = bubbleMap({ name: cur.split(/[\\/]/).filter(Boolean).pop() || cur }, items, it => load(it.path, true), (i, on) => { const r = list.querySelector('.row' + i); r && r.classList.toggle('hl', on); });
        mapBox.replaceWith(cl.el); mapBox.className = cl.el.className;
        dock.set({ state: 'off', label: 'Remover', hidden: false });
      } catch (e) { list.replaceChildren(h('div', { class: 'card' }, e.message)); }
    };
    bk.onclick = () => { if (hist.length) { fwd.push(cur); load(hist.pop(), false); } };
    fw.onclick = () => { if (fwd.length) { hist.push(cur); load(fwd.pop(), false); } };
    load('', false);
  },

  async large() {
    const v = $('#view');
    v.append(intro('large', 'Fundo do Baú', 'Encontre arquivos grandes e antigos que estão ocupando espaço sem você usar.', [['Veja o que mais pesa', 'Lista arquivos acima de 100 MB sem uso há mais de 90 dias, do maior para o menor.', 'a'], ['Vai para a Lixeira', 'O que você escolher é movido para a lixeira — dá para recuperar.', 'c']]));
    dock.set({ state: 'idle', label: 'Analisar', onclick: async () => {
      let l; try { l = await working('large', 'Buscando arquivos grandes e antigos…', 'Isso pode levar alguns instantes.', async () => (await api('tools/large', { min_mb: 100, older_days: 90 })) || [], 1500); } catch (e) { return; }
      if (!l.length) { v.replaceChildren(h('div', { class: 'center', style: 'margin-top:60px' }, h('h1', {}, 'Nada encontrado'), h('p', { class: 'sub', style: 'margin:0 auto' }, 'Nenhum arquivo acima de 100 MB sem uso há 90 dias.'))); dock.set({ state: 'idle', label: 'Analisar', onclick: () => go('large') }); return; }
      const T = { 'Compactados': /\.(zip|rar|7z|gz|tgz|bz2|xz|tar|dmg|iso|pkg)$/i, 'Filmes': /\.(mp4|mov|mkv|avi|webm|m4v)$/i, 'Músicas': /\.(mp3|wav|flac|aac|m4a)$/i, 'Documentos': /\.(pdf|docx?|xlsx?|pptx?|psd|ai|txt|csv)$/i };
      const typeOf = f => Object.keys(T).find(k => T[k].test(f.path)) || 'Outros';
      const BIG = 1 << 30, MID = 300 << 20; const sizeOf = f => f.size >= BIG ? 'Imenso (> 1 GB)' : f.size >= MID ? 'Médio (> 300 MB)' : 'Pequeno';
      let ord = 'size-', filt = ['Todos', ''], q = ''; const sel = new Set(), body = h('div', { class: 'lst' });
      const side = h('div', { class: 'filters' });
      const upd = () => { const tot = [...sel].reduce((a, i) => a + l[i].size, 0); dock.set({ state: sel.size ? 'ready' : 'off', label: 'Remover', info: sel.size ? [fmt(tot), sel.size + ' item(ns)'] : null, onclick: async () => {
        if (!confirm(sel.size + ' arquivo(s) irão para a lixeira. Continuar?')) return;
        try { const r = await api('tools/large/trash', { idx: [...sel] }); toast(`${r.moved} movido(s) · ${fmt(r.freed)} liberados`); go('large'); } catch (e) { toast(e.message); } } }); };
      const drawFilters = () => { const grp = (title, fn) => { const m = {}; l.forEach(f => m[fn(f)] = (m[fn(f)] || 0) + f.size); return [h('h4', {}, title), ...Object.entries(m).map(([k, n]) => h('div', { class: 'fl' + (filt[0] === title && filt[1] === k ? ' on' : ''), onclick: () => { filt = [title, k]; drawFilters(); drawList(); } }, h('span', {}, k), h('span', {}, fmt(n))))]; };
        side.replaceChildren(h('div', { class: 'fl' + (filt[0] === 'Todos' ? ' on' : ''), onclick: () => { filt = ['Todos', '']; drawFilters(); drawList(); } }, h('span', {}, 'Todos os Arquivos'), h('span', {}, fmt(l.reduce((a, f) => a + f.size, 0)))), ...grp('Por Tipo', typeOf), ...grp('Por Tamanho', sizeOf)); };
      const drawList = () => { const rows = l.map((f, i) => [f, i]).filter(([f]) => (filt[0] === 'Todos' || (filt[0] === 'Por Tipo' ? typeOf(f) : sizeOf(f)) === filt[1]) && (!q || f.path.toLowerCase().includes(q))).sort(cmpFor(ord, ([f]) => ({ size: f.size, name: baseName(f.path), path: f.path, date: -f.age_days })));
        body.replaceChildren(h('div', { class: 'lhead' }, h('h1', {}, filt[0] === 'Todos' ? 'Todos os Arquivos' : filt[1]), sortSel(['size-', 'size+', 'name+', 'name-', 'date-', 'date+', 'path+'], ord, o => { ord = o; drawList(); })), ...rows.map(([f, i], k) => listItem({ name: f.path.split(/[\\/]/).pop(), sub: f.path + ' · ' + f.age_days + ' dias', size: f.size, icon: ICON_FILE, tile: 'linear-gradient(135deg,#b0c4d8,#7a93ad)', check: true, i, checked: sel.has(i), onchange: e => { e.target.checked ? sel.add(i) : sel.delete(i); upd(); } }, k))); };
      v.replaceChildren(h('div', { class: 'split' }, side, body)); setSearch(s => { q = s; drawList(); }); setBack('Voltar', () => go('large')); drawFilters(); drawList(); upd();
    } });
  },

  async shred() {
    const v = $('#view'), p = h('input', { type: 'text', placeholder: '/caminho/completo/do/arquivo', style: 'max-width:420px' }), n = h('input', { type: 'number', value: 3, min: 1, max: 7, style: 'width:70px' });
    v.append(intro('shred', 'Triturador', 'Apague arquivos sensíveis de forma definitiva: o conteúdo é sobrescrito antes de remover.', [['Sobrescreve com dados aleatórios', 'De 1 a 7 passadas antes de apagar o arquivo.', 'a'], ['Não passa pela Lixeira', 'Não há como desfazer. Pastas do sistema, ~/.ssh e links são recusados.', 'd']],
      h('div', {}, h('div', { class: 'k', style: 'margin-bottom:4px' }, 'Arquivo a triturar'), p, h('div', { class: 'row', style: 'margin-top:8px' }, 'Passadas', n), h('p', { class: 'k', style: 'max-width:440px' }, 'Em SSD, APFS, Btrfs e discos com cópia-na-escrita a sobrescrita não garante apagar fisicamente; use também criptografia de disco. Disponível só no painel local.'))));
    dock.set({ state: 'ready', label: 'Triturar', onclick: async () => {
      if (!p.value.trim()) return toast('Informe o arquivo');
      if (!confirm('Triturar ' + p.value + '? Não há como desfazer.')) return;
      try { await api('tools/shred', { path: p.value.trim(), passes: +n.value || 3, confirm: true }); toast('Arquivo triturado'); p.value = ''; } catch (e) { toast(e.message); } } });
  },

  async apps() {
    const v = $('#view'); let apps = [], filt = 'Todos', q = '', ord = 'name+';
    const side = h('div', { class: 'filters' }), body = h('div', { class: 'lst' });
    v.append(h('div', { class: 'split' }, side, body)); setBack('Voltar', () => go('smart'));
    body.append(h('div', { class: 'k', style: 'padding:14px' }, 'Listando aplicativos…'));
    try { apps = (await api('tools/apps')) || []; } catch (e) { return body.replaceChildren(h('div', { class: 'card' }, e.message)); }
    const ok = a => (filt === 'Todos' || (filt === 'Removíveis' ? a.removable : filt === 'Protegidos' ? !a.removable : a.source === filt)) && (!q || a.name.toLowerCase().includes(q));
    const draw = () => {
      const cnt = f => apps.filter(a => f === 'Todos' || (f === 'Removíveis' ? a.removable : f === 'Protegidos' ? !a.removable : a.source === f)).length;
      const srcs = [...new Set(apps.map(a => a.source))];
      side.replaceChildren(...['Todos', 'Removíveis', 'Protegidos'].map(f => h('div', { class: 'fl' + (filt === f ? ' on' : ''), onclick: () => { filt = f; draw(); } }, h('span', {}, f === 'Todos' ? 'Todos os Aplicativos' : f), h('span', {}, cnt(f)))), ...(srcs.length > 1 ? [h('h4', {}, 'Origem')] : []), ...(srcs.length > 1 ? srcs : []).map(f => h('div', { class: 'fl' + (filt === f ? ' on' : ''), onclick: () => { filt = f; draw(); } }, h('span', {}, f), h('span', {}, cnt(f)))));
      body.replaceChildren(h('div', { class: 'lhead' }, h('h1', {}, 'Todos os Aplicativos'), sortSel(['name+', 'name-', 'size-', 'size+'], ord, o => { ord = o; draw(); })), h('p', { class: 'sub' }, 'Aplicativos instalados. Apps do sistema são protegidos.'),
        ...apps.map((a, i) => [a, i]).filter(([a]) => ok(a)).sort(cmpFor(ord, ([a]) => ({ name: a.name, size: a.size || 0 }))).slice(0, 400).map(([a, i], k) => listItem({ name: a.name, sub: [a.version, a.id].filter(Boolean).join(' · '), size: a.size ? fmt(a.size) : '', icon: IC.apps, tile: 'linear-gradient(135deg,#ff9ac2,#c94f9a)', right: a.removable ? h('button', { class: 'btn ghost', onclick: () => remove(a, i) }, 'Desinstalar') : h('span', {}, '🔒') }, k)));
    };
    setSearch(s => { q = s; draw(); }); draw();
    async function remove(a, i) {
      let left = []; try { left = await api('tools/apps/leftovers', { idx: i }); } catch (e) { }
      let msg = 'Desinstalar ' + a.name + '?';
      if (left.length) msg += '\n\nSobras que também irão para a lixeira:\n' + left.map(l => ' • ' + l.path + ' (' + fmt(l.size) + ')').join('\n');
      if (!confirm(msg)) return;
      try { const r = await api('tools/apps/uninstall', { idx: i, leftovers: left.map((_, k) => k) }); toast('Removido. ' + (r.moved ? r.moved.length + ' item(ns) na lixeira' : '')); go('apps'); } catch (e) { toast(e.message); }
    }
  },

  async updater() {
    const v = $('#view'), body = h('div', { class: 'lst' }); let u = null, q = '';
    v.append(body); body.append(h('h1', {}, 'Atualizador'), h('p', { class: 'sub' }, 'Consultando gerenciadores de pacotes…'));
    try { u = await api('tools/updates'); u.items = u.items || []; } catch (e) { return body.replaceChildren(h('div', { class: 'card' }, e.message)); }
    const draw = () => body.replaceChildren(h('h1', {}, 'Atualizador'), h('p', { class: 'sub' }, u.items.length ? u.items.length + ' atualização(ões) disponíveis. O QuanticoShield só consulta; copie o comando para atualizar.' : 'Tudo em dia (ou nenhum gerenciador compatível encontrado).'),
      ...u.items.filter(x => !q || x.name.toLowerCase().includes(q)).map((x, i) => listItem({ name: x.name, sub: x.source + ' · ' + x.command, size: (x.current || '?') + ' → ' + (x.new || '?'), icon: IC.updater, tile: 'linear-gradient(135deg,#6ee7f0,#2f86c8)' }, i)), ...(u.notes || []).map(n => h('p', { class: 'k' }, n)));
    setSearch(s => { q = s; draw(); }); draw();
  },

  async ext() {
    const v = $('#view');
    const showList = async () => {
      setBack('Voltar', () => go('ext')); v.replaceChildren(h('div', { class: 'lst' }, h('h1', {}, 'Extensões do Navegador'), h('p', { class: 'sub' }, 'Carregando…')));
      try {
        const l = ((await api('tools/extensions')) || []).sort((a, b) => b.risky - a.risky);
        v.replaceChildren(h('div', { class: 'lst' }, h('h1', {}, 'Extensões do Navegador'), h('p', { class: 'sub' }, l.length ? 'Extensões com permissões amplas aparecem primeiro. Para remover, use a página de extensões do próprio navegador.' : 'Nenhuma extensão encontrada.'),
          ...l.map((e, i) => listItem({ name: e.name, sub: e.browser + ' · v' + e.version + (e.why ? ' · ' + e.why : ''), size: '', icon: IC.ext, tile: e.risky ? 'linear-gradient(135deg,#ffc44d,#e0802a)' : 'linear-gradient(135deg,#c98cff,#7a55c8)', right: e.risky ? tag('WARN', 'ATENÇÃO') : null }, i))));
      } catch (e) { toast(e.message); }
    };
    v.append(intro('ext', 'Extensões', 'Mantenha o controle sobre as extensões dos seus navegadores.', [['Veja permissões perigosas', 'Destaca extensões que leem todos os sites, cookies e histórico.', 'd'], ['Chrome, Edge, Brave, Chromium e Firefox', 'Leitura somente — nada é alterado nos navegadores.', 'c']], h('button', { class: 'cbtn', onclick: showList }, 'Ver todas as extensões…')));
  },

  async startup() {
    const v = $('#view'); let l = [], filt = 'Itens de Início', q = '', ord = 'name+';
    const side = h('div', { class: 'filters' }), body = h('div', { class: 'lst' });
    v.append(h('div', { class: 'split' }, side, body)); setBack('Voltar', () => go('smart'));
    const load = async () => { try { l = (await api('tools/startup')) || []; } catch (e) { toast(e.message); } draw(); };
    const draw = () => {
      const F = { 'Itens de Início': () => true, 'Do usuário': x => x.scope === 'usuario', 'Do sistema': x => x.scope === 'sistema', 'Desativados': x => x.disabled };
      side.replaceChildren(...Object.keys(F).map(k => h('div', { class: 'fl' + (filt === k ? ' on' : ''), onclick: () => { filt = k; draw(); } }, h('span', {}, k), h('span', {}, l.filter(F[k]).length))));
      body.replaceChildren(h('div', { class: 'lhead' }, h('h1', {}, 'Itens de Início'), sortSel(['name+', 'name-'], ord, o => { ord = o; draw(); })), h('p', { class: 'sub' }, 'Itens que iniciam junto com o sistema. Desativar é reversível.'),
        ...l.map((it, i) => [it, i]).filter(([it]) => F[filt](it) && (!q || it.name.toLowerCase().includes(q))).sort(cmpFor(ord, ([it]) => ({ name: it.name }))).map(([it, i], k) => listItem({ name: it.name, sub: it.cmd || it.scope, size: it.disabled ? 'desativado' : 'Ativo', icon: IC.startup, tile: 'linear-gradient(135deg,#ffb066,#e0603f)',
          right: it.toggle ? h('button', { class: 'btn ghost', onclick: async () => { try { await api('tools/startup/toggle', { idx: i, disable: !it.disabled }); load(); } catch (e) { toast(e.message); } } }, it.disabled ? 'Ativar' : 'Desativar') : h('span', {}, '🔒') }, k)));
    };
    setSearch(s => { q = s; draw(); }); load();
  },

  async maint() {
    const v = $('#view');
    const showList = async () => {
      setBack('Voltar', () => go('maint'));
      const t = (await api('tools/maint')) || []; let cur = 0; const side = h('div', { class: 'lst' }), det = h('div', { class: 'lst' }), out = h('pre', { class: 'mono card', hidden: true });
      const draw = () => { side.replaceChildren(...t.map((x, i) => listItem({ name: x.name, sub: x.needs_root ? 'precisa de administrador' : '', icon: IC.maint, tile: 'linear-gradient(135deg,#ff9a7a,#c0507f)', cls: i === cur ? 'hl' : '', right: h('span', {}) }, i))); side.querySelectorAll('.item').forEach((e, i) => e.onclick = () => { cur = i; out.hidden = true; draw(); });
        det.replaceChildren(h('h1', {}, t[cur].name), h('p', { class: 'sub' }, t[cur].desc), out); dock.set({ state: 'ready', label: 'Executar', onclick: async () => { out.hidden = false; out.textContent = 'Executando…'; try { out.textContent = (await api('tools/maint/run', { id: t[cur].id })).output || 'Concluído.'; } catch (e) { out.textContent = e.message; } } }); };
      v.replaceChildren(h('div', { class: 'split', style: 'grid-template-columns:minmax(0,.9fr) minmax(0,1.1fr)' }, side, det)); draw();
    };
    v.append(intro('maint', 'Manutenção', 'Execute scripts e tarefas que otimizam o desempenho do sistema rapidamente.', [['Melhore o desempenho', 'Limpa caches de DNS, reduz logs e otimiza o armazenamento.', 'a'], ['Lista fixa e segura', 'Só comandos pré-definidos; nenhum comando livre é executado.', 'c']], h('button', { class: 'cbtn', onclick: showList }, 'Ver todas as tarefas…')));
  },

  async privacy() {
    const v = $('#view');
    v.append(intro('privacy', 'Privacidade', 'Remova vestígios de navegação e atividades on-line.', [['Remove vestígios de navegação', 'Cache, cookies e histórico dos navegadores instalados.', 'a'], ['Seguro', 'Recusa limpar se o navegador estiver aberto, para não corromper o perfil.', 'c']]));
    dock.set({ state: 'idle', label: 'Analisar', onclick: async () => {
      let l; try { l = await working('privacy', 'Analisando…', 'Procurando dados dos navegadores.', async () => (await api('tools/privacy')) || []); } catch (e) { return; }
      const nm = { cache: 'Cache', cookies: 'Cookies (desconecta você dos sites)', historico: 'Histórico de navegação' }, sel = new Set(l.filter(i => i.kind === 'cache' && !i.running).map(i => i.id));
      const draw = () => dock.set({ state: sel.size ? 'ready' : 'off', label: 'Remover', info: sel.size ? [fmt(l.filter(i => sel.has(i.id)).reduce((a, i) => a + i.size, 0)), 'selecionado'] : null, onclick: async () => {
        if (!confirm('Apagar os itens selecionados?')) return;
        try { const r = await api('tools/privacy/clean', { ids: [...sel] }); toast('Liberado: ' + fmt(r.freed) + (r.errors && r.errors.length ? ' · ' + r.errors.join('; ') : '')); go('privacy'); } catch (e) { toast(e.message); } } });
      v.replaceChildren(h('div', { class: 'lst' }, h('h1', {}, 'Privacidade'), h('p', { class: 'sub' }, l.length ? 'Selecione o que remover.' : 'Nenhum navegador encontrado.'),
        ...l.map((i, k) => listItem({ name: i.browser, sub: nm[i.kind] + (i.running ? ' — navegador aberto' : ''), size: i.size, check: true, checked: sel.has(i.id), id: i.id, icon: IC.privacy, tile: 'linear-gradient(135deg,#ff7ab0,#c0357f)', onchange: e => { e.target.checked ? sel.add(i.id) : sel.delete(i.id); draw(); } }, k))));
      v.querySelectorAll('.chk').forEach((x, k) => { x.disabled = l[k].running; }); draw();
    } });
  },
};

async function twofaCard() {
  const box = h('div', { class: 'card', style: 'max-width:640px;margin-top:18px' });
  const draw = async () => {
    const s = await api('2fa/status');
    box.replaceChildren(h('b', {}, 'Autenticação em dois fatores (2FA)'),
      h('p', { class: 'k' }, s.enabled ? `ATIVO · ${s.recovery_left} código(s) de recuperação restantes. Perdeu o celular? No terminal: qbshield 2fa reset` : 'Desligado. Com o 2FA, o link com token sozinho não basta: o painel pede também o código do app autenticador.'),
      s.enabled ? h('button', { class: 'btn red', onclick: async () => { const c = prompt('Código atual (ou de recuperação) para desativar:'); if (!c) return; try { await api('2fa/disable', { code: c }); toast('2FA desativado'); draw(); } catch (e) { toast(e.message); } } }, 'Desativar')
        : h('button', { class: 'btn', onclick: begin }, 'Ativar 2FA'));
  };
  const begin = async () => {
    try {
      const r = await api('2fa/begin', {}), code = h('input', { type: 'text', placeholder: '000000', maxlength: 6, style: 'width:140px' });
      box.replaceChildren(h('b', {}, 'Configurar 2FA'), h('p', { class: 'k' }, 'No Google/Microsoft Authenticator, Authy, 1Password ou Bitwarden escolha "inserir chave" e digite:'),
        h('div', { class: 'mono card' }, r.secret), h('p', { class: 'k' }, 'Depois digite o código de 6 dígitos que o app mostrar:'),
        h('div', { class: 'row' }, code, h('button', { class: 'btn', onclick: async () => {
          try { const c = await api('2fa/confirm', { code: code.value }); box.replaceChildren(h('b', {}, '2FA ativado ✔'), h('p', { class: 'k' }, 'Guarde estes códigos de recuperação. Cada um vale uma vez e NÃO serão mostrados de novo:'), h('pre', { class: 'mono card' }, c.recovery.join('\n'))); } catch (e) { toast(e.message); } } }, 'Confirmar')));
    } catch (e) { toast(e.message); }
  };
  draw().catch(e => toast(e.message));
  return box;
}


// ---------- Assistente (regras + estatística, sem IA) ----------
const LV = { crit: ['CRIT', 'CRÍTICO'], warn: ['WARN', 'ATENÇÃO'], info: ['INFO', 'DICA'], ok: ['INFO', 'OK'] };
function recRow(r) {
  return h('tr', {}, h('td', {}, tag(LV[r.level][0], LV[r.level][1])), h('td', {}, h('b', {}, r.title), h('div', { class: 'k' }, r.why)),
    h('td', { class: 'nw k' }, r.impact ? '+' + r.impact + ' pts' : ''),
    h('td', {}, r.action && r.action !== 'smart' ? h('button', { class: 'btn ghost', onclick: () => go(r.action) }, 'Resolver') : ''));
}
function spark(hist) {
  const W = 300, H = 60, s = document.createElementNS(NS, 'svg'); s.setAttribute('viewBox', `0 0 ${W} ${H}`); s.setAttribute('class', 'spark');
  if (hist.length < 2) return h('div', { class: 'k' }, 'O gráfico aparece a partir da 2.ª análise.');
  const pts = hist.map((p, i) => [i / (hist.length - 1) * (W - 8) + 4, H - 6 - p.score / 100 * (H - 12)]);
  const pl = document.createElementNS(NS, 'polyline'); pl.setAttribute('points', pts.map(p => p.join(',')).join(' ')); pl.setAttribute('fill', 'none'); pl.setAttribute('stroke', '#3fe0ff'); pl.setAttribute('stroke-width', '2.5'); pl.setAttribute('stroke-linejoin', 'round');
  s.append(pl); return s;
}
async function assistantCard(limit) {
  const r = await api('assistant');
  const recs = r.recs.slice(0, limit || 99);
  return { r, el: h('div', {}, h('table', { class: 'tbl' }, ...recs.map(recRow))) };
}
TOOLVIEWS.assistant = async function () {
  const v = $('#view'), box = h('div');
  v.append(...head('Assistente', 'Análise automática do seu sistema com regras e estatística calculadas aqui mesmo — sem IA e sem enviar dados para fora.'), box);
  busy(box, 'Calculando a saúde do sistema…');
  try {
    const { r, el } = await assistantCard();
    box.replaceChildren(
      h('div', { class: 'cards' }, gauge('Saúde do sistema', r.score, r.grade), h('div', { class: 'card' }, h('div', { class: 'k' }, 'Resumo'), h('b', {}, r.summary), h('div', { class: 'k', style: 'margin-top:8px' }, r.forecast)),
        h('div', { class: 'card' }, h('div', { class: 'k' }, 'Evolução da saúde'), spark(r.history))),
      h('h2', {}, 'O que fazer agora (ordenado por prioridade)'), el,
      h('h2', {}, 'O que mudou'), h('div', { class: 'card' }, ...r.compare.map(c => h('div', {}, c))),
      h('p', { class: 'k' }, r.method));
  } catch (e) { box.replaceChildren(h('div', { class: 'card' }, e.message)); }
};
