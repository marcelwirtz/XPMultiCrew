# XPMultiCrew

Cross-platform (Windows + Linux) tool for X-Plane 12 that connects multiple
pilots over the internet in two modes:

1. **Formation** — everyone flies their own aircraft, sees the others
   correctly animated via CSL models (TCAS-override API + `XPLMInstance`).
2. **Shared Cockpit** — multiple pilots fly the same aircraft across
   separate X-Plane instances; the pilot flying (master) hands over the
   controls with one click.

ATC, flight plans and voice routing are explicitly out of scope. The
sections below cover the architecture and rationale for each part
(internal design notes in `docs/plan.md` are not part of this repo).

Screenshots, install guide and FAQ: [project page](https://marcelwirtz.github.io/XPMultiCrew/)
(source in `docs/`).

## Quick start (just want to use it)

Download the latest release for your OS from the
[Releases page](https://github.com/marcelwirtz/XPMultiCrew/releases) — one
zip, no separate plugin download:

1. Unzip it and run the app inside (`xpmulticrew-companion` /
   `xpmulticrew-companion.exe`).
2. In the **Setup** panel: click **Choose…** and pick your X-Plane 12
   installation folder, then click **Install / Update Plugin** — the app
   has the matching plugin build embedded and copies it into
   `Resources/plugins/XPMultiCrew/` for you (atomically, so it's safe even
   if X-Plane happens to be running - see `companion/plugin_install.go`).
3. Restart X-Plane (plugins are only loaded at startup) and use the
   Formation/Shared Cockpit panels below the Setup one.

Building from source (plugin and/or companion app separately) is still
fully supported - see the sections below. The combined download above is
the only pre-built release artifact; there's no separate plugin-only zip
anymore (there was for `v0.1.0` — dropped once the companion app could
install the plugin itself, see `companion/README.md`).

## What's new in v0.5.8: mini map in front of X-Plane
- **Mini map** (Map page → Mini map): the companion shrinks to just the map,
  in a corner of the monitor X-Plane runs on, and stays in front of the sim.
  The button in its top left corner brings the normal window back.
- It shows the layers you ticked on the Map page and always follows your
  aircraft; zooming still works. Your Follow me setting stays as it was.
- Corner and size (three presets) are under Setup → Preferences. Or drag
  the blue corner to any size - it's remembered.
- If the mini map disappears behind X-Plane on Windows, set X-Plane to run
  in a window instead of fullscreen.
- Linux: on Wayland desktops the companion now runs through XWayland, since
  Wayland doesn't let an app place its window or keep it in front. It also
  remembers its window position there now. Start it with
  `GDK_BACKEND=wayland` for the old behaviour (without the mini map).

## What's new in v0.5.7: dropout diagnostics, smoother short dropouts
- When your buddy's aircraft drops out for a moment in Multiplayer, it now
  keeps flying on its last course for up to 4 s (was: stopped dead in
  mid-air after 1.5 s) and only disappears after 20 s without data (was
  8 s) - short hiccups barely show any more.
- **Dropout diagnostics** in X-Plane's `Log.txt`, always on: every gap of
  more than 1.5 s is logged with how long it was, which way the data came
  back (direct, relay or LAN) and the verdict from the sequence numbers -
  "the sender sent nothing meanwhile" (their sim stood still: scenery
  loading, a freeze, a pause) or "the packets were lost on the way" (the
  network). Your own side logs "our sim stood still for X s" when it
  stopped sending. If you still see dropouts, send both pilots' `Log.txt`.
- `tools/formation_fake_peer` takes a fifth argument `gaps` to drop out on
  purpose (stall and packet loss in turn) for testing this solo.

## What's new in v0.5.6: Follow the Greens, live profile, runway check
- **Follow the Greens** (Airports page → diagram → Taxi guidance): pick
  where you are (your aircraft or a parking position) and where you want
  to go (a runway or a parking position). The companion plans the route
  over the airport's taxiways from X-Plane's own airport data and draws
  it on the diagram; in the sim, glowing green centreline lights light up
  ahead of you and go out behind you. A red stop bar stands before every
  runway on the way - stop at it and it goes out, the greens carry on.
  Switch it on and off in X-Plane under Plugins → XPMultiCrew → Follow
  the Greens, or bind a key to `xpmulticrew/taxi_guide_toggle`.
- **Live profile** (Map → Profile): the ground along your route from
  X-Plane's scenery, your planned altitude with climb and a 3° descent,
  where you actually flew, the top of descent ("TOD in 12 NM"), stretches
  with less than 1000 ft above the ground in red, and a warning when the
  ground in the next 10 NM comes within 500 ft of you.
- **Runway check** (Airports page): for your aircraft in the sim, the
  takeoff and landing distance over 50 ft per runway - from its stall
  speed, weight, the temperature, field elevation, wind and surface - as
  green/yellow/red bars against the runway length. A rough estimate
  (calibrated on the C172 POH), not a replacement for your aircraft's
  performance tables.

## What's new in v0.5.5: Evening check, Explored, SimBrief, your year in the air, German UI
- **Explored** (new page under "After the flight"): fog of war over the
  world. Every flight clears a 10 NM wide swath along its track. Shows
  the area explored, plus airports visited and seen from above, per
  country. The EFB map stays as it was - this page has its own map.
- **Sights collection** (on the Explored page): every castle, palace,
  lake, dam, mountain or lighthouse you flew past is collected
  automatically from your logbook, with a photo, the date you first saw it
  and the flight. Data from Wikidata, pictures from Wikimedia Commons.
- **Your year in the air** (Logbook page): a slideshow of your flying
  year - hours, distance, busiest month, favourite aircraft, wingman of
  the year, new airports and countries, records, and a map of every
  track you flew. Switch between years at the top.
- **SimBrief** (Map → Route): loads your latest SimBrief flight plan as
  the route (Shift-click to change the SimBrief user). Long plans are
  thinned to 40 points so you can still share them with the group. The
  Debrief draws the plan as a dashed line next to the track you flew.
- **VFR chart (OFM)**: a new map layer with the openflightmaps VFR
  charts (Europe, from zoom 6 on).
- **Pilot quiz** (new page): 10-question rounds for loading screens -
  decode METARs, name airports from their runway layout, runway numbers,
  the phonetic alphabet, ICAO prefixes, flags and rules of the air, with
  a 20-second timer and points for speed. Every round has a code: your
  buddy plays the same code and gets exactly the same questions.
- **Pilot passport** (new page under "After the flight"): a stamp for
  every country you landed in, and 22 badges in bronze/silver/gold -
  hours, landings, countries, night landings, butter landings, mountain
  airfields, the shortest runway, crossing the equator... all from the
  logbook. Copy your passport code and import your buddy's to see both
  passports side by side.
- **Tours → Historic routes**: fly real routes from aviation history, leg
  by leg, each with its story and a flying tip - the Berlin Airlift
  (1948-49), the US transcontinental air mail (1920-27), the Aéropostale
  from Toulouse to Dakar (1918-30) and the Channel pioneers (Blériot,
  the first daily airline, Lindbergh at Le Bourget). Save one as a tour:
  progress from the logbook, travel journal and share code work as usual.
  Mountain legs come with their own cruise altitude for "Plan this leg".
- **Evening check** (new page under "Fly together"): checks everything
  before you meet - X-Plane folder, plugin version (installed and
  running), CSL models, your saved rendezvous servers (are they up?) and,
  once connected, your buddy's plugin protocol, the link quality and the
  Shared Cockpit aircraft. Every warning says what to do; some have a
  button that does it.
- **Setup assistant**: on first start (or Setup → Setup assistant) a
  short walk through finding X-Plane (Steam libraries included),
  installing the plugin, callsign and server - then straight to the
  Evening check.
- **German UI**: Setup → Preferences → Language / Sprache.
- **Plugin load**: the plugin measures its own time per X-Plane frame;
  Diagnostics shows it, the Evening check warns when it's high, and with
  the debug log on it's written to Log.txt every 5 s. Both pilots need
  v0.5.5 for the peer-protocol check.
- Project page with screenshots, install guide and FAQ in `docs/`
  (GitHub Pages).

## What's new in v0.5.4: Shared Cockpit co-pilot fixes

Found in a solo test with the new fake second pilot. Both pilots should
update: the engine gauges come from the pilot flying's side (with a v0.5.3
pilot flying you only get the RPM).

- **Engine gauges as co-pilot:** X-Plane doesn't run your own engine
  while the pilot flying positions your aircraft - starting it on your side
  didn't work for that reason, and the tachometer stayed at idle whatever
  the pilot flying did. Now the pilot flying's engines come over 5 times a
  second: RPM (per engine), EGT, CHT, ITT, oil temperature and pressure,
  fuel flow, manifold pressure, N1/N2, torque and the fuel in the tanks -
  for any aircraft, no profile needed. Taking the controls continues from
  exactly that state. Throttle and mixture also really reach the engine
  now (before, only the levers moved).
- **On the runway, not in it:** near the ground the co-pilot's aircraft
  sits on its own runway even when both sceneries' elevations differ;
  aircraft like the C172, whose reference point is at ground level, no
  longer sink in by over a meter.
- **Fake second pilot (`tools/sc_fake_peer`):** as pilot flying it lines up
  on a runway of any airport (`--airport EDDK [--runway 24]`, or the
  Airport field in its GUI), read from your X-Plane's apt.dat.

## What's new in v0.5.3: Shared Cockpit reworked

Both pilots need this version - the sync changed on both sides.

- **The pilot flying's cockpit is the reference.** Every switch, radio and
  autopilot setting is sent from there; a switch the co-pilot moves goes to
  the pilot flying and is applied there. Before, touching *anything* -
  or a value changing by itself, like an engine starting - made a side
  "take over" its whole category, and both cockpits ended up overwriting
  each other many times a second: the engine wouldn't start (it smoked),
  and the desync warning never went away. The Engine/Avionics/Systems
  buttons are gone; only "take the controls" is left.
- **You see the other pilot fly:** yoke, rudder, toe brakes, throttle,
  mixture and prop levers of the pilot flying move in the co-pilot's
  cockpit. The co-pilot's own joystick and throttle quadrant are switched
  off meanwhile (back on after taking the controls).
- **C172 starting:** key, starter and fuel selector are mirrored as button
  presses (the C172's own Lua scripts drive them), the engine state only
  comes from the pilot flying. Baron and King Air profiles cleaned up the
  same way. Profiles have a new `OUTPUT` flag ("Display" in the editor) for
  simulation results like `ENGN_running`.
- **Right seat** no longer jumps between both seats: the aircraft's eye
  point itself is moved to the right.
- **"Where to?"** uses the time you enter: 1 h one way now suggests about
  an hour door to door (10 min taxi and pattern per leg, was 15, and ideas
  near the full range are preferred) instead of ~40 minutes. The time
  shown is door to door, the airborne time is in the tooltip.

## What's new in v0.5.2

(v0.5.1 had the same changes, but its Windows build failed in a test, so
it was never published.)

- A loading indicator wherever something is fetched (sights on the way of
  each tour leg, auto route, weather briefing, sights, "Where to?").
- Sights are kept on disk for 30 days, so tours show theirs right away,
  even after restarting the companion.
- Airport fields show "ICAO" as their placeholder.

## What's new in v0.5.0: Tours & Logbook

- **Auto route** (Map › Route): enter two airports and the companion plans
  a VFR route over reporting points, VORs, NDBs and airports. It never
  crosses prohibited/restricted areas, goes around controlled airspace if
  you tick "Avoid controlled airspace" (or ducks under a class C shelf -
  every leg gets its own altitude), enters and leaves control zones via
  their reporting points, crosses danger areas only when going around them
  is a long detour (and says so), and keeps 1000 ft above the terrain en
  route (500 ft on the legs out of/into an airport) - the ground comes
  from your own X-Plane scenery. "Radio nav (no GPS)" sticks to VORs,
  NDBs and airports; any helper point in between is named as a VOR
  radial/distance and says which airspace it leads around.
- **Weather briefing** (Map › Route › Weather): METARs and TAFs near the
  route, winds aloft per leg at the leg's altitude (used for the leg times
  too), freezing level, the best runway for the wind at departure and
  destination, a profile of the route against cloud bases and terrain, and
  warnings when the planned altitudes don't fit. Real-world weather from
  aviationweather.gov and Open-Meteo; offline it falls back to the METARs
  X-Plane last downloaded.
- **Sights** (Map › Route › Sights): castles, palaces, lakes, mountains,
  lighthouses, dams, islands... within 8 NM of the route, from Wikidata,
  ranked by how well known they are. "Add as waypoint" puts one into the
  route where it lies - handy visual checkpoints without GPS.
- **Where to?** (Map): three destination ideas for tonight - reachable in
  the time you have at the slower aircraft's speed, VFR now, back before
  sunset on a round trip, long enough runway; airports with custom
  scenery you've installed and ones you've never flown to come first.
  "Plan route" plans it right away.
- **Logbook** page: all recorded flights with who flew along, totals,
  your flying buddies, a map of everything you've flown and the airports
  you've been to, and milestones (first flight together, first night
  landing, first butter landing, records, hours). Both pilots of a flight
  together record it, so both logbooks have it.
