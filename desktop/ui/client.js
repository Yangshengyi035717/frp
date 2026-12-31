const $ = id => document.getElementById(id);
const all = (selector, root = document) => Array.from(root.querySelectorAll(selector));
const send = (op, fields = {}) => window.ipc.postMessage(JSON.stringify({op, ...fields}));
const paths = {
  refresh: 'M21 4v6h-6M3 20v-6h6M20.5 10A8.7 8.7 0 0 0 5 6.8M3.5 14A8.7 8.7 0 0 0 19 17.2',
  gift: 'M3 8h18v4H3zM5 12v9h14v-9M12 8v13M12 8C11 3 9 2 7 3S5 8 9 8h3C13 3 15 2 17 3s2 5-2 5z',
  grid: 'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z',
  tunnel: 'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7L12 5M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7L12 19',
  terminal: 'M5 4h14q2 0 2 2v12q0 2-2 2H5q-2 0-2-2V6q0-2 2-2zM7 9l3 3-3 3m6 0h4',
  globe: 'M22 12A10 10 0 1 1 2 12a10 10 0 1 1 20 0M2 12h20M12 2q-9 10 0 20 9-10 0-20Z',
  chevron: 'M6 9l6 6 6-6', right: 'M9 6l6 6-6 6',
  moon: 'M20.6 14A9 9 0 0 1 10 3.4 9 9 0 1 0 20.6 14Z',
  sun: 'M17 12a5 5 0 1 1-10 0 5 5 0 0 1 10 0M12 2v2m0 16v2m7-17-1.5 1.5M6.5 17.5 5 19M2 12h2m16 0h2M5 5l1.5 1.5m11 11L19 19',
  settings: 'm10 2-.6 2.3L7 5.7 4.6 5 2.5 8.5 4.3 10v4l-1.8 1.5L4.6 19l2.4-.7 2.4 1.4.6 2.3h4l.6-2.3 2.4-1.4 2.4.7 2.1-3.5-1.8-1.5v-4l1.8-1.5L19.4 5l-2.4.7-2.4-1.4L14 2ZM15.4 12a3.4 3.4 0 1 1-6.8 0 3.4 3.4 0 0 1 6.8 0',
  plus: 'M5 12h14M12 5v14', x: 'M6 6l12 12M6 18 18 6',
  server: 'M3 4h18v6H3zM3 14h18v6H3zM6.8 7h.2m-.2 10h.2',
  clock: 'M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0M12 6v6l4 2',
  signal: 'M4 20v-3m5 3v-7m5 7V9m5 11V4', power: 'M12 2v10m-6-7a9 9 0 1 0 12 0',
  shield: 'M12 2Q7 5 3.5 5v6q0 7 8.5 11 8.5-4 8.5-11V5Q17 5 12 2ZM8.5 12l2.3 2.4 4.9-5',
  up: 'M12 20V4M5 11l7-7 7 7', down: 'M12 4v16m-7-7 7 7 7-7',
  edit: 'm15 5 4 4m-3-5 1-1q1-1 2 0l2 2q1 1 0 2L9 19l-6 2 1.7-5.7L16 4Z',
  copy: 'M9 9h12v12H9zM5 15H3V3h12v2', trash: 'M3 6h18M9 6V3h6v3M6 6l1 15h10l1-15m-8 4v7m4-7v7',
  pause: 'M8 5v14m8-14v14', resume: 'M6 4v16l14-8Z',
  download: 'M12 3v12m-5-5 5 5 5-5M4 16v5h16v-5',
  search: 'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0m-2 5 6 6',
  lock: 'M5 10h14v11H5zM8 10V7a4 4 0 0 1 8 0v3M12 14v3',
  code: 'M7 7l-5 5 5 5M17 7l5 5-5 5M14 4l-4 16',
  radio: 'M9 12a3 3 0 1 1 6 0 3 3 0 1 1-6 0M6.5 7a7.5 7.5 0 0 0 0 10m11-10a7.5 7.5 0 0 1 0 10M4 4a11 11 0 0 0 0 16m16-16a11 11 0 0 1 0 16',
};
function icon(name) {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  const path = document.createElementNS(svg.namespaceURI, 'path');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('aria-hidden', 'true');
  svg.classList.add('symbol');
  path.setAttribute('d', paths[name]);
  svg.append(path);
  return svg;
}
function label(el, text) {
  el.title = text;
  el.setAttribute('aria-label', text);
}
let state, tab = 'home', lang = 0, modal, pausedLogs, toastTimer;
let editing, request = 0, resolved = false;
const t = key => messages[key][lang];
const address = port => (state.host.includes(':') ? '[' + state.host + ']' : state.host) + ':' + port;
function translate(root) {
  for (const el of all('i[data-icon]', root)) el.replaceWith(icon(el.dataset.icon));
  for (const el of all('[data-t]', root)) el.textContent = t(el.dataset.t);
  for (const el of all('[data-ph]', root)) el.placeholder = t(el.dataset.ph);
  for (const el of all('[data-alt]', root)) el.alt = t(el.dataset.alt);
  for (const el of all('[data-label]', root)) label(el, t(el.dataset.label));
}
function notice(text) {
  const el = $(modal ? 'formError' : 'toast');
  el.textContent = text;
  el.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.hidden = true, 4700);
}
function go(page) {
  tab = page;
  render();
  window.scrollTo(0, 0);
}
for (const button of all('[data-tab]')) button.onclick = () => go(button.dataset.tab);
$('all').onclick = () => { resetFilters(); go('tunnels'); };
$('issues').onclick = () => { resetFilters('issues'); go('tunnels'); };
$('language').onchange = () => send('preferences', { language: $('language').value, dark: state.dark });
$('theme').onclick = () => send('preferences', { language: $('language').value, dark: !state.dark });
$('connect').onclick = () => send(['online', 'retry', 'connecting'].includes(state.status) ? 'disconnect' : 'connect');
$('retryNow').onclick = () => {
  if (state.status === 'retry') send('connect');
};
$('autoConnect').onclick = () => send('autoConnect', {enabled: !state.autoConnect});

