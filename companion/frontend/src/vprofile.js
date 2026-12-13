// Live vertical profile under the map: the ground along the planned route
// (companion/terrain.go - X-Plane's own scenery), the planned altitude with
// climb and a 3° descent, where you actually flew, the aircraft now, the
// top of descent, and warnings - planned legs with less than 1000 ft above
// the ground, and high ground ahead of the aircraft closer than 500 ft.
import { GetRouteTerrain } from '../wailsjs/go/main/App';
import { legAltFt } from './briefing.js';
import { alongTrackNm, distanceNm } from './route-math.js';
import { activeIndex, currentRoute } from './route-progress.js';

const kStorageKey = 'xpmulticrew.vprofile';
const kClimbFtPerNm = 330; // ~500 fpm at 90 kt
const kDescentFtPerNm = 318; // 3°
const kPatternFt = 1000;
const kPlanClearanceFt = 1000;
const kLiveClearanceFt = 500;
const kLookAheadNm = 10;

let open = false;
let terrain = null; // { key, profile, source }
let loadingKey = '';
let failedKey = '';
let trail = { key: '', pts: [] }; // flown [along NM, alt ft]
let lastSelf = null;

const $ = (id) => document.getElementById(id);

function esc(text) {
  return String(text ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
}

function routeKey(r) {
  return JSON.stringify([r.cruiseFt, r.waypoints.map((w) => [w.lat.toFixed(4), w.lon.toFixed(4), w.altFt || 0])]);
}

function fmtFt(ft) {
  return Math.round(ft).toLocaleString('en-US');
}

// Cumulative distance at each waypoint.
function waypointDistances(r) {
  const out = [0];
  for (let i = 1; i < r.waypoints.length; i++) out.push(out[i - 1] + distanceNm(r.waypoints[i - 1], r.waypoints[i]));
  return out;
}

// Ground at `nm` along the route (profile samples every mile, rescaled to
// our distances).
function groundAt(profile, scale, nm) {
  if (!profile.length) return 0;
  const t = nm / scale;
  let i = profile.findIndex(([a]) => a >= t);
  if (i <= 0) return i === 0 ? profile[0][1] : profile[profile.length - 1][1];
  const [a0, f0] = profile[i - 1];
  const [a1, f1] = profile[i];
  return f0 + ((f1 - f0) * (t - a0)) / (a1 - a0 || 1);
}

// The planned altitude at each distance: climb from the departure ground,
// the legs' altitudes, a 3° descent to pattern altitude at the destination.
function planner(r, dists, profile, scale) {
  const total = dists[dists.length - 1];
  const startGround = groundAt(profile, scale, 0);
  const destGround = groundAt(profile, scale, total);
  const lastAlt = legAltFt(r, r.waypoints.length - 1);
  const todNm = Math.max(0, total - Math.max(0, lastAlt - (destGround + kPatternFt)) / kDescentFtPerNm);
  const legAt = (nm) => {
    for (let i = 1; i < dists.length; i++) if (nm <= dists[i] + 1e-6) return legAltFt(r, i);
    return lastAlt;
  };
  const alt = (nm) => {
    const climb = startGround + nm * kClimbFtPerNm;
    const descent = destGround + kPatternFt + (total - nm) * kDescentFtPerNm;
    return Math.min(legAt(nm), climb, Math.max(descent, destGround + kPatternFt));
  };
  return { alt, todNm, total, destGround };
}

function setOpen(on) {
  open = on;
  try {
    localStorage.setItem(kStorageKey, on ? '1' : '0');
  } catch (e) {
    // per-viewer convenience only
  }
  $('map-profile-btn').classList.toggle('active', on);
  render();
  window.dispatchEvent(new Event('resize')); // the map shrinks/grows
}

async function loadTerrain(r, key) {
  loadingKey = key;
  try {
    const t = await GetRouteTerrain({ name: r.name || '', cruiseFt: r.cruiseFt || 3500, tasKt: r.tasKt || 100, waypoints: r.waypoints });
    terrain = { key, profile: t.profile || [], source: t.source };
    failedKey = '';
  } catch (e) {
    failedKey = key;
    terrain = { key, profile: [], source: '', error: String(e) };
  } finally {
    loadingKey = '';
  }
  render();
}

// Position along the route: the passed legs plus the way along the active one.
function selfAlong(r, dists, self) {
  const a = activeIndex(r);
  const from = r.waypoints[a - 1];
  const to = r.waypoints[a];
  const leg = dists[a] - dists[a - 1];
  return dists[a - 1] + Math.max(0, Math.min(leg, alongTrackNm(from, to, self)));
}

function render() {
  const box = $('vprofile');
  if (!box) return;
  const r = currentRoute();
  box.style.display = open ? '' : 'none';
  if (!open) return;
  if (!r) {
    box.innerHTML = '<div class="vp-empty">Plan a route (Route button) - the profile shows the ground along it, your planned and flown altitude.</div>';
    return;
  }
  const key = routeKey(r);
  if (!terrain || terrain.key !== key) {
    if (loadingKey !== key && failedKey !== key) loadTerrain(r, key);
    box.innerHTML = '<div class="vp-empty">Reading the terrain along the route...</div>';
    return;
  }
  if (terrain.error) {
    box.innerHTML = `<div class="vp-empty">Terrain unavailable: ${esc(terrain.error)}</div>`;
    return;
  }

  const dists = waypointDistances(r);
  const total = dists[dists.length - 1] || 1;
  const profile = terrain.profile;
  const scale = total / ((profile.length && profile[profile.length - 1][0]) || total);
  const plan = planner(r, dists, profile, scale);

  // Flown trail for this route.
  const self = lastSelf;
  let along = null;
  if (self) {
    along = selfAlong(r, dists, self);
    if (trail.key !== key) trail = { key, pts: [] };
    const last = trail.pts[trail.pts.length - 1];
    if (!self.onGround && (!last || Math.abs(last[0] - along) > 0.15 || Math.abs(last[1] - self.altFt) > 80)) {
      trail.pts.push([along, self.altFt]);
      if (trail.pts.length > 3000) trail.pts.shift();
    }
  }

  // Scales.
  const W = Math.max(300, box.clientWidth || 800);
  const H = 150;
  const padL = 44;
  const padR = 10;
  const padT = 8;
  const padB = 18;
  let top = 0;
  for (let i = 1; i < r.waypoints.length; i++) top = Math.max(top, legAltFt(r, i));
  for (const [, ft] of profile) top = Math.max(top, ft);
  if (self) top = Math.max(top, self.altFt);
  top = Math.ceil((top + 1000) / 1000) * 1000;
  const x = (nm) => padL + (nm / total) * (W - padL - padR);
  const y = (ft) => H - padB - (Math.max(0, ft) / top) * (H - padB - padT);
  const parts = [];

  const step = top > 12000 ? 4000 : top > 6000 ? 2000 : 1000;
  for (let ft = 0; ft <= top; ft += step) {
    parts.push(`<line x1="${padL}" x2="${W - padR}" y1="${y(ft)}" y2="${y(ft)}" class="vp-grid"/>`);
    parts.push(`<text x="${padL - 4}" y="${y(ft) + 3}" class="vp-axis" text-anchor="end">${fmtFt(ft)}</text>`);
  }
  // Waypoints.
  r.waypoints.forEach((w, i) => {
    const wx = x(dists[i]);
    parts.push(`<line x1="${wx}" x2="${wx}" y1="${padT}" y2="${H - padB}" class="vp-wpline"/>`);
    const name = w.kind === 'USR' ? (w.name ? w.name.split(' · ')[0] : `WPT${i + 1}`) : w.ident;
    const anchor = i === 0 ? 'start' : i === r.waypoints.length - 1 ? 'end' : 'middle';
    parts.push(`<text x="${wx}" y="${H - 5}" class="vp-axis" text-anchor="${anchor}">${esc(name)}</text>`);
  });

  // Terrain, with the stretches too close to the plan in red.
  if (profile.length > 1) {
    const pts = profile.map(([nm, ft]) => `${x(nm * scale).toFixed(1)},${y(ft).toFixed(1)}`);
    parts.push(`<polygon points="${x(0)},${y(0)} ${pts.join(' ')} ${x(total)},${y(0)}" class="vp-terrain"/>`);
    let tight = 0;
    const climbTop = (legAltFt(r, 1) - groundAt(profile, scale, 0)) / kClimbFtPerNm;
    for (let i = 1; i < profile.length; i++) {
      const nm = profile[i][0] * scale;
      if (nm < climbTop || nm > plan.todNm) continue; // climb and descent run close to the ground anyway
      if (profile[i][1] > plan.alt(nm) - kPlanClearanceFt) {
        tight++;
        const x0 = x(profile[i - 1][0] * scale);
        const x1 = x(nm);
        parts.push(`<rect x="${x0}" y="${padT}" width="${Math.max(1, x1 - x0)}" height="${y(0) - padT}" class="vp-danger"><title>Less than ${kPlanClearanceFt} ft above the ground here</title></rect>`);
      }
    }
    if (tight) parts.push(`<text x="${W - padR - 4}" y="${padT + 10}" class="vp-warn-text" text-anchor="end">⚠ ${tight} NM with less than ${kPlanClearanceFt} ft above the ground</text>`);
  }

  // Planned path.
  const planPts = [];
  for (let i = 0; i <= 200; i++) {
    const nm = (total * i) / 200;
    planPts.push(`${x(nm).toFixed(1)},${y(plan.alt(nm)).toFixed(1)}`);
  }
  parts.push(`<polyline points="${planPts.join(' ')}" class="vp-plan"/>`);
  // Top of descent.
  if (plan.todNm > 0 && plan.todNm < total) {
    const tx = x(plan.todNm);
    const ty = y(plan.alt(plan.todNm));
    parts.push(`<path d="M${tx - 5},${ty - 9} L${tx + 5},${ty - 9} L${tx},${ty - 2} Z" class="vp-tod"/>`);
    parts.push(`<text x="${tx}" y="${ty - 12}" class="vp-tod-text" text-anchor="middle">TOD</text>`);
  }
  // Flown.
  if (trail.key === key && trail.pts.length > 1) {
    parts.push(`<polyline points="${trail.pts.map(([nm, ft]) => `${x(nm).toFixed(1)},${y(ft).toFixed(1)}`).join(' ')}" class="vp-flown"/>`);
  }

  // The aircraft and the status line.
  let status = '';
  let statusClass = '';
  if (self && along !== null) {
    const sx = x(along);
    const sy = y(self.altFt);
    parts.push(`<circle cx="${sx}" cy="${sy}" r="5" class="vp-self"/>`);
    let aheadMax = 0;
    let aheadAt = 0;
    for (const [a, ft] of profile) {
      const nm = a * scale;
      if (nm >= along && nm <= along + kLookAheadNm && ft > aheadMax) {
        aheadMax = ft;
        aheadAt = nm - along;
      }
    }
    const msgs = [];
    if (!self.onGround) {
      const clearance = self.altFt - aheadMax;
      if (clearance < kLiveClearanceFt && along < total - 2) {
        statusClass = 'vp-alarm';
        msgs.push(`⚠ Terrain ahead: ${fmtFt(aheadMax)} ft ${aheadAt < 0.5 ? 'right here' : `in ${aheadAt.toFixed(0)} NM`} - you are at ${fmtFt(self.altFt)} ft`);
        parts.push(`<line x1="${sx}" y1="${sy}" x2="${x(along + aheadAt)}" y2="${y(aheadMax)}" class="vp-alarm-line"/>`);
      } else {
        msgs.push(`Highest ground next ${kLookAheadNm} NM: ${fmtFt(aheadMax)} ft (${fmtFt(clearance)} ft below you)`);
      }
      const gs = self.groundspeedKt > 30 ? self.groundspeedKt : r.tasKt || 100;
      if (along < plan.todNm) {
        const nm = plan.todNm - along;
        msgs.push(`TOD in ${nm.toFixed(0)} NM (${Math.round((nm / gs) * 60)} min)`);
      } else if (along < total) {
        const above = self.altFt - plan.alt(along);
        if (above > 300) {
          msgs.push(`${fmtFt(above)} ft above the 3° path - descend (~${Math.round((gs * kDescentFtPerNm) / 60 / 50) * 50} fpm keeps it)`);
          if (!statusClass) statusClass = 'vp-hint';
        } else msgs.push('On the descent');
      }
    }
    status = msgs.join(' · ');
  }
  box.innerHTML = `<div class="vp-head"><span class="vp-title">Profile</span><span class="vp-status ${statusClass}">${esc(status)}</span>
      <span class="vp-legend"><i class="lg-plan"></i>plan <i class="lg-flown"></i>flown <i class="lg-terrain"></i>ground ±1 NM</span></div>
    <svg width="${W}" height="${H}" viewBox="0 0 ${W} ${H}" class="vp-svg" role="img" aria-label="Vertical profile of the route">${parts.join('')}</svg>`;
}

// Called by map.js on every status event.
export function updateVProfile(self) {
  lastSelf = self || null;
  if (open) render();
}

export function initVProfile() {
  let stored = '0';
  try {
    stored = localStorage.getItem(kStorageKey) || '0';
  } catch (e) {
    // per-viewer convenience only
  }
  $('map-profile-btn').addEventListener('click', () => setOpen(!open));
  new ResizeObserver(() => open && render()).observe($('vprofile'));
  setOpen(stored === '1');
}
