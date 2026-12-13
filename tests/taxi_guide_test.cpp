// Pure-logic test for guide/taxi_guide.h: payload parsing, the lights laid
// along a route, which greens are lit as the aircraft taxis, a stop bar
// that clears once the aircraft has stopped at it, and the end of the route.

#include "guide/taxi_guide.h"

#include <cassert>
#include <cmath>
#include <cstdio>
#include <string>

using namespace flytogether;

namespace {

constexpr double kM = 1.0 / 111195.0; // degrees latitude per metre

// Route: 300 m north, stop bar there, then 100 m east.
std::string Route() {
    char buf[256];
    const double lon_per_m = kM / std::cos(50.0 * 3.14159265358979323846 / 180.0);
    std::snprintf(buf, sizeof(buf), "50.000000,8.000000;%.7f,8.000000,S;%.7f,%.7f", 50.0 + 300 * kM, 50.0 + 300 * kM,
                  8.0 + 100 * lon_per_m);
    return buf;
}

void TestParse() {
    TaxiGuide g;
    assert(!g.SetRoute(""));
    assert(!g.SetRoute("50,8"));              // one point
    assert(!g.SetRoute("50,8;x,8"));          // not a number
    assert(!g.SetRoute("50,8;50.001,8,Q"));   // unknown flag
    assert(!g.SetRoute("50,8;51,8"));         // 111 km - not one airport
    assert(!g.Active());
    assert(g.SetRoute(Route()));
    assert(g.Active());
    assert(std::abs(g.LengthM() - 400) < 1);
    assert(g.Stops().size() == 1);
    assert(std::abs(g.Stops()[0].along_m - 300) < 1);
    assert(g.Stops()[0].bar.size() == static_cast<size_t>(kStopBarLights));
    // Lights every 12 m plus the corner and the end.
    assert(g.Lights().size() >= 33 && g.Lights().size() <= 36);
    assert(std::abs(g.Lights().front().heading_deg) < 0.5);
    assert(std::abs(g.Lights().back().heading_deg - 90) < 0.5);
    // The bar runs east-west across the northbound route.
    const auto& bar = g.Stops()[0].bar;
    assert(std::abs(bar.front().lat - bar.back().lat) < 1e-7);
    assert(bar.front().lon < bar.back().lon);
    g.Clear();
    assert(!g.Active());
}

void TestTaxiing() {
    TaxiGuide g;
    assert(g.SetRoute(Route()));
    // At the start: lit up to the stop bar (300 m), not beyond.
    GuideView v = g.Update(50.0, 8.0, 10, 0.1);
    assert(v.stop == 0);
    assert(v.green_end > v.green_begin);
    assert(g.Lights()[v.green_end - 1].along_m < 300);
    assert(g.Lights()[v.green_begin].along_m >= 4);
    // Halfway, still rolling: the ones behind are out.
    v = g.Update(50.0 + 150 * kM, 8.0, 10, 0.1);
    assert(g.Lights()[v.green_begin].along_m > 150);
    assert(std::abs(v.along_m - 150) < 1);
    // At the bar, rolling slowly: still red.
    v = g.Update(50.0 + 285 * kM, 8.0, 5, 0.1);
    assert(v.stop == 0);
    // Stopped for long enough: the bar goes out, the greens continue.
    for (int i = 0; i < 25; i++) v = g.Update(50.0 + 285 * kM, 8.0, 0.5, 0.1);
    assert(v.stop == -1);
    assert(g.Lights()[v.green_end - 1].along_m > 380);
    assert(!v.finished);
}

void TestRollThroughAndFinish() {
    TaxiGuide g;
    assert(g.SetRoute(Route()));
    g.Update(50.0, 8.0, 10, 0.1);
    const double lon_per_m = kM / std::cos(50.0 * 3.14159265358979323846 / 180.0);
    // Ran the bar: cleared anyway, no stop shown any more.
    GuideView v = g.Update(50.0 + 300 * kM, 8.0 + 20 * lon_per_m, 10, 0.1);
    assert(v.stop == -1);
    // At the end: finished after a few seconds.
    bool finished = false;
    for (int i = 0; i < 60 && !finished; i++) {
        finished = g.Update(50.0 + 300 * kM, 8.0 + 95 * lon_per_m, 0, 0.1).finished;
    }
    assert(finished);
}

void TestOffRouteRecovers() {
    TaxiGuide g;
    assert(g.SetRoute(Route()));
    g.Update(50.0, 8.0, 10, 0.1);
    // Far off (a reposition): falls back to the whole route.
    GuideView v = g.Update(50.0 + 200 * kM, 8.0, 10, 0.1);
    assert(std::abs(v.along_m - 200) < 1);
}

} // namespace

int main() {
    TestParse();
    TestTaxiing();
    TestRollThroughAndFinish();
    TestOffRouteRecovers();
    std::puts("taxi_guide_test: all passed");
    return 0;
}