- **Tours** page: a journey over several evenings - round trip, one way to
  a destination or exploring in a direction - with stops picked like the
  "Where to?" ideas. Re-roll the legs you don't like, then on the evening
  "Plan this leg" opens the map with the auto route and the briefing.
  Legs tick themselves off from the logbook; each one has a note for the
  travel journal. Share a tour with your buddy as a code to paste.

## What's new in v0.4.8

- New: **Approach Coach** (off by default - switch it on under Setup ›
  Preferences, in X-Plane under Plugins › XPMultiCrew, or bind the command
  `xpmulticrew/approach_coach_toggle` to a key). Callouts in the sim at the
  500 ft gate ("STABLE" / "UNSTABLE ... GO AROUND", plus a 1000 ft gate on
  an ILS) and warnings below 500 ft for sink rate, speed, bank and ILS
  deviation. The rating shows up next to the landing on the Landings page;
  a go-around (also a low pass back up to the circuit) is rated on its own
  and doesn't end up on the next landing. Vref is estimated from the
  aircraft's stall speed (1.3 x Vso, weight-adjusted above 5.7 t).
- The settings that used to be in the "You" panel on the Multiplayer page
  (callsign, labels, time & weather sync, direct P2P, debug logging,
  Approach Coach) are now under Setup › Preferences. The "Sync time &
  weather now" button stays on the Multiplayer page.