function renderRetry() {
  const retrying = state.status === 'retry';
  $('retryNow').hidden = !retrying;
  $('retryIn').hidden = !retrying || !state.retryIn;
  $('retryIn').textContent = retrying ? t('retryIn').replace('{n}', state.retryIn) : '';
}

// Rate history is local to the current connection. Do not pad new sessions with sample data.
let metrics = null, historyPoints = [];
function format(n, speed = false) {
  const index = Math.min(4, Math.floor(Math.log2(Math.max(1, n)) / 10));
  const value = n / 1024 ** index;
  return value.toFixed(index === 0 || value >= 100 ? 0 : value >= 10 ? 1 : 2) + ' ' + ['B','KB','MB','GB','TB'][index] + (speed ? '/s' : '');
}
function duration(s) {
  return [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60].map(n => String(n).padStart(2, '0')).join(':');
}
function updateMetrics(data) {
  const delta = metrics && Math.max(1, data.seconds - metrics.seconds);
  const rate = key => metrics ? Math.max(0, data[key] - metrics[key]) / delta : 0;
  historyPoints.push({time: Date.now(), up: rate('up'), down: rate('down')});
  if (historyPoints.length > 301) historyPoints.shift();
  metrics = data;
  if (tab === 'home') drawChart();
}
function drawChart() {
  $('uptime').textContent = metrics ? duration(metrics.seconds) : '—';
  $('latency').textContent = metrics?.latency ? metrics.latency + ' ms' : '—';
  const last = historyPoints.at(-1);
  const end = last?.time || Date.now(), span = Number($('period').value) * 1000;
  const points = historyPoints.filter(p => p.time >= end - span);
  const max = Math.max(1, ...points.flatMap(p => [p.up, p.down]));
  for (const [key, suffix] of [['up', 'Up'], ['down', 'Down']]) {
    $(key).textContent = format(last?.[key] || 0, true);
    $('total' + suffix).textContent = format(metrics?.[key] || 0);
    let d = '', previous;
    points.forEach(p => {
      const x = 550 * (1 - (end - p.time) / span), y = 94 - p[key] * 86 / max;
      if (previous) {
        const mid = (x + previous.x) / 2;
        d += ' C' + mid + ' ' + previous.y + ',' + mid + ' ' + y + ',' + x + ' ' + y;
      } else d = 'M' + x + ' ' + y;
      previous = {x, y};
    });
    $('line' + suffix).setAttribute('d', d);
    $('fill' + suffix).setAttribute('d', d ? d + ' L550 95 H' + 550 * (1 - (end - points[0].time) / span) + ' Z' : '');
  }
  $('axis').replaceChildren(...[4,3,2,1,0].map(i => {
    const el = document.createElement('span');
    el.textContent = new Date(end - span * i / 4).toTimeString().slice(0, 8);
    return el;
  }));
}
$('period').onchange = drawChart;

