#pragma once

#include <algorithm>
#include <cstdint>

namespace flytogether {

// How much of each X-Plane frame the plugin itself takes: every flight loop
// callback adds its own run time to the frame (X-Plane cycle) it ran in;
// Take() returns the average and the worst frame since the last call.
// Pure bookkeeping - the plugin measures, the companion shows the numbers.
class PerfMeter {
public:
    struct Window {
        double avg_us = 0; // per frame the plugin ran in
        double max_us = 0; // the slowest such frame
        int frames = 0;
    };

    void Add(int64_t cycle, double us) {
        if (cycle != cur_cycle_) {
            CloseFrame();
            cur_cycle_ = cycle;
        }
        cur_us_ += us;
        open_ = true;
    }

    Window Take() {
        CloseFrame();
        Window w;
        w.frames = frames_;
        w.avg_us = frames_ ? total_us_ / frames_ : 0;
        w.max_us = max_us_;
        frames_ = 0;
        total_us_ = 0;
        max_us_ = 0;
        cur_cycle_ = -1;
        return w;
    }

private:
    void CloseFrame() {
        if (!open_) return;
        frames_++;
        total_us_ += cur_us_;
        max_us_ = std::max(max_us_, cur_us_);
        cur_us_ = 0;
        open_ = false;
    }

    int64_t cur_cycle_ = -1;
    double cur_us_ = 0;
    bool open_ = false;
    int frames_ = 0;
    double total_us_ = 0;
    double max_us_ = 0;
};

} // namespace flytogether