## What's new in v0.4.7

- Fixed: with time & weather sync on, the sim of whoever joined the
  session froze for a few seconds again and again. The host's weather
  and time are now taken over once when you join. After that, use the new
  "Sync time & weather now" button (You panel) whenever you want them
  again.
- Fixed: Shared Cockpit never really started for the pilot who joined,
  and showed "The two cockpits use different profiles" even with
  identical profiles. Needs v0.4.7 on the joining side.
- New setting "Debug logging" (off by default). Only when it's on do the
  position and peer lines land in `Log.txt` every few seconds. Otherwise
  the log keeps startup, changes and errors only.
- The companion's menu is grouped, and it can be collapsed to a slim icon
  bar (button at the top) so the map gets more room.

## What's new in v0.4.6

- Aircraft no longer float above (or sink into) the runway when your
  scenery and your co-pilot's put the ground at different heights (add-on
  airport, different mesh). Near the ground, other aircraft are now placed
  on *your* terrain; above 100 m the correction fades out, above 500 m the
  real altitude is used. Needs v0.4.6 on both sides. When it kicks in,
  `Log.txt` says by how much the two sceneries differ.
- New setting "Direct peer-to-peer connection" (You panel, on by
  default). Turned off, everything goes through the server only - for
  connections where the direct link misbehaves.

## What's new in v0.4.5

- Fixed on Windows: the Map page stayed black (the actual cause - v0.4.4's
  change didn't help). A leftover line from v0.4.2 stopped part of the
  companion's page script at startup; WebView2 then also refused to load
  the map. The same bug broke the profile editor's dataref suggestions and
  the Learn panel on all platforms since v0.4.2.
- If a page (Map, Debrief) fails to load, it now says so instead of
  staying blank.

## What's new in v0.4.4

- Fixed on Windows: the Map page stayed black. The map engine's background
  worker couldn't be loaded inside the Windows webview; it's now started
  from the page itself. If the map still doesn't finish loading, the page
  says so after 20 seconds instead of staying blank.

## What's new in v0.4.3

- Fixed on Windows: updating the plugin while X-Plane was running could
  leave the old version behind in `Resources/plugins/` as a hidden
  `.XPMultiCrew.old-…` folder, which X-Plane then kept loading instead of
  the new install. Install/Update now keeps its temporary folders outside
  `plugins/` and clears such leftovers automatically; the Setup page also
  warns about any other copy of the plugin in `plugins/`.
- The update check falls back to the GitHub release page when the GitHub
  API refuses (rate limit), and re-checks every 6 hours.

## What's new in v0.4.2

- The companion remembers its window size and maximized state (and the
  position on Windows/X11 - on Wayland the compositor places windows; in
  KDE a window rule can remember it) and reopens on the page you had open
  last. Both are kept in `config.json`, which is now written atomically.

## What's new in v0.4.1: Airports page

- **Airport information** (new Airports page, or "Details" in the map's
  airport popup): search by ICAO code or name, or pick one of the airports
  near you. Runways with magnetic heading, landing length (displaced
  thresholds), width, surface and PAPI angle; instrument approaches
  (ILS/LOC with ident, frequency, course and glideslope, LPV/RNAV);
  frequencies; the local magnetic variation.
- **Wind per runway:** head/tailwind and crosswind for every runway end,
  from the sim wind when you're within 30 nm, or a wind you type in (e.g.
  from the ATIS) - the runway likely in use is highlighted.
