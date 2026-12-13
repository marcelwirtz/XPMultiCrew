// Rough takeoff and landing distances for the Airports page's runway check
// - "does this runway fit?", not a POH replacement. Inputs from the sim
// (ACF_PERF: stall speed in landing configuration, weight, max weight,
// outside air temperature) and the runway (elevation, wind, surface).
//
// Takeoff: lift-off at 1.2 Vso, ground roll v²/2a with an acceleration
// that drops with air density (less power, and more true airspeed needed),
// then the climb to 50 ft as a fixed factor. Landing: 50 ft over the
// threshold on a 3° path, touchdown at 1.15 Vso, moderate braking.
// Calibrated on the Cessna 172 POH (takeoff 293 m roll / 497 m over 50 ft,
// landing 175 m roll / 407 m over 50 ft, sea level ISA, max weight);
// airliners come out on the safe side. Wind is counted like the POH does:
// half the headwind, one and a half times the tailwind.

const kKtToMs = 0.514444;

// Air density ratio σ for a field elevation (ft) and temperature (°C).
export function densityRatio(elevFt, oatC) {
  const delta = Math.pow(1 - 6.8756e-6 * elevFt, 5.2559);
  const theta = (oatC + 273.15) / 288.15;
  return delta / theta;
}

export function isaTempC(elevFt) {
  return 15 - (1.98 * elevFt) / 1000;
}

function effectiveWindKt(headKt) {
  return headKt >= 0 ? headKt * 0.5 : headKt * 1.5;
}

const kSoftSurfaces = ['Grass', 'Dirt', 'Gravel', 'Dry lakebed', 'Snow/ice'];

// Distances in metres for one runway direction, or null without usable
// aircraft data. perf = { vsoKt, weightKg, maxWeightKg }.
export function runwayDistances(perf, { elevFt, oatC, headKt, surface }) {
  if (!perf || !(perf.vsoKt > 20 && perf.vsoKt < 200)) return null;
  const ratio = perf.maxWeightKg > 0 && perf.weightKg > 0 ? Math.min(1, Math.max(0.5, perf.weightKg / perf.maxWeightKg)) : 1;
  const vs = perf.vsoKt * Math.sqrt(ratio);
  const sigma = densityRatio(elevFt, oatC);
  const wind = effectiveWindKt(headKt || 0);
  const soft = kSoftSurfaces.includes(surface);

  const vlofTas = (1.2 * vs) / Math.sqrt(sigma);
  const gsTo = Math.max(5, vlofTas - wind) * kKtToMs;
  const accel = 1.5 * sigma;
  const toRoll = ((gsTo * gsTo) / (2 * accel)) * (soft ? 1.2 : 1);
  const toTotal = toRoll * 1.7;

  const vtdTas = (1.15 * vs) / Math.sqrt(sigma);
  const gsLdg = Math.max(5, vtdTas - wind) * kKtToMs;
  const ldgRoll = ((gsLdg * gsLdg) / (2 * 2.3)) * (soft ? 1.15 : 1);
  const ldgTotal = ldgRoll + 232; // 50 ft on 3°, a bit of flare float

  return {
    takeoffRollM: Math.round(toRoll),
    takeoffM: Math.round(toTotal),
    landingRollM: Math.round(ldgRoll),
    landingM: Math.round(ldgTotal),
  };
}

// ok / tight / no for needed vs available metres.
export function fitClass(needM, availM) {
  if (!availM) return 'no';
  const r = needM / availM;
  if (r <= 0.7) return 'ok';
  if (r <= 1) return 'tight';
  return 'no';
}