let dismissedUpdate;
const updateKey = () => state.update.latest + ':' + state.update.status;
function renderUpdates() {
  const { auto, status, latest, file, size, error, received = 0, speed = 0 } = state.update;
  const transfer = ['downloading', 'cancelling', 'verifying', 'extracting'].includes(status);
  const installing = status === 'installing';
  const busy = transfer || installing || status === 'checking';
  const available = status === 'available', ready = status === 'ready';
  const percent = size ? Math.min(100, Math.floor(received * 100 / size)) : 0;
  const cached = ready && ['updateNetwork', 'updateLimit'].includes(error);
  let phase = status;
  if (available && state.update.cancelled) phase = 'cancelled';
  if (available && error) phase = 'prepareFailed';
  if (ready && error) phase = cached ? 'cached' : 'installFailed';
  const title = t('update_' + phase);
  // Keep the animation and status announcement stable across byte updates.
  if ($('updates').dataset.state !== phase) {
    $('updates').dataset.state = phase;
    $('updateGlyph').className = busy ? 'spinning' : '';
    $('updateGlyph').replaceChildren(icon(error ? 'x' : ready || status === 'current' ? 'shield' : available ? 'download' : 'refresh'));
  }
  $('updatesButton').classList.toggle('unread', available || ready || transfer);
  $('updateBanner').hidden = !latest || !(available || ready || transfer) || dismissedUpdate === updateKey();
  const suffix = status === 'downloading' ? ' · ' + percent + '%' : '';
  const banner = latest ? title + ' · v' + latest + suffix : '';
  if ($('updateText').textContent !== banner) $('updateText').textContent = banner;
  if ($('updateStatus').textContent !== title) $('updateStatus').textContent = title;
  $('installed').textContent = 'v' + state.version;
  $('latest').textContent = latest ? 'v' + latest : '—';
  $('autoCheck').setAttribute('aria-checked', auto);
  $('autoCheck').disabled = installing;
  $('archiveName').hidden = !file || status === 'checking';
  $('archiveName').textContent = file ? file + (transfer ? '' : ' · ' + format(size)) : '';
  $('transfer').hidden = !transfer;
  if (transfer) {
    $('transferBar').value = percent;
    $('transferPercent').textContent = percent + '%';
    $('transferSize').textContent = format(received) + ' / ' + format(size);
    const rate = status === 'downloading' && received > 0 && size > received && Number.isFinite(speed) && speed >= 1;
    $('transferSpeed').hidden = !rate;
    $('transferSpeed').textContent = rate ? format(speed, true) : '';
    const seconds = rate ? Math.ceil((size - received) / speed) : 0;
    $('transferEta').hidden = !seconds;
    $('transferEta').textContent = seconds ? t(seconds < 60 ? 'etaSeconds' : 'etaMinutes')
      .replace('{minutes}', Math.floor(seconds / 60)).replace('{seconds}', seconds % 60) : '';
  }
  $('updateHint').classList.toggle('failure', !!error);
  $('updateHint').hidden = status === 'checking' || (!error && !file);
  const hint = installing ? 'restartingHint' : ready ? 'installHint' : status === 'cancelling' ? 'cancellingHint' : 'verifyHint';
  $('updateHint').textContent = t(error || hint) + (cached ? ' ' + t('installHint') : '');
  $('later').hidden = !(available || ready);
  $('checkNow').hidden = (available && !error) || ready || transfer || installing;
  $('checkNow').className = available ? 'outline' : 'primary';
  $('checkNow').disabled = busy;
  $('refreshReady').hidden = !ready || error === 'updateRollback';
  $('downloadUpdate').hidden = !available;
  $('cancelUpdate').hidden = status !== 'downloading';
  $('cancelUpdate').disabled = status !== 'downloading';
  $('backgroundUpdate').hidden = !transfer;
  $('openUpdates').hidden = !ready;
  $('restartUpdate').hidden = !ready;
  $('restartUpdate').disabled = !ready || error === 'updateRollback';
  $('panel').querySelector('.card-head .close').disabled = installing;
}
function openUpdatePanel() {
  openPanel('updates', 'checkUpdates');
  if (['idle', 'failed'].includes(state.update.status)) send('checkUpdates');
}
$('updatesButton').onclick = $('viewUpdate').onclick = openUpdatePanel;
$('dismissUpdate').onclick = () => { dismissedUpdate = updateKey(); renderUpdates(); };
$('autoCheck').onclick = () => send('autoCheck', { enabled: !state.update.auto });
$('checkNow').onclick = $('refreshReady').onclick = () => send('checkUpdates');
$('downloadUpdate').onclick = () => send('downloadUpdate', { version: state.update.latest });
$('cancelUpdate').onclick = () => {
  if (state.update.status !== 'downloading' || $('cancelUpdate').disabled) return;
  $('cancelUpdate').disabled = true;
  send('cancelUpdate');
};
$('openUpdates').onclick = () => send('openUpdates');
$('restartUpdate').onclick = () => {
  if (state.update.status !== 'ready' || $('restartUpdate').disabled) return;
  $('restartUpdate').disabled = true;
  send('restartUpdate', { version: state.update.latest });
};

