// Pilot passport page (companion/passport.go): a stamp for every country
// landed in and badges in bronze/silver/gold, all from the logbook. Shared
// as a code, so buddies can put their passports side by side. Loaded the
// first time the page opens.
import { DeleteBuddyPassport, GetPassport, ImportPassportCode, ListBuddyPassports, PassportShareCode } from '../wailsjs/go/main/App';

const $ = (id) => document.getElementById(id);
const kStampColors = ['#e2574c', '#4da3ff', '#3ccf6e', '#d4a24c', '#b77cf2', '#f08a3e', '#2ec4b6', '#f05fa0'];
const kLevelNames = ['', 'bronze', 'silver', 'gold'];

let mine = null;
let buddies = [];

function esc(text) {
  return String(text ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
}

function setMessage(text, isError) {
  const el = $('passport-message');
  el.style.display = text ? '' : 'none';
  el.className = `status${isError ? ' err' : ''}`;
  el.textContent = text || '';
}

function date(unix) {
  return new Date(unix * 1000).toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' });
}

function hash(text) {
  let h = 0;
  for (const c of text) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return h;
}

// "DE" -> 🇩🇪 (regional indicator letters).
function flagOf(iso2) {
  if (!/^[A-Z]{2}$/.test(iso2 || '')) return '🏳';
  return String.fromCodePoint(...[...iso2].map((c) => 0x1f1e6 + c.charCodeAt(0) - 65));
}

function openFlight(id) {
  if (id) window.dispatchEvent(new CustomEvent('xpmc-open-flight', { detail: { id } }));
}

function fmt(value, unit) {
  if (unit === 'h') return `${(Math.round(value * 10) / 10).toLocaleString()} h`;
  const v = Math.round(value).toLocaleString();
  return unit ? `${v} ${unit}` : v;
}

// A badge's value in the comparison: single badges are just yes/no.
function shown(b) {
  if (b.tiers.length === 1) return b.level ? '✓' : '–';
  if (b.lower && !b.value) return '–';
  return fmt(b.value, b.unit);
}

// Medal level for display: a single-tier badge shows as gold once earned.
function medalLevel(b) {
  if (!b.level) return 0;
  return b.tiers.length === 1 ? 3 : b.level;
}

function nextGoal(b) {
  if (b.level >= b.tiers.length) return b.tiers.length === 1 ? 'Earned' : 'Gold - top level!';
  const goal = b.tiers[b.level];
  if (b.lower) {
    const best = b.value > 0 ? `Shortest so far ${fmt(b.value, b.unit)} · ` : '';
    return `${best}${fmt(goal, b.unit)} or shorter for ${kLevelNames[b.level + 1]}`;
  }
  if (b.tiers.length === 1) return 'Not yet';
  return `${fmt(b.value, b.unit)} of ${fmt(goal, b.unit)} for ${kLevelNames[b.level + 1]}`;
}

function progress(b) {
  if (b.level >= b.tiers.length) return 100;
  const goal = b.tiers[b.level];
  if (b.lower) {
    const from = b.level ? b.tiers[b.level - 1] : 2000;
    return b.value > 0 ? Math.max(0, Math.min(100, ((from - b.value) / (from - goal)) * 100)) : 0;
  }
  const from = b.level ? b.tiers[b.level - 1] : 0;
  return Math.max(0, Math.min(100, ((b.value - from) / (goal - from)) * 100));
}

// --- Own passport -------------------------------------------------------------

function renderCover(p) {
  const facts = [
    [p.flights, 'Flights'],
    [p.hours.toLocaleString(), 'Hours'],
    [p.stamps.length, 'Countries'],
    [p.continents.length, 'Continents'],
    [`${p.score}/${p.maxScore}`, 'Badge levels'],
  ];
  $('passport-cover').innerHTML = `
    <div class="crest">🛂</div>
    <div class="who">
      <div class="kind">Pilot passport · XPMultiCrew</div>
      <div class="name">${esc(p.callsign)}</div>
      <div class="since">${p.since ? `Flying since ${esc(date(p.since))}` : 'No recorded flights yet'}${p.continents.length ? ` · ${esc(p.continents.join(', '))}` : ''}</div>
    </div>
    <div class="facts">${facts.map(([v, k]) => `<div class="fact"><div class="v">${esc(v)}</div><div class="k">${esc(k)}</div></div>`).join('')}</div>`;
}

function renderStamps(p) {
  $('passport-stamps').innerHTML = p.stamps.length
    ? p.stamps.map((s) => {
      const h = hash(s.iso3);
      const color = kStampColors[h % kStampColors.length];
      const rot = ((h >> 3) % 25) - 12;
      return `<div class="pp-stamp" style="--c:${color}; --r:${rot}deg" data-flight="${esc(s.flightId || '')}"
          title="${esc(s.name)}: first landing at ${esc(s.airport)} on ${esc(date(s.first))} · ${s.airports} airport${s.airports === 1 ? '' : 's'} there">
        <div class="fl">${flagOf(s.iso2)}</div>
        <div class="cn">${esc(s.name)}</div>
        <div class="dt">${esc(date(s.first))}</div>
        <div class="ap">${esc(s.airport)}${s.airports > 1 ? ` +${s.airports - 1}` : ''}</div>
      </div>`;
    }).join('')
    : '<div class="pp-empty">No stamps yet - every country you land in gets one. (Recorded flights only, and X-Plane must be set in Setup so the airports are known.)</div>';
}

function renderBadges(p) {
  const sorted = [...p.badges].sort((a, b) => medalLevel(b) - medalLevel(a) || progress(b) - progress(a));
  $('passport-badges').innerHTML = sorted.map((b) => {
    const lvl = medalLevel(b);
    const when = b.achieved ? ` · ${kLevelNames[lvl] || 'earned'} since ${date(b.achieved)}` : '';
    return `<div class="pp-badge${b.flightId ? ' link' : ''}" data-flight="${esc(b.flightId || '')}" title="${esc(b.desc)}${esc(when)}">
      <div class="pp-medal l${lvl}">${b.icon}</div>
      <div style="flex: 1; min-width: 0;">
        <div class="t">${esc(b.title)}</div>
        <div class="d">${esc(nextGoal(b))}</div>
        ${b.level < b.tiers.length ? `<div class="pr"><div style="width:${progress(b)}%"></div></div>` : ''}
      </div>
    </div>`;
  }).join('');
}

// --- Side by side ---------------------------------------------------------------

function renderBuddySelect() {
  const sel = $('passport-buddy');
  const keep = sel.value;
  sel.innerHTML = buddies.length
    ? buddies.map((b) => `<option value="${esc(b.callsign)}">${esc(b.callsign)}</option>`).join('')
    : '<option value="">No buddy passports yet</option>';
  if (buddies.some((b) => b.callsign === keep)) sel.value = keep;
  sel.disabled = !buddies.length;
  $('passport-remove').style.display = buddies.length ? '' : 'none';
}

function minis(b) {
  if (!b) return '';
  const n = b.tiers.length;
  return Array.from({ length: n }, (_, i) => `<span class="pp-mini${i < b.level ? ` l${n === 1 ? 3 : i + 1}` : ''}"></span>`).join('');
}

// Who's ahead on a badge: level first, then the value.
function better(a, b) {
  if (!a || !b) return 0;
  if (a.level !== b.level) return a.level > b.level ? 1 : -1;
  if (a.value === b.value) return 0;
  if (a.lower) {
    if (!a.value) return -1;
    if (!b.value) return 1;
    return a.value < b.value ? 1 : -1;
  }
  return a.value > b.value ? 1 : -1;
}

function renderCompare() {
  const bud = buddies.find((b) => b.callsign === $('passport-buddy').value);
  if (!mine || !bud) {
    $('passport-compare').innerHTML = '';
    return;
  }
  const cell = (cmp, text, side) => `<td class="${side}${(side === 'me' ? cmp > 0 : cmp < 0) ? ' win' : ''}">${text}</td>`;
  const num = (a, b) => (a === b ? 0 : a > b ? 1 : -1);
  const rows = [
    ['Flights', mine.flights, bud.flights],
    ['Hours', mine.hours, bud.hours],
    ['Countries', mine.stamps.length, bud.stamps.length],
    ['Continents', mine.continents.length, bud.continents.length],
    ['Badge levels', mine.score, bud.score],
  ].map(([k, a, b]) => `<tr><th>${k}</th>${cell(num(a, b), esc(a.toLocaleString()), 'me')}${cell(num(a, b), esc(b.toLocaleString()), 'bud')}</tr>`);
  const theirs = new Map(bud.badges.map((b) => [b.id, b]));
  mine.badges.forEach((a) => {
    const b = theirs.get(a.id);
    const c = better(a, b);
    rows.push(`<tr><th>${a.icon} ${esc(a.title)}</th>${cell(c, `${minis(a)} ${esc(shown(a))}`, 'me')}${cell(c, b ? `${minis(b)} ${esc(shown(b))}` : '–', 'bud')}</tr>`);
  });

  const mineSet = new Map(mine.stamps.map((s) => [s.iso3, s]));
  const budSet = new Map(bud.stamps.map((s) => [s.iso3, s]));
  const flags = (list) => (list.length ? list.map((s) => `<span title="${esc(s.name)}">${flagOf(s.iso2)}</span>`).join('') : '<span class="pp-empty">–</span>');
  const both = mine.stamps.filter((s) => budSet.has(s.iso3));
  const onlyMe = mine.stamps.filter((s) => !budSet.has(s.iso3));
  const onlyBud = bud.stamps.filter((s) => !mineSet.has(s.iso3));

  $('passport-compare').innerHTML = `
    <table class="pp-compare">
      <tr><th></th><th>${esc(mine.callsign)} (you)</th><th>${esc(bud.callsign)}</th></tr>
      ${rows.join('')}
      <tr><th>Countries both of you have</th><td colspan="2" class="pp-flags">${flags(both)}</td></tr>
      <tr><th>Only you</th><td colspan="2" class="pp-flags">${flags(onlyMe)}</td></tr>
      <tr><th>Only ${esc(bud.callsign)}</th><td colspan="2" class="pp-flags">${flags(onlyBud)}</td></tr>
    </table>
    <div class="hint">${esc(bud.callsign)}'s passport is from ${esc(date(bud.updated))} - ask for a fresh code to update it.</div>`;
}

async function loadBuddies(select) {
  try {
    buddies = (await ListBuddyPassports()) || [];
  } catch (e) {
    buddies = [];
  }
  renderBuddySelect();
  if (select) $('passport-buddy').value = select;
  renderCompare();
}

// --- Events -----------------------------------------------------------------------

$('passport-stamps').addEventListener('click', (e) => {
  const el = e.target.closest('[data-flight]');
  if (el) openFlight(el.dataset.flight);
});
$('passport-badges').addEventListener('click', (e) => {
  const el = e.target.closest('[data-flight]');
  if (el) openFlight(el.dataset.flight);
});
$('passport-buddy').addEventListener('change', renderCompare);
$('passport-copy').addEventListener('click', async () => {
  try {
    const code = await PassportShareCode();
    try {
      await navigator.clipboard.writeText(code);
      setMessage('Passport code copied - send it to your buddy, they press "Import a buddy\'s passport".');
    } catch (err) {
      prompt('Copy your passport code for your buddy:', code);
    }
  } catch (err) {
    setMessage(String(err), true);
  }
});
$('passport-import').addEventListener('click', async () => {
  const code = prompt("Paste your buddy's passport code:");
  if (!code) return;
  try {
    const p = await ImportPassportCode(code);
    setMessage(`Imported ${p.callsign}'s passport.`);
    await loadBuddies(p.callsign);
  } catch (err) {
    setMessage(String(err), true);
  }
});
$('passport-remove').addEventListener('click', async () => {
  const name = $('passport-buddy').value;
  if (!name || !confirm(`Remove ${name}'s passport?`)) return;
  try {
    await DeleteBuddyPassport(name);
  } catch (err) {
    setMessage(String(err), true);
  }
  loadBuddies();
});

export async function showPassport() {
  try {
    mine = await GetPassport();
    setMessage('');
  } catch (e) {
    setMessage(String(e), true);
    return;
  }
  renderCover(mine);
  renderStamps(mine);
  renderBadges(mine);
  loadBuddies();
}
