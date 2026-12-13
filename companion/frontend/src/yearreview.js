// "Your year in the air" (companion/yearreview.go): a slideshow over one
// calendar year of the logbook, opened from the Logbook page. Arrow keys
// or clicks move through the slides; Esc closes.
import * as maplibregl from 'maplibre-gl';
import 'maplibre-gl/dist/maplibre-gl.css';
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';

import { GetYearReview } from '../wailsjs/go/main/App';

maplibregl.setWorkerUrl(workerUrl);

const kMonths = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
const kBackgrounds = [
  'linear-gradient(135deg, #0f2027, #203a43 50%, #2c5364)',
  'linear-gradient(135deg, #1d2b64, #3a3f8f)',
  'linear-gradient(135deg, #0b3d2e, #13624a)',
  'linear-gradient(135deg, #42275a, #734b6d)',
  'linear-gradient(135deg, #3e1f0d, #8a4b1c)',
  'linear-gradient(135deg, #1f1c2c, #4b3f72)',
  'linear-gradient(135deg, #102a43, #1e4e79)',
  'linear-gradient(135deg, #2b1331, #6a2c4e)',
];

let review = null;
let slides = [];
let index = 0;
let overlay = null;
let map = null;

function esc(text) {
  return String(text ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
}

function flagOf(iso2) {
  if (!/^[A-Z]{2}$/.test(iso2 || '')) return '🏳';
  return String.fromCodePoint(...[...iso2].map((c) => 0x1f1e6 + c.charCodeAt(0) - 65));
}

function date(unix) {
  return new Date(unix * 1000).toLocaleDateString(undefined, { day: 'numeric', month: 'long' });
}

function n(v, digits = 0) {
  return Number(v).toLocaleString(undefined, { maximumFractionDigits: digits });
}

// A fun yardstick for the distance flown.
function distanceLike(nm) {
  const km = nm * 1.852;
  if (nm >= 21600) return `${n(nm / 21600, 1)} times around the equator`;
  if (km >= 3900) return `Lisbon to Moscow ${n(km / 3900, 1)} times`;
  if (km >= 876) return `${n(km / 876, 1)} times Flensburg to Munich`;
  return `${n(km)} km - a good start`;
}

function monthChart(r) {
  const max = Math.max(...r.monthHours, 0.1);
  const bars = r.monthHours.map((h, i) => {
    const pct = (h / max) * 100;
    const busiest = i + 1 === r.busiestMonth;
    return `<div class="yr-bar" title="${kMonths[i]}: ${n(h, 1)} h">
      ${busiest ? `<span class="yr-bar-val">${n(h, 1)} h</span>` : ''}
      <div class="yr-bar-fill${busiest ? ' top' : ''}" style="height:${Math.max(pct, h > 0 ? 3 : 0)}%"></div>
      <span class="yr-bar-m">${kMonths[i][0]}</span>
    </div>`;
  }).join('');
  return `<div class="yr-chart" role="img" aria-label="Hours flown per month">${bars}</div>`;
}

function buildSlides(r) {
  const s = [];
  s.push(`<div class="yr-kicker">XPMultiCrew</div><div class="yr-huge">${r.year}</div><div class="yr-big">Your year in the air</div>
    <div class="yr-sub">${r.flights ? `From ${esc(date(r.first))} to ${esc(date(r.last))}. Ready?` : 'No recorded flights this year.'}</div>`);
  if (!r.flights) return s;
  s.push(`<div class="yr-kicker">You flew</div><div class="yr-huge">${n(r.hours, 1)} h</div>
    <div class="yr-big">${n(r.flights)} flights · ${n(r.distanceNm)} NM · ${n(r.landings)} landings</div>
    <div class="yr-sub">That's ${esc(distanceLike(r.distanceNm))}.</div>`);
  if (r.busiestMonth) {
    s.push(`<div class="yr-kicker">Your busiest month</div><div class="yr-huge">${kMonths[r.busiestMonth - 1]}</div>
      ${monthChart(r)}<div class="yr-sub">Hours in the air per month</div>`);
  }
  if (r.aircraft.length) {
    const top = r.aircraft[0];
    const rest = r.aircraft.slice(1, 4).map((a) => `${esc(a.icao)} · ${n(a.hours, 1)} h`).join('<br>');
    s.push(`<div class="yr-kicker">Your favourite aircraft</div><div class="yr-huge">${esc(top.icao)}</div>
      <div class="yr-big">${n(top.hours, 1)} h in ${n(top.flights)} flight${top.flights === 1 ? '' : 's'}</div>
      ${rest ? `<div class="yr-sub">Also in your hangar:<br>${rest}</div>` : `<div class="yr-sub">True love - you flew nothing else.</div>`}`);
  }
  if (r.buddies.length) {
    const b = r.buddies[0];
    const others = r.buddies.slice(1, 4).map((x) => `${esc(x.callsign)} · ${n(x.hours, 1)} h`).join('<br>');
    s.push(`<div class="yr-kicker">Your wingman of the year</div><div class="yr-huge">${esc(b.callsign)}</div>
      <div class="yr-big">${n(b.hours, 1)} h together in ${n(b.flights)} flight${b.flights === 1 ? '' : 's'}</div>
      <div class="yr-sub">${n(r.togetherHours, 1)} of your ${n(r.hours, 1)} hours were with company.${others ? `<br><br>Also along:<br>${others}` : ''}</div>`);
  }
  const flags = r.countries.map((c) => `<span title="${esc(c.name)}">${flagOf(c.iso2)}</span>`).join(' ');
  s.push(`<div class="yr-kicker">Places</div><div class="yr-huge">${n(r.airports)}</div>
    <div class="yr-big">airports${r.newAirports ? ` - ${n(r.newAirports)} of them new to you` : ''}</div>
    ${flags ? `<div class="yr-flags">${flags}</div>` : ''}
    <div class="yr-sub">${r.countries.length ? `${n(r.countries.length)} countr${r.countries.length === 1 ? 'y' : 'ies'}${r.newCountries ? `, ${n(r.newCountries)} new stamp${r.newCountries === 1 ? '' : 's'} in your passport` : ''}. ` : ''}${r.favAirport ? `Home of the year: ${esc(r.favAirport)} (${n(r.favVisits)}×).` : ''}</div>`);
  const recs = [];
  if (r.longest) recs.push(`<div class="yr-rec"><b>${n(r.longest.value)} NM</b>Longest flight · ${esc(r.longest.route)} · ${esc(date(r.longest.date))}</div>`);
  if (r.highest) recs.push(`<div class="yr-rec"><b>${n(r.highest.value)} ft</b>Highest · ${esc(r.highest.route)}</div>`);
  if (r.bestLanding) recs.push(`<div class="yr-rec"><b>${n(r.bestLanding.value)} points</b>Best landing · ${esc(r.bestLanding.route)} · ${esc(date(r.bestLanding.date))}</div>`);
  if (r.butters) recs.push(`<div class="yr-rec"><b>${n(r.butters)} 🧈</b>Butter landing${r.butters === 1 ? '' : 's'} (90+ points)</div>`);
  if (r.nightLandings) recs.push(`<div class="yr-rec"><b>${n(r.nightLandings)} 🌙</b>Night landing${r.nightLandings === 1 ? '' : 's'}</div>`);
  if (recs.length) s.push(`<div class="yr-kicker">Records</div><div class="yr-recs">${recs.join('')}</div>`);
  if (r.tracks.length) s.push('<div class="yr-kicker">Everywhere you flew</div><div id="yr-map"></div>');
  s.push(`<div class="yr-kicker">That was ${r.year}</div><div class="yr-huge">✈</div>
    <div class="yr-big">${r.badgesUp ? `${n(r.badgesUp)} passport badge${r.badgesUp === 1 ? '' : 's'} levelled up this year.` : 'Thanks for flying!'}</div>
    <div class="yr-sub">See you in the air in ${r.year + 1}.</div>`);
  return s;
}

function showMap() {
  const el = document.getElementById('yr-map');
  if (!el || !review) return;
  if (map) {
    map.remove();
    map = null;
  }
  try {
    map = new maplibregl.Map({ container: el, style: 'https://tiles.openfreemap.org/styles/dark', center: [10, 50], zoom: 4, attributionControl: { compact: true }, interactive: true });
  } catch (e) {
    el.textContent = 'The map could not be started.';
    return;
  }
  map.on('load', () => {
    map.addSource('yr-tracks', {
      type: 'geojson',
      data: { type: 'FeatureCollection', features: review.tracks.map((t) => ({ type: 'Feature', properties: {}, geometry: { type: 'LineString', coordinates: t } })) },
    });
    map.addLayer({ id: 'yr-tracks', type: 'line', source: 'yr-tracks', layout: { 'line-cap': 'round', 'line-join': 'round' }, paint: { 'line-color': '#f5d142', 'line-width': 2, 'line-opacity': 0.85 } });
    const all = review.tracks.flat();
    const b = all.reduce((acc, p) => acc.extend(p), new maplibregl.LngLatBounds(all[0], all[0]));
    map.fitBounds(b, { padding: 40, maxZoom: 9, duration: 0 });
  });
}

function render() {
  const body = overlay.querySelector('.yr-slide');
  body.innerHTML = slides[index];
  body.classList.remove('yr-in');
  void body.offsetWidth; // restart the fade-in
  body.classList.add('yr-in');
  overlay.style.background = kBackgrounds[index % kBackgrounds.length];
  overlay.querySelector('.yr-dots').innerHTML = slides.map((_, i) => `<span class="${i === index ? 'on' : ''}"></span>`).join('');
  overlay.querySelector('.yr-prev').style.visibility = index ? 'visible' : 'hidden';
  overlay.querySelector('.yr-next').textContent = index < slides.length - 1 ? 'Next ›' : 'Close';
  const years = overlay.querySelector('.yr-years');
  years.innerHTML = review.years.length > 1 ? review.years.map((y) => `<button type="button" data-year="${y}" class="${y === review.year ? 'on' : ''}">${y}</button>`).join('') : '';
  if (document.getElementById('yr-map')) showMap();
}

function go(delta) {
  const next = index + delta;
  if (next >= slides.length) {
    close();
    return;
  }
  index = Math.max(0, next);
  render();
}

function close() {
  if (map) {
    map.remove();
    map = null;
  }
  if (overlay) overlay.remove();
  overlay = null;
  document.removeEventListener('keydown', onKey);
}

function onKey(e) {
  if (e.key === 'Escape') close();
  if (e.key === 'ArrowRight' || e.key === ' ') {
    e.preventDefault();
    go(1);
  }
  if (e.key === 'ArrowLeft') go(-1);
}

async function load(year) {
  review = await GetYearReview(year);
  slides = buildSlides(review);
  index = 0;
  render();
}

export async function openYearReview(year = 0) {
  if (!overlay) {
    overlay = document.createElement('div');
    overlay.className = 'yr-overlay';
    overlay.innerHTML = `<button type="button" class="yr-close" title="Close (Esc)">✕</button>
      <div class="yr-years"></div>
      <div class="yr-slide"></div>
      <div class="yr-nav"><button type="button" class="yr-prev">‹ Back</button><div class="yr-dots"></div><button type="button" class="yr-next">Next ›</button></div>`;
    document.body.appendChild(overlay);
    overlay.querySelector('.yr-close').addEventListener('click', close);
    overlay.querySelector('.yr-prev').addEventListener('click', () => go(-1));
    overlay.querySelector('.yr-next').addEventListener('click', () => go(1));
    overlay.querySelector('.yr-years').addEventListener('click', (e) => {
      const b = e.target.closest('button[data-year]');
      if (b) load(Number(b.dataset.year));
    });
    document.addEventListener('keydown', onKey);
  }
  try {
    await load(year);
  } catch (e) {
    overlay.querySelector('.yr-slide').innerHTML = `<div class="yr-big">Couldn't build the review</div><div class="yr-sub">${esc(String(e))}</div>`;
  }
}