function render() {
  const langCode = state.language || 'zh-CN';
  if (document.body.hidden || document.documentElement.lang !== langCode) {
    lang = ['zh-CN', 'en', 'ja'].indexOf(langCode);
    document.documentElement.lang = $('language').value = langCode;
    translate(document);
  }
  document.body.hidden = false;
  document.body.classList.toggle('dark', state.dark);
  document.body.classList.toggle('initial', !state.host);
  $('theme').replaceChildren(icon(state.dark ? 'sun' : 'moon'));
  label($('theme'), t(state.dark ? 'light' : 'dark'));
  renderUpdates();
  $('welcome').hidden = !!state.host;
  $('dashboard').hidden = !state.host;
  if (!state.host) {
    if ($('serverForm').parentNode !== $('initial')) $('initial').append($('serverForm'));
    setup(false);
    return;
  }
  if ($('serverForm').parentNode !== $('preferences')) $('preferences').append($('serverForm'));
  $('autoConnect').disabled = !state.pinned;
  $('autoConnect').setAttribute('aria-checked', !!state.autoConnect);
  $('startupHint').textContent = t(state.pinned ? 'startupHint' : 'verifyFirst');
  $('title').textContent = t(tab === 'home' ? 'overview' : tab);
  for (const el of all('[data-tab]')) el.setAttribute('aria-current', el.dataset.tab === tab ? 'page' : 'false');
  const logs = tab === 'activity', online = state.status === 'online';
  $('logTools').hidden = $('logs').hidden = !logs;
  $('add').hidden = $('list').hidden = logs;
  $('overview').hidden = tab !== 'home';
  $('all').hidden = tab !== 'home';
  $('filters').hidden = tab !== 'tunnels';
  $('build').textContent = 'frpc Desktop  v' + state.version;
  $('serverBuild').textContent = state.serverVersion ? 'frps  v' + state.serverVersion : '';
  $('secure').hidden = !online;
  $('status').textContent = t(state.status);
  $('signal').className = state.status;
  renderRetry();
  $('endpoint').textContent = $('endpoint').title = address(state.port);
  const busy = state.status === 'connecting' || state.status === 'retry';
  $('connect').replaceChildren(icon('power'), t(online ? 'disconnect' : busy ? 'cancel' : 'connect'));
  if (!online) { metrics = null; historyPoints = []; }
  if (tab === 'home') drawChart();
  if (logs) renderLogs(); else renderTunnels();
}
let tunnelGroup = 'all';
function groupOf(row) {
  if (row.status === 'rejected' || row.status === 'portChanged') return 'issues';
  if (row.status === 'starting' || row.status === 'waiting') return 'pending';
  return row.status;
}
function resetFilters(group = 'all') {
  tunnelGroup = group;
  $('query').value = $('protocol').value = '';
}
for (const button of all('#tunnelGroups button')) button.onclick = () => {
  tunnelGroup = button.dataset.group;
  renderTunnels();
};
$('resetTunnels').onclick = () => { resetFilters(); renderTunnels(); $('query').focus(); };