- **Airport diagram:** drawn by the app itself from X-Plane's scenery data -
  paved areas, runways, taxiways with their names, parking positions,
  windsocks, tower, and your own aircraft when you're there. Scroll to zoom,
  drag to move. Add-on sceneries in `Custom Scenery` are used when they
  contain the airport (in your scenery_packs.ini order). Not for real-world
  navigation.
- **Charts:** official charts are licensed and not shown in the app - the
  "Charts" button opens the airport on [ChartFox](https://chartfox.org)
  (free account) in your browser.

## What's new in v0.4.0: Butter-Board and Debrief

- **Landing rating ("Butter-Board", new Landings page):** every landing is
  measured by the plugin - sink rate at the moment the gear touches, peak G
  (0.2 s average, X-Plane's one-frame contact spike filtered out), bounces,
  drift/crab, float distance from 50 ft - and placed on the runway from your
  own apt.dat: distance past the (displaced) threshold and offset from the
  centerline. It's scored 0-100 with every deduction explained, and shown in
  X-Plane right after touchdown ("TOUCHDOWN -118 fpm | 1.16 G | 360 m past
  thr 08 | 2.2 m R of CL | Score 90 - Smooth"). Everyone in the Multiplayer
  session gets everyone's landings: the page ranks the session, keeps your
  own landing log with records, and draws each touchdown on a runway sketch.
- **Flight recorder ("Debrief", new page):** every flight is recorded
  automatically from engine start to engine shutdown - including the other
  pilots of the session. The Debrief page shows it on a map with altitude
  and speed profiles and the events (takeoff, finished checklists, route
  waypoints reached, landings with their score). Hover the profile or drag
  the slider to put every aircraft at that moment, or replay the whole
  flight at 10-120x. The flight in progress can be watched live too.
- Plugin protocol: new LANDINGS status line and SHOW_OVERLAY command,
  SELF_POS gains on-ground/IAS/vertical speed/engine state (see
  `control_listener.h`); landings travel through the session sealed like
  routes (magic FTL1). Older companions ignore all of it.

## What's new in v0.3.4: Shared Cockpit

- **Buttons, not just values:** profiles can now list X-Plane *commands*
  (`COMMAND sim/autopilot/heading`). Pressing one in either cockpit presses
  it in the other too - autopilot modes, G1000 softkeys and FMS keys,
  transponder IDENT: everything that isn't a writable value. The bundled
  C172 profile syncs the GFC 700 autopilot and the main G1000 keys. The
  profile editor has a Value/Button column; "Learn from cockpit" and the
  suggestions find buttons too. Only commands in your own profile are ever
  executed on the co-pilot's behalf, and a held button is released after
  10 s if the release never arrives.
- **Shared checklists** (new Checklists page): per aircraft type, both
  pilots see the same list; items tick themselves once the switch really
  is in position (e.g. Beacon ON), the rest are ticked by hand and synced.
  A C172 set is bundled; edit your own copy in the app.
- **Right seat:** whoever joins as CLIENT gets their view moved to the
  right seat (switchable).
- **Desync check:** both sides compare their synced values every few
  seconds; anything that drifted apart is listed on the Shared Cockpit page
  with a "bring both cockpits back in line" button.
- **"YOU HAVE CONTROL" / "CO-PILOT HAS CONTROL"** is shown in X-Plane after
  a takeover.

## What's new in v0.3.3: VFR chart, airspace warnings, route planning

All read at runtime from your own X-Plane (`Resources/default data`, the
Navigraph data X-Plane ships - for simulator use only), nothing bundled:

- **VFR layers:** VFR reporting points (triangles with their names, e.g.
  NOVEMBER 1), VORs and NDBs with frequency, and airspaces coloured by
  class with their limits (CTR dashed red, C/D blue, prohibited/restricted/
  danger areas red). Click an airport for elevation, runways, frequencies
  and its reporting points.
- **Airspace warnings** on every companion page: which controlled/
  restricted airspace you're in, and the next one on your track within two
  minutes ("Ahead in 0:50: FRANKFURT MAIN CTR, GND-2500 ft").
- **Route planner:** click the map to build a route - airports, reporting
  points, VORs and NDBs snap in, anything else becomes a lat/lon waypoint.
  Magnetic course, distance and time per leg at your TAS (no wind; the
  variation comes from the nearest VOR). **Export to GPS** writes an X-Plane
  `.fms` flight plan to `Output/FMS plans` (G1000, GNS 430/530, FMS).
  **Share with group** shows it on everyone's map in your Multiplayer
  session, where they can take it over as their own.
- **Flying the route:** a banner on every page shows the next waypoint
  with magnetic course, distance and ETA plus what's left to the
  destination; waypoints are ticked off automatically when reached or
  passed (or pick one by hand with ▶).
- **Wind:** leg headings (MH) and ground speeds use X-Plane's current wind
  at your planned cruise altitude.
- **Import .fms** flight plans (e.g. from `Output/FMS plans` or SimBrief),
  **flown tracks** behind every aircraft, and a **measure** tool (two
  clicks: course, distance, time).

## What's new in v0.3.2

- **No more looking up dataref names** in the Shared Cockpit profile editor:
  - **Learn from cockpit:** click it, keep your hands off for a few
    seconds (the plugin notes what changes on its own), then flip the
    switches, turn the knobs and press the buttons you want in sync. Every
    dataref you touched shows up with before/after value, description and a
    suggested category - tick and add. Works for add-on aircraft's own
    datarefs too (the plugin enumerates everything X-Plane has registered).
  - **Suggestions while typing:** "beacon", "mixture", "com1 standby"...
    searches X-Plane's DataRefs.txt by name and description, writable ones
    only, with a suggested category.
- **New profile...** button, optionally starting from a copy of another one.
- Warning in the companion when another plugin (e.g. LiveTraffic) owns
  TCAS, plus automatic takeover when it's released - see below.
- The map page now always fits the window.

## What's new in v0.3.1

- **Map page** in the companion: your aircraft and every Formation peer
  (callsign, altitude, heading) on an [OpenFreeMap](https://openfreemap.org)
  base map, with airports and runways read from your own X-Plane
  installation. Follow-my-aircraft, "show everyone", dark/light style. Needs
  an internet connection for the base map.
- **Stability:** server host names are resolved in the background instead
  of stalling X-Plane; a UDP port another program already uses no longer
  switches Formation off (only LAN-direct needs it, and its port can be
  changed with a `PORT <n>` line in `XPMultiCrew_peers.txt`); disabling
  the plugin cleans up fully; CSL reloads are limited to one per 5s; the
  rendezvous server rate-limits new sessions and caps its log output.

## What's new in v0.3

- **Callsigns:** set yours on the Multiplayer page (empty = your aircraft's
  tail number). Others see it as a label next to your aircraft, on X-Plane's
  map and in their peer list. Labels/map icons can be switched off.
- **Direct or relay:** the peer list shows per aircraft whether its data
  arrives peer-to-peer (`direct`) or through the rendezvous server
  (`relay`), plus packet loss; Shared Cockpit shows the same for the master
  link. Direct P2P actually works now (it never did before, see Phase 2 below).
- **Take the controls (Shared Cockpit):** "Co-pilot is flying · take
  controls" swaps MASTER and CLIENT mid-flight without reconnecting. The
  new pilot flying continues with the old master's speed and rotation
  rates, so the aircraft doesn't stop in the air. While following, the
  client's instruments now see real speed too.
- **Profile editor:** the Profiles page edits which datarefs Shared Cockpit
  syncs per aircraft type, checks each name against X-Plane's
  `DataRefs.txt` (typos, read-only datarefs) and saves your own profile
  next to X-Plane, which wins over the bundled one.
- **More animations:** taxi light, thrust reversers, propeller/engine and
  tire rotation, nose wheel steering, control surfaces (yoke/rudder), slats
  and on-ground state are sent and applied to CSL models. Remote aircraft
  also sit correctly on the ground with any CSL package (the sender reports
  its gear height).
- **Time & weather sync:** in Multiplayer, the session creator shares sim
  time and weather with everyone who has the option on; in Shared Cockpit
  the master's time now syncs along with the weather.

v0.3 builds can't share a session with v0.2.x builds (the server refuses
with "incompatible client version") - everyone needs to update. The
companion's self-updater was broken in every earlier release (a broken
checksum file, and on Linux the restart went nowhere); with the fixed v0.3
release files, "Update & Restart" from v0.2.x should now install the
update, but on Linux you'll have to start the app again yourself that one
time.

## Using it together with LiveTraffic (or other XPMP2 plugins)

XPMultiCrew and LiveTraffic
both use XPMP2 to draw other aircraft, and that works side by side - you
see real-world traffic and your fellow pilots at the same time. But only
**one** plugin can own X-Plane's TCAS/AI planes: whichever gets them
first puts its aircraft on TCAS and X-Plane's own map, the other one's
aircraft are drawn but missing there. The companion shows a warning when
another plugin holds them, and XPMultiCrew takes TCAS over automatically
as soon as that plugin releases it.

To get **both** on TCAS, install the free **XPMP2 Remote Client** plugin
(by LiveTraffic's author) - it collects the aircraft of every XPMP2-based
plugin onto TCAS, and XPMultiCrew recognises it.

## Repo layout

- `plugin/` — the X-Plane plugin (C++17, XPLM SDK), builds on Windows and
  Linux from the same source.
- `netcore/` — network client library. Currently just the Phase 0 UDP spike
  (shared wire struct + socket wrapper); the real transport lands Phase 1/2.
- `tools/udp_position_listener/` — standalone CLI used to verify the Phase 0
  UDP spike without a second X-Plane instance.
- `tools/formation_fake_peer/` — standalone CLI that sends a synthetic
  orbiting aircraft, for testing Formation mode solo (see Phase 1 below).
- `tools/sc_fake_peer/` — standalone CLI that joins or hosts a Shared
  Cockpit session as a fake second pilot, for testing it solo (see Phase 3).
- `tests/` — pure-logic unit tests (no XPLM/network dependency), run via CTest.
- `server/` — rendezvous/relay server (Go, Phase 2 — see below).
- `plugin/include+src/shared_cockpit/` — Shared Cockpit (Phase 3 — see below).
- `companion/` — cross-platform desktop companion app (Go) for session
  management (create/join session, Shared Cockpit setup) — see
  [`companion/README.md`](companion/README.md). Replaced an earlier in-sim
  X-Plane window; the plugin now only has a small local control listener
  (`plugin/include/control/control_listener.h`) that this app talks to.

## Building (Phase 0)

The X-Plane SDK itself is not redistributed here (Laminar Research
license). Download it from
<https://developer.x-plane.com/sdk/plugin-sdk-downloads/>; the zip extracts
into a top-level `SDK/` folder — rename/move that to `third_party/XPSDK` (so
that `third_party/XPSDK/CHeaders/...` exists), or point CMake at wherever
you put it.

```sh
# Linux/macOS
./scripts/build-all.sh [/path/to/extracted/XPSDK]

# Windows
scripts\build-all.bat [C:\path\to\extracted\XPSDK]
```

This builds both the plugin and `udp_position_listener`. The plugin lands
as `lin.xpl` / `win.xpl` / `mac.xpl` under `build/XPMultiCrew/` (on
Windows/MSVC, one config subfolder deeper, e.g.
`build/XPMultiCrew/RelWithDebInfo/win.xpl`). Copy that file into
`<X-Plane>/Resources/plugins/XPMultiCrew/<lin|mac|win>.xpl` to load it.

`tools/udp_position_listener` has no SDK dependency and can also be
configured as its own standalone CMake project if you just want to build
that piece (`cmake -S tools/udp_position_listener -B build-listener`).

### What the Phase 0 plugin proves

- Reads the aircraft's own position dataref
  (`sim/flightmodel/position/{latitude,longitude,elevation}`) every 5
  seconds and writes it to X-Plane's `Log.txt` — proof the SDK/CMake setup
  works on both platforms.
- Sends the same position at 5 Hz as a raw UDP packet to `127.0.0.1:49001` —
  proof the plugin can get a dataref to a second, separate process over a
  real socket, before any internet/NAT-traversal logic (Phase 2) exists.

To see the second part in action: run `udp_position_listener` first, then
load the plugin into a running X-Plane instance on the same machine and
start a flight. The listener prints one line per received packet
(`seq=... lat=... lon=... elev=...m`).

## Phase 1: Formation mode LAN MVP

Adds a richer aircraft-state protocol (position, attitude, gear/flap/
speedbrake, lights, ICAO type — `netcore/include/flytogether/aircraft_state.h`)
and exchanges it with any number of LAN peers over UDP port 49002, tracking
each one's position with dead-reckoning interpolation
(`plugin/include/sync/remote_aircraft.h`) so it stays smooth between
updates, and draws each tracked peer via
[XPMP2](https://github.com/TwinFan/XPMP2) (TCAS-override API + `XPLMInstance`,
`plugin/include/formation/csl_aircraft.h`).

**CSL models:** rather than requiring a manual CSL package download (the
community-standard "Bluebell" package's textures can't legally be
auto-redistributed by us — see the CSL strategy discussion), the plugin
ships and auto-loads a small generic placeholder model
(`plugin/Resources/CSL/Generic`, a hand-built box-shaped aircraft, MIT/CC0
throughout) used for every peer regardless of their real aircraft type.
Zero manual setup required.

**Want real aircraft models instead of the box?** Install a CSL package
yourself and drop it in — no code changes, no rebuild:

1. Get a package, e.g.
   [Bluebell](https://forums.x-plane.org/files/file/37041-bluebell-obj8-csl-packages/)
   or [X-CSL](https://x-csl.ru/) (check each package's own license before
   using it — we can't vet or bundle either for you, see the CSL strategy
   discussion for why).
2. Extract it as its own folder under
   `<X-Plane>/Resources/plugins/XPMultiCrew/Resources/CSL/`, e.g.
   `.../Resources/CSL/Bluebell/` — the folder name doesn't matter, XPMP2
   just needs to find an `xsb_aircraft.txt` in it.
3. Restart X-Plane (CSL packages are only scanned once at plugin startup,
   not on plugin re-enable). `XPMPLoadCSLPackage` searches `Resources/CSL/`
   recursively up to 5 folders deep, so any number of packages can sit
   there side by side with the bundled `Generic` one - existing peers just
   keep using whichever model wins X-Plane's own type/livery matching.

**Extra build dependency:** [XPMP2](https://github.com/TwinFan/XPMP2) (MIT
licensed), vendored the same way as the X-Plane SDK:

```sh
git clone https://github.com/TwinFan/XPMP2.git third_party/XPMP2
```

Then build as before (`scripts/build-all.sh` / `.bat`) — this also builds
`tools/formation_fake_peer`, see below.

**Setup for a LAN test with a friend:**

1. Both of you build and install the plugin (see above), including
   `third_party/XPMP2`.
2. Copy [`XPMultiCrew_peers.example.txt`](XPMultiCrew_peers.example.txt) to
   `XPMultiCrew_peers.txt` in X-Plane's working directory (or set
   `XPMULTICREW_PEERS_FILE` to point at it), and list the other person's LAN
   IP with port 49002.
3. Start X-Plane on both machines. `Log.txt` should show
   `XPMultiCrew: formation sync ready, sender_id=..., 1 peer(s) loaded...`
   on enable, then once packets arrive, `XPMultiCrew[formation]: tracking N
   peer(s), N drawn via CSL` once per second, and the other pilot's aircraft
   should appear (as the generic placeholder shape) in the 3D world, on
   TCAS, and on the map.

**Testing solo, without a second pilot:** build and run
`tools/formation_fake_peer` while the plugin is loaded in a running
X-Plane — it sends a synthetic aircraft slowly orbiting a position you give
it (pass your own aircraft's current lat/lon/elevation as arguments) as
real UDP packets on the same port the plugin listens on. No peer list
entry needed since this only exercises the *receiving* side. You should see
a banked, circling generic-shaped aircraft nearby within a few seconds.

The protocol and the `FormationSync`/`RemoteAircraft` code are not tied to
exactly 2 participants — any number of peers (each identified by a random
per-session `sender_id`, not by which line of the peer list they're on) get
tracked independently, each with its own XPMP2 aircraft created/destroyed
as it appears/goes stale. This is verified by a 3-node local mesh test, not
just asserted.

**Testing without X-Plane:**

```sh
cmake --build build --target remote_aircraft_test
ctest --test-dir build --output-on-failure
```

Runs the dead-reckoning math (linear position extrapolation, heading
wraparound, stale/out-of-order packet handling, extrapolation timeout) as
pure unit tests with no XPLM or network dependency.

## Phase 2: internet play (rendezvous/relay server)

Two people no longer need to be on the same LAN. `server/` (Go, stdlib
only, see [`server/README.md`](server/README.md)) is a small rendezvous
server: clients `create_session` and get back a short code
(e.g. `2K2SYJ`), others `join_session <code>`, and the server tells
everyone in the session everyone else's public `ip:port` (as it observed
it — that's the actual NAT-traversal trick) so clients can try direct UDP
hole-punching. A `relay` message is always fanned out to the rest of the
session too, as an always-on fallback for when hole-punching doesn't work
(e.g. CGNAT) — the plugin currently uses both paths in parallel rather
than detecting which one actually got through, relying on the existing
sequence-number dedup (`sync/remote_aircraft.cpp`) to make that harmless.

**Plugin side** (`plugin/include/formation/rendezvous_client.h` +
`rendezvous_protocol.h` + `base64.h`): speaks the server's JSON-over-UDP
protocol on its own control socket, feeds discovered peer addresses into
`FormationSync::AddPeer()` for direct sends, and decodes relayed packets
back into `AircraftStatePacket`s via `FormationSync::IngestPacket()` — the
exact same dead-reckoning/CSL-drawing pipeline Formation mode already uses
for LAN peers, so nothing downstream needed to change.

**Setup:** run the server somewhere reachable (e.g. your VPS, see
`server/DEPLOY.md`), then run the [companion app](companion/) and use its
"Create Session" (first person, shares the resulting code) / "Join
Session" (everyone else, enters that code) buttons. This always starts
after X-Plane's flight loop (and thus the connection's keepalive) is
already running, unlike an earlier file-based auto-start
(`XPMultiCrew_rendezvous.txt`, evaluated once at plugin-enable time) that
could get caught out by X-Plane's loading screen eating the whole window
before it ever got a chance to keep itself alive - see
`server/session.go`'s `clientTimeout` comment - and has been removed.

`Log.txt` prints the session code and each peer join/leave/error too.

**Verified so far:** the Go server has a full unit + real-socket
integration test suite (`server/`, 12+ tests); the C++ `RendezvousClient`
similarly (`tests/rendezvous_client_test.cpp`, a real client against a
real fake-server socket). **Flown for real** with two separate people over
the internet (one Linux, one Windows, server deployed on a real VPS) —
this surfaced and fixed several real bugs the local/simulated tests
couldn't have caught:

- The plugin's flight loop (where it polls for server replies and sends
  keepalives) doesn't run during X-Plane's loading screen, which the
  server's original 30s client timeout didn't survive — see
  `server/session.go`'s `clientTimeout` comment.
- The person who *created* a session had no visible feedback when someone
  joined (their aircraft would just start appearing, silently) - Formation
  status now includes a live peer count, updated on every join/leave.
- Quitting the plugin (or switching sessions) never told the server -
  remaining peers only found out up to 120s later via the stale-client
  timeout. Fixed with an explicit `leave_session` message sent on
  disconnect - see `server/README.md`.
- No way to tell from the companion app whether X-Plane had actually
  finished loading a flight yet - added a `SIM_READY` status signal
  (`XPLM_MSG_PLANE_LOADED`) the companion app shows a banner for.

**Direct P2P:** up to v0.2.x hole punching could never succeed - direct
packets were sent from/to the sync engines' own fixed ports instead of the
rendezvous socket whose address the server actually hands out, so
everything silently went over the relay. Since v0.3.0 direct traffic runs
over the rendezvous socket itself (tagged datagrams, only accepted from
addresses the server announced, plus a 1s hole-punch keepalive for sides
that don't send anything themselves). `Log.txt` prints
`direct P2P link to ... is up` once it works for a peer; the relay keeps
running in parallel as the fallback. **Not yet flown for real** over two
separate internet connections.

**Auto-reconnect:** the plugin keeps retrying (every 5s) to rejoin your
current session on its own if the connection to the rendezvous server is
lost - a transient network/server blip no longer strands you mid-flight
waiting for someone to notice and re-click Create/Join. Detected via a
`keepalive_ack` the server now sends back for every keepalive
(`RendezvousClient::on_disconnected`, see its comment for why a plain
"haven't heard anything" timeout alone isn't enough while alone in a
quiet session with no peer yet). This only stops once you explicitly hit
**Disconnect** in the companion app - the same button also finally
provides a way to leave a session at all, short of quitting the plugin.
Same behavior for Shared Cockpit, with one difference: losing the
rendezvous heartbeat does *not* interrupt an already-running flight, since
the direct-UDP sync to your co-pilot's already-known address may well
still be working fine even though the backup relay path briefly dropped.

## Phase 3: Shared Cockpit MVP

Two pilots fly the *same* aircraft in separate X-Plane instances. One is
**MASTER** — its position/attitude is authoritative — the other is
**CLIENT**, whose own physics gets overridden
(`sim/operation/override/override_planepath[0]`, see
`shared_cockpit/shared_cockpit_sync.h`) and driven directly from the
master's state, reusing Formation mode's exact dead-reckoning
(`RemoteAircraft`) for smoothness between updates.

**Systems (radios, autopilot, switches):** no per-aircraft mapping file
with custom code — since both pilots fly an identical aircraft, a watched
dataref name resolves to the same thing on both sides
(`shared_cockpit/dataref_sync.h`, types read via `XPLMGetDataRefTypes`).
Either pilot can operate every listed switch, but the pilot flying's
cockpit is the single reference (`shared_cockpit/sync_policy.h`): the
master sends every change (and everything again every 10 s), a switch the
co-pilot moves is sent to the master as a request and applied there.
`OUTPUT` datarefs (simulation results such as `ENGN_running`) only ever
flow master → co-pilot. Buttons (`COMMAND` lines) are pressed in both
cockpits. A newly joined co-pilot asks the master for its complete state.

**Flight controls** (yoke, pedals, toe brakes, throttle/mixture/prop
levers) are a stream from the pilot flying (`controls_sync_protocol.h`,
20 Hz); the co-pilot's own joystick and levers are overridden
(`override_joystick`, `override_throttles`, ...) while it isn't flying, so
two sets of hardware never fight. A profile line naming one of them is
ignored.

**Peer discovery works exactly like Formation's internet play** (same
rendezvous/relay server, `server/`, docs/plan.md section 7) rather than a
manually-typed peer address — this is what lets two people play over the
internet without port forwarding. From the [companion app](companion/):
MASTER picks a server and leaves the session code blank (a new session is
created and the code is shown in the Shared Cockpit status — share it with
your co-pilot), CLIENT enters that server + code. Once the rendezvous
server has introduced both sides, the plugin starts sending
position/dataref updates both directly (peer-to-peer UDP, for lower
latency) and relayed through the server in parallel — the same
"send both, let sequence-number dedup make it harmless" policy Formation
already uses, needed here because Shared Cockpit's client side never sends
anything on its own to open a NAT hole for the master's inbound stream, so
direct UDP alone isn't reliably reachable from the internet.

The `DATAREF` list (which systems to sync — radios, transponder, AP bugs,
trim, flaps, lights, etc.) still has to come from a file, and is picked
per-aircraft automatically: the plugin resolves it in this order (see
`ResolveSharedCockpitConfigPath`) —

1. `$XPMULTICREW_SHARED_COCKPIT_FILE`, if set — explicit override.
2. `XPMultiCrew_shared_cockpit_profiles/<ICAO type>.txt`, next to X-Plane,
   if that file exists for the aircraft you're currently flying — your own
   override/customization, checked first so it always wins if present. Add
   a `<ICAO>.txt` file here for any aircraft, no ROLE/PEER needed in it,
   just `DATAREF` lines.
3. The profile bundled *with the plugin itself*
   (`Resources/plugins/XPMultiCrew/Resources/shared_cockpit_profiles/<ICAO type>.txt`) —
   ships pre-populated (currently
   [`C172.txt`](plugin/Resources/shared_cockpit_profiles/C172.txt), a
   complete, real-`DataRefs.txt`-checked list for the default X-Plane 12
   Cessna 172SP) and is (re)installed automatically every time the plugin
   is installed/updated via the companion app, so only one person ever has
   to figure out a correct `DATAREF` list for a given aircraft and everyone
   benefits — no manual setup needed for aircraft that already have one.
4. `XPMultiCrew_shared_cockpit.txt` (copy from
   [`XPMultiCrew_shared_cockpit.example.txt`](XPMultiCrew_shared_cockpit.example.txt)) —
   flat fallback for aircraft without a profile anywhere above.

None of these files ever set `ROLE` or a peer address — Shared Cockpit
only ever starts through the companion app, which is what makes
rendezvous-based peer discovery (not a manually-typed address) the only
way in. An earlier version also let this flat file auto-start Shared
Cockpit with a manually-typed `ROLE`/`PEER` pair on `XPluginEnable`; that
was removed since it (a) read the current aircraft's ICAO type before
X-Plane had actually loaded it, at `XPluginEnable`-time, so it could
never even resolve to the right per-aircraft profile in the first place,
and (b) the companion app is the only setup path worth maintaining going
forward.

Both of you need to be flying the same aircraft (and have the same profile
file on both machines) — plan's first target: standard Cessna 172, which
now works out of the box thanks to the bundled profile above. Want another
aircraft supported for everyone? Add a `<ICAO>.txt` under
`plugin/Resources/shared_cockpit_profiles/` and open a PR.

**Verified so far:** the wire format (`shared_cockpit/dataref_sync_protocol.h`)
and the Euler→quaternion conversion used to hand physics back cleanly
(`shared_cockpit/quaternion.h`, formula from X-Plane's own
["Moving the Plane"](https://developer.x-plane.com/article/movingtheplane/)
article) are unit tested, as is the rendezvous-based ROLE/session-code
control-listener protocol (`tests/control_listener_test.cpp`), the
per-aircraft profile file resolution (`tests/shared_cockpit_config_test.cpp`),
and the companion app's command formatting (`companion/app_test.go`). All
the datarefs involved (`override_planepath`, `local_x/y/z`, `q`,
`local_vx/vy/vz`, and every dataref in the C172 profile and the example
systems list) were checked against a real X-Plane 12 `DataRefs.txt`, not
guessed. **Not yet verified:** actually
flying with two real X-Plane instances over the internet — this needs your
co-pilot and hasn't happened yet, so treat the position takeover, dataref
mirroring, and the new rendezvous-based peer discovery as
implemented-but-unflown until that first real test.

**Testing solo, without a second pilot:** `tools/sc_fake_peer` (built
with everything else) is a stand-in for the other pilot. It speaks to the
rendezvous server exactly like the plugin, so your X-Plane can't tell the
difference. Start it without arguments and it opens a small GUI in your
browser (served from the program itself on `127.0.0.1:49080`):

- **Fake is co-pilot (join):** host Shared Cockpit in the companion, paste
  its code. Shows your aircraft's position, the yoke/rudder/levers it
  streams and every cockpit value.
- **Fake is pilot flying (host):** give it an airport (and optionally a
  runway) or a position; it prints a code to join in the companion. With an
  airport it lines up on the runway (read from your X-Plane's apt.dat - the
  X-Plane folder comes from the companion's settings); otherwise it flies a
  gentle orbit (or sits on the ground, the elevation being the field
  elevation) with the yoke moving. Sliders for speed, turn, vertical speed,
  throttle, mixture and brakes.

Both modes have a C172 panel built from the bundled C172 profile (switches,
lights, radios, autopilot, flaps, trim), one-click cockpit states (cold &
dark, before start, ready for takeoff), the profile's buttons (held as
long as you hold them, e.g. the key on START) and "Take control". Use the
same server as the companion (default `127.0.0.1:45000` for a local
`server/`).

There's also a console mode for scripting (`sc_fake_peer join <code>` /
`sc_fake_peer host --airport <ICAO> [--runway <name>]` or `--pos <lat>
<lon> <elev_m>`, then `help`); commands can be piped in from a file,
`wait <s>` pauses.

## License

[MIT](LICENSE). [XPMP2](https://github.com/TwinFan/XPMP2) (vendored under
`third_party/XPMP2`, not committed here) is MIT licensed; the X-Plane SDK
(`third_party/XPSDK`, also not committed) is Laminar Research/Sandy
Barbour/Ben Supnik's own BSD-style license, see the copy downloaded
alongside it.
