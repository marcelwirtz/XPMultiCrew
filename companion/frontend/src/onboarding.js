// First-start assistant (companion/onboarding.go): X-Plane folder, plugin,
// callsign, server - then off to the evening check.
import {
  ChooseXPlanePath, FinishOnboarding, GetOnboardingState, InstallPlugin, SaveServer, SetCallsign, SetXPlanePath,
} from '../wailsjs/go/main/App';

let st = null;
let step = 0;
let overlay = null;
let installed = false;

function esc(text) {
  return String(text ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
}

const steps = [
  {
    title: 'Welcome to XPMultiCrew',
    body: () => `<p>Fly X-Plane 12 together with your friends - each in their own aircraft (<b>Multiplayer</b>), or both in the same cockpit (<b>Shared Cockpit</b>).</p>
      <p>This assistant gets you ready in about two minutes: find X-Plane, install the plugin, pick a callsign and add a server.</p>`,
  },
  {
    title: 'Where is X-Plane 12?',
    body: () => {
      const found = st.found.map((p) => `<label class="ob-choice"><input type="radio" name="ob-xp" value="${esc(p)}"${p === st.xplanePath ? ' checked' : ''}><span>${esc(p)}</span></label>`).join('');
      const other = st.xplanePath && !st.found.includes(st.xplanePath)
        ? `<label class="ob-choice"><input type="radio" name="ob-xp" value="${esc(st.xplanePath)}" checked><span>${esc(st.xplanePath)}</span></label>` : '';
      return `${found || other ? `<p>${st.found.length ? 'Found on this computer:' : 'Your folder:'}</p>${found}${other}` : '<p>No X-Plane found automatically.</p>'}
        <button type="button" class="secondary" id="ob-choose">Choose another folder…</button><p class="ob-msg" id="ob-msg"></p>`;
    },
    mount: (el) => {
      if (!st.xplanePath && st.found.length) {
        el.querySelector('input[name="ob-xp"]').checked = true;
      }
      el.querySelector('#ob-choose').addEventListener('click', async () => {
        const res = await ChooseXPlanePath().catch((e) => ({ warning: String(e) }));
        if (res && res.path) {
          st.xplanePath = res.path;
          render();
          if (res.warning) overlay.querySelector('#ob-msg').textContent = res.warning;
        }
      });
    },
    next: async (el) => {
      const pick = el.querySelector('input[name="ob-xp"]:checked');
      if (!pick) throw new Error('Choose your X-Plane folder first.');
      const res = await SetXPlanePath(pick.value);
      st.xplanePath = res.path;
      if (res.warning) throw new Error(res.warning);
      st = await GetOnboardingState();
    },
  },
  {
    title: 'Install the plugin',
    body: () => {
      if (st.newer) {
        return `<p>Installed is plugin <b>${esc(st.installed)}</b> - newer than the ${esc(st.available)} this app brings. Nothing to do here; update this app when you can.</p>`;
      }
      const same = st.installed && st.installed === st.available;
      return `<p>The plugin is what lets X-Plane talk to the others. This app brings <b>${esc(st.available || '?')}</b>${st.installed ? `, installed is <b>${esc(st.installed)}</b>` : ''}.</p>
        ${st.running ? '<p class="ob-warn">X-Plane is running - close it before installing.</p>' : ''}
        <button type="button" id="ob-install"${same && !installed ? ' class="secondary"' : ''}>${same ? 'Install again' : 'Install plugin'}</button>
        <p class="ob-msg" id="ob-msg">${installed ? '✓ Installed.' : same ? '✓ Already up to date - you can go on.' : ''}</p>`;
    },
    mount: (el) => {
      el.querySelector('#ob-install').addEventListener('click', async (e) => {
        e.target.disabled = true;
        try {
          await InstallPlugin();
          installed = true;
          st = await GetOnboardingState();
          render();
        } catch (err) {
          el.querySelector('#ob-msg').textContent = String(err);
          e.target.disabled = false;
        }
      });
    },
    next: async () => {
      if (!st.installed) throw new Error('Install the plugin first.');
    },
  },
  {
    title: 'Your callsign',
    body: () => `<p>Shown to the others above your aircraft and in their lists. Up to 8 letters and digits - leave it empty to use your aircraft's tail number.</p>
      <input type="text" id="ob-callsign" maxlength="8" placeholder="D-EABC" value="${esc(st.callsign)}">`,
    next: async (el) => {
      await SetCallsign(el.querySelector('#ob-callsign').value);
    },
  },
  {
    title: 'Your server',
    body: () => `<p>To find each other over the internet you need a rendezvous server - usually the one whoever organises the evening runs. Ask your buddy for its address.</p>
      ${st.servers.length ? `<p>Already saved: ${st.servers.map((s) => `<b>${esc(s.label)}</b> (${esc(s.hostPort)})`).join(', ')}</p>` : ''}
      <div class="row"><input type="text" id="ob-label" placeholder="Name, e.g. Marcel's server"><input type="text" id="ob-host" placeholder="host:port, e.g. example.org:45000"></div>
      <p class="hint">You can skip this and add one later on the Multiplayer page. On the same network (LAN) you don't need one.</p>`,
    next: async (el) => {
      const host = el.querySelector('#ob-host').value.trim();
      if (!host) return;
      if (!/^[^\s:]+:\d{1,5}$/.test(host)) throw new Error('The address should look like host:port, e.g. example.org:45000.');
      await SaveServer(el.querySelector('#ob-label').value.trim() || host, host);
    },
  },
  {
    title: 'Ready!',
    body: () => `<p>Next time you fly together:</p>
      <ol><li>Start X-Plane and load a flight.</li><li>Open the <b>Evening check</b> - it tells you if anything's missing.</li>
      <li>One of you creates a session on the <b>Multiplayer</b> (or Shared Cockpit) page and sends the code; the others join with it.</li></ol>`,
  },
];

function render() {
  const s = steps[step];
  overlay.querySelector('.ob-steps').innerHTML = steps.map((_, i) => `<span class="${i < step ? 'done' : i === step ? 'on' : ''}"></span>`).join('');
  overlay.querySelector('.ob-title').textContent = s.title;
  const body = overlay.querySelector('.ob-body');
  body.innerHTML = s.body();
  if (s.mount) s.mount(body);
  overlay.querySelector('.ob-err').textContent = '';
  overlay.querySelector('.ob-back').style.visibility = step ? 'visible' : 'hidden';
  overlay.querySelector('.ob-next').textContent = step === steps.length - 1 ? 'Open Evening check' : step === 0 ? "Let's go" : 'Next';
  overlay.querySelector('.ob-skip').textContent = step === steps.length - 1 ? 'Close' : 'Skip assistant';
}

async function finish(openCheck) {
  await FinishOnboarding().catch(() => {});
  overlay.remove();
  overlay = null;
  // Setup page fields (folder, versions, callsign) read the new config.
  sessionStorage.setItem('xpmc.afterOnboarding', openCheck ? 'check' : 'setup');
  window.location.reload();
}

export async function openOnboarding() {
  if (overlay) return;
  st = await GetOnboardingState();
  step = 0;
  installed = false;
  overlay = document.createElement('div');
  overlay.className = 'ob-overlay';
  overlay.innerHTML = `<div class="ob-card">
      <div class="ob-steps"></div><h2 class="ob-title"></h2><div class="ob-body"></div><p class="ob-err"></p>
      <div class="ob-nav"><button type="button" class="secondary ob-skip"></button><span></span>
        <button type="button" class="secondary ob-back">Back</button><button type="button" class="ob-next"></button></div>
    </div>`;
  document.body.appendChild(overlay);
  overlay.querySelector('.ob-back').addEventListener('click', () => { step = Math.max(0, step - 1); render(); });
  overlay.querySelector('.ob-skip').addEventListener('click', () => finish(false));
  overlay.querySelector('.ob-next').addEventListener('click', async (e) => {
    const s = steps[step];
    e.target.disabled = true;
    try {
      if (s.next) await s.next(overlay.querySelector('.ob-body'));
      if (step === steps.length - 1) {
        await finish(true);
        return;
      }
      step++;
      render();
    } catch (err) {
      overlay.querySelector('.ob-err').textContent = String(err).replace(/^Error: /, '');
    } finally {
      e.target.disabled = false;
    }
  });
  render();
}

// On start: offer the assistant to a fresh install; after it finished,
// land on the page it pointed to.
export async function maybeStartOnboarding(showPage) {
  const after = sessionStorage.getItem('xpmc.afterOnboarding');
  if (after) {
    sessionStorage.removeItem('xpmc.afterOnboarding');
    showPage(after);
    return;
  }
  const state = await GetOnboardingState().catch(() => null);
  if (state && state.needed) openOnboarding();
}
