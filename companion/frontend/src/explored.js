// Explored (companion/explored.go): fog of war over the world. The fog is
// a canvas on top of the map; every track cuts a clear swath of
// exploredRadiusNm into it. The base map stays the normal map - this page
// has its own, the EFB map is untouched.
import * as maplibregl from 'maplibre-gl';
import 'maplibre-gl/dist/maplibre-gl.css';
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';

import { BrowserOpenURL } from '../wailsjs/runtime/runtime';
import { GetExplored, GetExploredAirports, GetSightCollection, ScanFlightSights } from '../wailsjs/go/main/App';

maplibregl.setWorkerUrl(workerUrl);

const kStyle = 'https://tiles.openfreemap.org/styles/liberty';
const kVisited = '#f5d142';
const kSeen = '#5aa9e6';
const kNotYet = '#8b949e';
const kSight = '#c678dd';
const kSightIcons = {
  castle: '🏰', ruins: '🏚️', palace: '🏛️', lighthouse: '🗼', mountain: '⛰️', volcano: '🌋', dam: '🧱', waterfall: '💦', lake: '🏞️',
  tower: '📡', cathedral: '⛪', bridge: '🌉', island: '🏝️', glacier: '🧊', fjord: '🌊', reservoir: '💧', river: '〰️', attraction: '⭐',
};
// For scale: the area explored, compared with places people know.
const kAreas = [
  ['Germany', 357588], ['Bavaria', 70550], ['Switzerland', 41285], ['North Rhine-Westphalia', 34110],
  ['Mallorca', 3640], ['Saarland', 2570], ['Berlin', 891], ['Lake Constance', 536],
];

let map = null;
let fog = null;
let mapFailed = false;
let explored = null;
let selected = '';
let popup = null;
let styleReady = false;
let sights = null; // SightCollection
let sightKind = ''; // filter, '' = all
let scanning = false;
let fitted = false; // fit to the flights once, then keep the user's view

const $ = (id) => document.getElementById(id);

