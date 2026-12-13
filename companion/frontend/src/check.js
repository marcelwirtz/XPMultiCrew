// Evening check (companion/preflight.go): everything that tends to go wrong
// before flying together, with what to do about each.
import { InstallPlugin, ReloadCsl, RunPreflightCheck } from '../wailsjs/go/main/App';

const $ = (id) => document.getElementById(id);
const kIcons = { ok: '✓', warn: '!', fail: '✕', info: 'i' };
const kOverall = {
  ok: ['All set', 'Nothing in the way - have a good flight!'],
  warn: ['Almost', 'Works, but have a look at the yellow points.'],
  fail: ['Not yet', 'Fix the red points first - otherwise flying together won’t work.'],
};
let running = false;

function esc(text) {
  return String(text ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
}

function actionButton(action) {
  const label = { install: 'Install plugin', 'reload-csl': 'Reload models', setup: 'Open Setup' }[action];
  return label ? `<button type="button" class="secondary chk-action" data-action="${action}">${label}</button>` : '';
}

function render(res) {
  const [title, text] = kOverall[res.overall] || kOverall.warn;
  $('chk-summary').className = `chk-summary chk-${res.overall}`;
  $('chk-summary').innerHTML = `<span class="chk-light">${kIcons[res.overall]}</span><div><b>${title}</b><span>${text}</span></div>
    <span class="chk-time">${new Date(res.at * 1000).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })}</span>`;
  $('chk-items').innerHTML = res.items.map((it) => `
    <div class="chk-item chk-${it.status}">
      <span class="chk-icon" aria-label="${it.status}">${kIcons[it.status] || ''}</span>
      <div class="chk-text"><b>${esc(it.title)}</b><span>${esc(it.detail)}</span>${it.fix ? `<span class="chk-fix">→ ${esc(it.fix)}</span>` : ''}</div>
      ${actionButton(it.action)}
    </div>`).join('');
}

export async function runCheck() {
  if (running) return;
  running = true;
  $('chk-run').disabled = true;
  $('chk-run').textContent = 'Checking...';
  try {
    render(await RunPreflightCheck());
  } catch (e) {
    $('chk-items').innerHTML = `<div class="chk-item chk-fail"><span class="chk-icon">✕</span><div class="chk-text"><b>Check failed</b><span>${esc(String(e))}</span></div></div>`;
  } finally {
    running = false;
    $('chk-run').disabled = false;
    $('chk-run').textContent = 'Check again';
  }
}

$('chk-run').addEventListener('click', runCheck);
$('chk-items').addEventListener('click', async (e) => {
  const b = e.target.closest('.chk-action');
  if (!b) return;
  b.disabled = true;
  try {
    if (b.dataset.action === 'install') {
      await InstallPlugin();
      b.textContent = 'Installed - restart X-Plane';
    } else if (b.dataset.action === 'reload-csl') {
      await ReloadCsl();
      setTimeout(runCheck, 4000);
    } else if (b.dataset.action === 'setup') {
      document.querySelector('.sidebar button[data-page="setup"]').click();
    }
  } catch (err) {
    b.textContent = String(err);
  } finally {
    if (b.dataset.action !== 'install') b.disabled = false;
  }
});