function renderTunnels() {
  const rows = state.tunnels, q = $('query').value.trim().toLowerCase();
  const home = tab === 'home', protocol = $('protocol').value;
  const counts = { all: rows.length, active: 0, pending: 0, paused: 0, issues: 0 };
  for (const row of rows) counts[groupOf(row)]++;
  const shown = home ? rows.slice(0, 5) : rows.filter(row =>
    (tunnelGroup === 'all' || groupOf(row) === tunnelGroup) &&
    (!protocol || row.protocol === protocol) &&
    [row.name, row.id, row.protocol, row.local, row.address || address(row.remote)].some(value => value.toLowerCase().includes(q)),
  );
  $('count').textContent = counts.active + ' / ' + rows.length + ' ' + t('active');
  $('issues').hidden = !home || !counts.issues;
  $('issues').querySelector('b').textContent = counts.issues;
  $('resetTunnels').hidden = home || !(q || protocol || tunnelGroup !== 'all');
  $('tunnelGroups').hidden = home;
  for (const button of all('#tunnelGroups button')) {
    button.setAttribute('aria-pressed', button.dataset.group === tunnelGroup);
    button.querySelector('b').textContent = counts[button.dataset.group];
  }
  $('matches').textContent = t('matches').replace('{n}', shown.length);
  const hints = [];
  if (!home && shown.some(row => row.status === 'rejected')) hints.push(t('rejectedHint'));
  if (!home && shown.some(row => row.status === 'portChanged')) hints.push(t('changedHint'));
  $('issueHint').hidden = tunnelGroup !== 'issues' || !hints.length;
  $('issueHint').textContent = hints.join('\n');
  $('empty').hidden = shown.length > 0;
  $('empty').querySelector('b').textContent = t(rows.length ? 'noMatch' : 'noTunnels');
  $('empty').querySelector('p').textContent = rows.length ? '' : t('firstTunnel');
  $('rows').replaceChildren(...shown.map(item => {
    const row = $('record').content.firstElementChild.cloneNode(true);
    translate(row);
    const find = cls => row.querySelector('.' + cls);
    row.className = item.protocol;
    find('glyph').append(icon(item.protocol === 'udp' ? 'radio' : 'code'));
    find('name b').textContent = find('name b').title = item.name;
    find('tag').textContent = item.protocol.toUpperCase();
    find('address').textContent = item.local;
    const remote = item.address || address(item.remote);
    find('port').textContent = find('port').title = describe(item.protocol, remote);
    find('state').textContent = t(item.status);
    find('state').classList.add(item.status);
    if (groupOf(item) === 'issues') find('state').title = t(item.status === 'rejected' ? 'rejectedHint' : 'changedHint');
    if (item.status === 'rejected' && state.status === 'online') {
      const retry = find('retry-tunnel');
      retry.hidden = false;
      label(retry, t('retryRegistration') + ' · ' + item.name);
      retry.onclick = () => { retry.disabled = true; send('retryTunnel', {id: item.id}); };
    }
    const toggle = find('switch');
    toggle.setAttribute('aria-checked', item.enabled);
    label(toggle, t(item.enabled ? 'disable' : 'enable') + ' · ' + item.name);
    find('edit').disabled = find('remove').disabled = toggle.disabled = item.status === 'starting';
    toggle.onclick = () => { toggle.disabled = true; send('toggle', {id: item.id, enabled: !item.enabled}); };
    find('edit').onclick = () => tunnel(item);
    find('remove').onclick = () => confirmAction('remove', item);
    label(find('copy'), t('copy') + ' · ' + remote);
    find('copy').onclick = () => {
      const field = document.createElement('textarea');
      field.value = remote;
      field.style.position = 'fixed';
      document.body.append(field);
      field.select();
      notice(document.execCommand('copy') ? t('copied') : remote);
      field.remove();
    };
    return row;
  }));
}
$('query').oninput = $('protocol').onchange = renderTunnels;