function esc(text) {
  return String(text ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
}

function flagOf(iso2) {
  if (!/^[A-Z]{2}$/.test(iso2 || '')) return '';
  return String.fromCodePoint(...[...iso2].map((c) => 0x1f1e6 + c.charCodeAt(0) - 65));
}

function n(v, digits = 0) {
  return Number(v).toLocaleString(undefined, { maximumFractionDigits: digits });
}

function comparison(km2) {
  if (km2 <= 0) return 'Fly somewhere and the fog clears.';
  for (const [name, area] of kAreas) {
    if (km2 >= area) return `${n(km2 / area, km2 / area < 10 ? 1 : 0)}× the size of ${name}`;
  }
  return `${n((km2 / 536) * 100)} % of Lake Constance`;
}

// --- Fog ---------------------------------------------------------------------------

function drawFog() {
  if (!map || !fog) return;
  const box = map.getContainer();
  const dpr = window.devicePixelRatio || 1;
  const w = box.clientWidth;
  const h = box.clientHeight;
  if (fog.width !== Math.round(w * dpr) || fog.height !== Math.round(h * dpr)) {
    fog.width = Math.round(w * dpr);
    fog.height = Math.round(h * dpr);
    fog.style.width = `${w}px`;
    fog.style.height = `${h}px`;
  }
  const ctx = fog.getContext('2d');
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.globalCompositeOperation = 'source-over';
  ctx.clearRect(0, 0, w, h);
  ctx.fillStyle = 'rgba(14, 18, 28, 0.82)';
  ctx.fillRect(0, 0, w, h);
  if (!explored || !explored.tracks.length) return;

  // The swath radius in pixels at the map's centre latitude.
  const c = map.getCenter();
  const r = Math.abs(map.project([c.lng, c.lat + explored.radiusNm / 60]).y - map.project([c.lng, c.lat]).y);
  ctx.globalCompositeOperation = 'destination-out';
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';
  const paths = explored.tracks.map((t) => {
    const p = new Path2D();
    t.forEach((pt, i) => {
      const xy = map.project(pt);
      if (i === 0) p.moveTo(xy.x, xy.y);
      else p.lineTo(xy.x, xy.y);
    });
    if (t.length === 1) {
      const xy = map.project(t[0]);
      p.lineTo(xy.x + 0.01, xy.y);
    }
    return p;
  });
  // Soft edge first (several faint passes), then the clear swath.
  for (const [width, alpha] of [[3, 0.12], [2.8, 0.12], [2.6, 0.15], [2.4, 0.2], [2.2, 0.3], [2, 1]]) {
    ctx.lineWidth = Math.max(r * width, 3);
    ctx.strokeStyle = `rgba(0, 0, 0, ${alpha})`;
    for (const p of paths) ctx.stroke(p);
  }
}

function initMap() {
  if (map || mapFailed) return;
  try {
    map = new maplibregl.Map({ container: 'ex-map', style: kStyle, center: [10, 51], zoom: 5, attributionControl: { compact: true } });
  } catch (e) {
    mapFailed = true;
    $('ex-map').textContent = 'The map could not be started.';
    return;
  }
  map.addControl(new maplibregl.NavigationControl({ showCompass: false }), 'top-right');
  fog = document.createElement('canvas');
  fog.className = 'ex-fog';
  map.getCanvasContainer().parentNode.insertBefore(fog, map.getCanvasContainer().nextSibling);
  map.on('render', drawFog);
  map.on('resize', drawFog);
  map.on('load', () => {
    map.addSource('ex-airports', { type: 'geojson', data: { type: 'FeatureCollection', features: [] } });
    map.addLayer({
      id: 'ex-airports', type: 'circle', source: 'ex-airports',
      paint: {
        'circle-radius': ['interpolate', ['linear'], ['zoom'], 4, ['match', ['get', 'status'], 0, 2.5, 4], 9, ['match', ['get', 'status'], 0, 5, 8]],
        'circle-color': ['match', ['get', 'status'], 2, kVisited, 1, kSeen, kNotYet],
        'circle-stroke-color': '#10141c',
        'circle-stroke-width': 1.5,
      },
    });
    map.on('mousemove', 'ex-airports', (e) => {
      const f = e.features[0];
      map.getCanvas().style.cursor = 'pointer';
      const what = ['Not yet', 'Seen from above', 'Visited'][f.properties.status];
      if (!popup) popup = new maplibregl.Popup({ closeButton: false, closeOnClick: false, className: 'ex-popup' });
      popup.setLngLat(f.geometry.coordinates)
        .setHTML(`<b>${esc(f.properties.ident)}</b> ${esc(f.properties.name)}<br>${what}`)
        .addTo(map);
    });
    map.on('mouseleave', 'ex-airports', () => {
      map.getCanvas().style.cursor = '';
      if (popup) popup.remove();
    });
    map.addSource('ex-sights', { type: 'geojson', data: { type: 'FeatureCollection', features: [] } });
    map.addLayer({
      id: 'ex-sights', type: 'circle', source: 'ex-sights',
      paint: { 'circle-radius': ['interpolate', ['linear'], ['zoom'], 4, 3.5, 9, 7], 'circle-color': kSight, 'circle-stroke-color': '#ffffff', 'circle-stroke-width': 1.5 },
    });
    map.on('mousemove', 'ex-sights', (e) => {
      const f = e.features[0];
      map.getCanvas().style.cursor = 'pointer';
      if (!popup) popup = new maplibregl.Popup({ closeButton: false, closeOnClick: false, className: 'ex-popup' });
      popup.setLngLat(f.geometry.coordinates).setHTML(`${kSightIcons[f.properties.kind] || '⭐'} <b>${esc(f.properties.name)}</b><br>${esc(f.properties.kind)}`).addTo(map);
    });
    map.on('mouseleave', 'ex-sights', () => {
      map.getCanvas().style.cursor = '';
      if (popup) popup.remove();
    });
    styleReady = true;
    drawSightsOnMap();
    if (selected) showCountry(selected, false);
    if (explored && !fitted) {
      fitted = true;
      fitTracks();
    }
  });
}

function fitTracks() {
  if (!map || !explored || !explored.tracks.length) return;
  const all = explored.tracks.flat();
  const b = all.reduce((acc, p) => acc.extend(p), new maplibregl.LngLatBounds(all[0], all[0]));
  map.fitBounds(b, { padding: 60, maxZoom: 9, duration: 0 });
}

// --- Countries ---------------------------------------------------------------------

function renderCountries() {
  const el = $('ex-countries');
  if (!explored.countries.length) {
    el.innerHTML = '<div class="ex-empty">No airports yet - your first flight puts a country here.</div>';
    return;
  }
  el.innerHTML = explored.countries.map((c) => {
    const v = (c.visited / c.total) * 100;
    const s = (c.overflown / c.total) * 100;
    return `<button type="button" class="ex-country${c.iso3 === selected ? ' on' : ''}" data-iso3="${esc(c.iso3)}"
        title="${esc(c.name)}: ${c.visited} visited, ${c.overflown} seen from above, ${c.total} airports">
      <div class="ex-c-head"><span>${flagOf(c.iso2)} ${esc(c.name)}</span><span class="ex-c-num">${n(((c.visited + c.overflown) / c.total) * 100, 1)} %</span></div>
      <div class="ex-c-bar"><i style="width:${v}%; background:${kVisited}"></i>${s > 0 ? `<i style="width:${s}%; background:${kSeen}"></i>` : ''}</div>
      <div class="ex-c-sub">${n(c.visited)} visited · ${n(c.overflown)} seen from above · ${n(c.total)} airports</div>
    </button>`;
  }).join('');
}

async function showCountry(iso3, fit = true) {
  selected = iso3;
  renderCountries();
  if (!map || !styleReady) return;
  let aps;
  try {
    aps = await GetExploredAirports(iso3);
  } catch (e) {
    return;
  }
  if (selected !== iso3) return;
  map.getSource('ex-airports').setData({
    type: 'FeatureCollection',
    features: aps.map(([ident, name, lat, lon, status]) => ({
      type: 'Feature', properties: { ident, name, status }, geometry: { type: 'Point', coordinates: [lon, lat] },
    })).sort((a, b) => a.properties.status - b.properties.status), // visited on top
  });
  if (fit && aps.length) {
    const b = aps.reduce((acc, a) => acc.extend([a[3], a[2]]), new maplibregl.LngLatBounds([aps[0][3], aps[0][2]], [aps[0][3], aps[0][2]]));
    map.fitBounds(b, { padding: 40, maxZoom: 8 });
  }
}

export async function showExplored() {
  initMap();
  if (map) map.resize();
  try {
    explored = await GetExplored();
  } catch (e) {
    $('ex-stats').innerHTML = `<div class="ex-empty">${esc(String(e))}</div>`;
    return;
  }
  $('ex-stats').innerHTML = `
    <div class="ex-tile ex-tile-main"><b>${n(explored.areaKm2)} km²</b><span>explored - ${esc(comparison(explored.areaKm2))}</span></div>
    <div class="ex-tile"><b><i class="ex-dot" style="background:${kVisited}"></i>${n(explored.visited)}</b><span>airports visited</span></div>
    <div class="ex-tile"><b><i class="ex-dot" style="background:${kSeen}"></i>${n(explored.overflown)}</b><span>seen from above</span></div>
    <div class="ex-tile"><b>${n(explored.countries.length)}</b><span>countr${explored.countries.length === 1 ? 'y' : 'ies'}</span></div>`;
  if (!selected && explored.countries.length) selected = explored.countries[0].iso3;
  loadSights();
  renderCountries();
  drawFog();
  if (map && styleReady) {
    if (selected) showCountry(selected, false);
    if (!fitted) {
      fitted = true;
      fitTracks();
    }
  }
}

$('ex-countries').addEventListener('click', (e) => {
  const b = e.target.closest('.ex-country');
  if (b) showCountry(b.dataset.iso3);
});
$('ex-fit').addEventListener('click', fitTracks);

// --- Sights collection (companion/sightcollection.go) ----------------------------

function drawSightsOnMap() {
  if (!map || !styleReady || !sights) return;
  map.getSource('ex-sights').setData({
    type: 'FeatureCollection',
    features: sights.sights.filter((x) => !sightKind || x.kind === sightKind).map((x) => ({
      type: 'Feature', properties: { name: x.name, kind: x.kind }, geometry: { type: 'Point', coordinates: [x.lon, x.lat] },
    })),
  });
}

function renderSights() {
  const list = sights.sights;
  $('ex-s-count').textContent = list.length ? `${list.length} sight${list.length === 1 ? '' : 's'}` : '';
  const kinds = Object.entries(sights.kinds).sort((a, b) => b[1] - a[1]);
  $('ex-s-kinds').innerHTML = kinds.length > 1
    ? `<button type="button" data-kind="" class="${sightKind ? '' : 'on'}">All</button>` +
      kinds.map(([k, c]) => `<button type="button" data-kind="${esc(k)}" class="${k === sightKind ? 'on' : ''}">${kSightIcons[k] || '⭐'} ${esc(k)} · ${c}</button>`).join('')
    : '';
  const shown = list.filter((x) => !sightKind || x.kind === sightKind);
  $('ex-s-grid').innerHTML = shown.length ? shown.map((x) => `
    <button type="button" class="ex-sight" data-id="${esc(x.id)}" title="${esc(x.name)} - ${x.links} Wikipedia articles. Click: show on the map, double-click: open Wikidata">
      <div class="ex-s-img"${x.image ? ` style="background-image:url('${esc(x.image)}')"` : ''}>${x.image ? '' : kSightIcons[x.kind] || '⭐'}${x.times > 1 ? `<span class="ex-s-times">${x.times}×</span>` : ''}</div>
      <div class="ex-s-text"><b>${kSightIcons[x.kind] || '⭐'} ${esc(x.name)}</b>
        <span>${esc(x.kind)} · first seen ${esc(new Date(x.seen * 1000).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' }))}</span>
        <span>${esc(x.route)}</span></div>
    </button>`).join('')
    : `<div class="ex-empty">${sights.pending.length ? 'Looking for sights along your flights...' : 'No sights yet - fly past a castle, a lake or a mountain and it shows up here.'}</div>`;
  drawSightsOnMap();
}

async function scanPending() {
  if (scanning || !sights || !sights.pending.length) return;
  scanning = true;
  const total = sights.pending.length;
  let done = 0;
  try {
    while (sights.pending.length) {
      $('ex-s-progress').textContent = `Looking for sights along your flights... ${done + 1} / ${total}`;
      sights = await ScanFlightSights(sights.pending[0]);
      done++;
      renderSights();
    }
    $('ex-s-progress').textContent = '';
  } catch (e) {
    $('ex-s-progress').innerHTML = `${esc(String(e))} - <a href="#" id="ex-s-retry">try again</a>`;
    const retry = $('ex-s-retry');
    if (retry) retry.addEventListener('click', (ev) => { ev.preventDefault(); scanPending(); });
  } finally {
    scanning = false;
  }
}

async function loadSights() {
  try {
    sights = await GetSightCollection();
  } catch (e) {
    $('ex-s-progress').textContent = String(e);
    return;
  }
  renderSights();
  scanPending();
}

$('ex-s-kinds').addEventListener('click', (e) => {
  const b = e.target.closest('button[data-kind]');
  if (!b) return;
  sightKind = b.dataset.kind;
  renderSights();
});
$('ex-s-grid').addEventListener('click', (e) => {
  const b = e.target.closest('.ex-sight');
  const x = b && sights.sights.find((s) => s.id === b.dataset.id);
  if (!x || !map) return;
  $('ex-map').scrollIntoView({ behavior: 'smooth', block: 'center' });
  map.flyTo({ center: [x.lon, x.lat], zoom: Math.max(map.getZoom(), 10) });
  if (!popup) popup = new maplibregl.Popup({ closeButton: false, closeOnClick: false, className: 'ex-popup' });
  popup.setLngLat([x.lon, x.lat]).setHTML(`${kSightIcons[x.kind] || '⭐'} <b>${esc(x.name)}</b><br>${esc(x.kind)}`).addTo(map);
});
$('ex-s-grid').addEventListener('dblclick', (e) => {
  const b = e.target.closest('.ex-sight');
  const x = b && sights.sights.find((s) => s.id === b.dataset.id);
  if (x && x.wiki) BrowserOpenURL(x.wiki);
});
