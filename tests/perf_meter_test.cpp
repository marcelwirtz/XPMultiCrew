#include "flytogether/perf_meter.h"

#include <cassert>
#include <cmath>
#include <cstdio>

using flytogether::PerfMeter;

int main() {
    PerfMeter m;
    // frame 1: two callbacks, frame 2: one, frame 3: three
    m.Add(1, 100);
    m.Add(1, 50);
    m.Add(2, 30);
    m.Add(3, 10);
    m.Add(3, 400);
    m.Add(3, 10);
    auto w = m.Take();
    assert(w.frames == 3);
    assert(std::fabs(w.avg_us - (150 + 30 + 420) / 3.0) < 1e-9);
    assert(w.max_us == 420);

    // empty window after a take
    w = m.Take();
    assert(w.frames == 0 && w.avg_us == 0 && w.max_us == 0);

    // the same cycle number again after a take starts a fresh frame
    m.Add(3, 5);
    w = m.Take();
    assert(w.frames == 1 && w.avg_us == 5);

    std::puts("perf_meter_test: OK");
    return 0;
}