function filteredLogs() {
  const q = $('filter').value.trim().toLowerCase(), level = $('level').value;
  return (pausedLogs || state.logs).map(([time, type, code, name]) => [
    new Date(time * 1000).toLocaleString(document.documentElement.lang, {hour12:false}), type,
    (name ? name + ' · ' : '') + t(code),
  ]).filter(row => (!level || row[1] === level) && row.join(' ').toLowerCase().includes(q));
}
function renderLogs() {
  const logs = filteredLogs(), mode = pausedLogs ? 'resume' : 'pause';
  $('pause').replaceChildren(icon(mode), t(mode));
  $('logCount').textContent = logs.length + ' / 300';
  $('noLogs').hidden = logs.length > 0;
  $('export').disabled = !logs.length;
  $('logRows').replaceChildren(...logs.map(([time, type, message]) => {
    const row = document.createElement('div');
    row.className = type;
    for (const text of [time, type.toUpperCase(), message]) {
      const cell = document.createElement('span');
      cell.textContent = text;
      row.append(cell);
    }
    return row;
  }));
}
$('level').onchange = $('filter').oninput = renderLogs;
$('pause').onclick = () => { pausedLogs = pausedLogs ? null : state.logs; renderLogs(); };
$('clear').onclick = () => confirmAction('clear');
$('export').onclick = () => {
  const text = filteredLogs().map(row => row.join('\t')).join('\r\n');
  const link = document.createElement('a');
  link.href = URL.createObjectURL(new Blob([text], {type: 'text/plain;charset=utf-8'}));
  link.download = 'frpc-' + Date.now() + '.txt';
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 10000);
};

function openPanel(view, title) {
  if (modal) closePanel();
  $('panelTitle').textContent = t(title);
  $('formError').hidden = $('toast').hidden = true;
  for (const id of ['updates', 'support', 'preferences', 'trustForm', 'tunnelForm', 'confirmForm']) $(id).hidden = view !== id;
  modal = view;
  $('panel').showModal();
}
function closePanel(cancel = false) {
  if (cancel && modal === 'trustForm') send('disconnect');
  if (cancel && modal === 'tunnelForm' && !editing) send('cancelResolve');
  if (modal === 'updates' && state.update.status === 'installing') return;
  if (modal === 'updates' && ['available', 'ready'].includes(state.update.status)) dismissedUpdate = updateKey();
  if (modal === 'updates') renderUpdates();
  if (!modal || modal === 'preferences' || modal === 'tunnelForm') $('token').value = $('key').value = '';
  $('panel').close();
  modal = null;
}
$('panel').oncancel = e => { e.preventDefault(); closePanel(true); };
for (const el of all('.close')) el.onclick = () => closePanel(true);
for (const link of all('#support a[download]')) link.href = link.previousElementSibling.src;
$('sponsor').onclick = () => openPanel('support', 'supportTitle');
function setup(existing) {
  if (existing) {
    $('host').value = state.host;
    $('serverPort').value = state.port;
  }
  $('host').readOnly = $('serverPort').readOnly = state.tunnels.length > 0;
  $('locked').hidden = !state.tunnels.length;
  $('pin').hidden = !state.pinned;
  $('pin').querySelector('code').textContent = state.pinned;
  $('token').placeholder = t(existing ? 'keep' : 'needToken');
  $('token').required = !existing;
  $('cancelSetup').hidden = !existing;
}
$('settings').onclick = () => {
  setup(true);
  openPanel('preferences', 'settings');
};
$('serverForm').onsubmit = e => {
  e.preventDefault();
  send('configure', {host: $('host').value, port: Number($('serverPort').value), token: $('token').value});
};
function trust() {
  $('peer').textContent = address(state.port);
  $('verify').textContent = t(state.pinned ? 'newTrust' : 'firstTrust');
  $('previous').hidden = !state.pinned;
  $('previous').querySelector('code').textContent = state.pinned;
  $('offered').textContent = state.challenge;
  openPanel('trustForm', state.pinned ? 'changed' : 'trust');
}
$('trustForm').onsubmit = e => {
  e.preventDefault();
  send('trust', {fingerprint: $('offered').textContent});
};
function confirmAction(type, item) {
  const form = $('confirmForm');
  form.querySelector('p').textContent = (item ? item.name + ' — ' : '') + t(type + 'Hint');
  form.querySelector('.danger').textContent = t(type);
  form.onsubmit = e => {
    e.preventDefault();
    if (item) send('remove', {id: item.id});
    else { pausedLogs = null; send('clear'); closePanel(); }
  };
  openPanel('confirmForm', type);
}
function describe(protocol, remote) {
  if (['stcp', 'sudp'].includes(protocol)) return t('privateService') + ' · ' + remote;
  if (protocol === 'tcpmux') return 'HTTP CONNECT · ' + remote;
  return remote;
}
function setBinding(item) {
  resolved = !!item;
  $('assigned').textContent = item ? item.protocol.toUpperCase() + ' · ' + describe(item.protocol, item.address || address(item.remote)) : t('unassigned');
  $('name').readOnly = !!item && ['stcp', 'sudp'].includes(item.protocol);
  if (item?.service) $('name').value = item.service;
  $('assigned').classList.toggle('ready', resolved);
  $('saveTunnel').disabled = !resolved;
  $('resolve').disabled = resolved || state.status !== 'online';
}
function invalidate() {
  if (editing) return;
  if (resolved || $('resolve').disabled) send('cancelResolve');
  request++;
  $('formError').hidden = true;
  setBinding(null);
}
function tunnel(item) {
  editing = item;
  $('tunnelForm').reset();
  $('tunnelId').readOnly = $('keyLabel').hidden = $('resolve').hidden = !!item;
  $('tunnelId').value = item?.id || '';
  $('name').value = item?.name || '';
  if (item) {
    const colon = item.local.lastIndexOf(':');
    $('localIp').value = item.local.slice(0, colon);
    $('localPort').value = item.local.slice(colon + 1);
  }
  setBinding(item);
  $('saveTunnel').textContent = t(item ? 'save' : 'create');
  openPanel('tunnelForm', item ? 'edit' : 'add');
  $(item ? 'name' : 'tunnelId').focus();
}
$('add').onclick = () => state.status === 'online' ? tunnel() : notice(t('needConnection'));
$('tunnelId').oninput = $('key').oninput = invalidate;
$('resolve').onclick = () => {
  $('formError').hidden = true;
  $('resolve').disabled = true;
  send('resolve', {id: $('tunnelId').value.trim(), key: $('key').value.trim(), request: ++request});
};
$('tunnelForm').onsubmit = e => {
  e.preventDefault();
  if (!resolved) return notice(t('resolveFirst'));
  const data = {name: $('name').value, local: $('localIp').value + ':' + Number($('localPort').value)};
  if (editing) send('edit', {...data, id: editing.id});
  else send('create', {...data, request});
};
window.receive = data => {
  switch (data.event) {
    case 'metrics': updateMetrics(data); break;
    case 'retry':
      if (state?.status === 'retry') {
        state.retryIn = data.retryIn;
        renderRetry();
      }
      break;
    case 'update':
      if (state) {
        state.update = data.update;
        renderUpdates();
      }
      break;
    case 'state': {
      const changed = state?.status !== data.status;
      if (state && (state.host !== data.host || state.port !== data.port)) resetFilters();
      state = data;
      render();
      if (!changed) return;
      if (modal === 'trustForm') closePanel();
      if (state.status === 'trust') trust();
      if (modal === 'tunnelForm' && !editing) {
        setBinding(null);
        if (state.status !== 'online') notice(t('needConnection'));
      }
      if (state.status === 'authError') notice(t('authHint'));
      if (state.status === 'incompatible') notice(t('incompatibleHint'));
      break;
    }
    case 'saved': closePanel(); break;
    case 'resolved':
      if (modal === 'tunnelForm' && !editing && request === data.request) {
        setBinding(data);
        $('name').focus();
      }
      break;
    case 'error':
      if (modal === 'tunnelForm' && !editing && (!resolved || ['resolveTimeout', 'resolveFirst'].includes(data.reason))) setBinding(null);
      notice(t(data.reason));
      break;
  }
};
send('boot');
