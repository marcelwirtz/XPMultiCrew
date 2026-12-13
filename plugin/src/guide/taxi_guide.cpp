#include "guide/taxi_guide.h"

#include <algorithm>
#include <cmath>
#include <cstdlib>
#include <limits>
#include <sstream>

namespace flytogether {

namespace {
constexpr double kEarthRadiusM = 6371008.8;
constexpr double kDegToRad = 3.14159265358979323846 / 180.0;
constexpr double kRadToDeg = 180.0 / 3.14159265358979323846;
constexpr double kOffRouteM = 80.0;  // farther = search the whole route again
constexpr double kEndReachedM = 15.0;
constexpr double kEndHoldS = 4.0;    // lights stay this long after the end

bool ParseDouble(const std::string& s, double& out) {
    if (s.empty()) return false;
    char* end = nullptr;
    out = std::strtod(s.c_str(), &end);
    return end && *end == '\0' && std::isfinite(out);
}
} // namespace

void TaxiGuide::ToLocal(double lat, double lon, double& x, double& y) const {
    x = (lon - lon0_) * kDegToRad * cos_lat0_ * kEarthRadiusM;
    y = (lat - lat0_) * kDegToRad * kEarthRadiusM;
}

void TaxiGuide::ToLatLon(double x, double y, double& lat, double& lon) const {
    lat = lat0_ + y / kEarthRadiusM * kRadToDeg;
    lon = lon0_ + x / (kEarthRadiusM * cos_lat0_) * kRadToDeg;
}

void TaxiGuide::Clear() {
    points_.clear();
    lights_.clear();
    stops_.clear();
    length_m_ = 0;
    along_m_ = -1;
    hold_s_ = 0;
    end_s_ = 0;
}

bool TaxiGuide::SetRoute(const std::string& payload) {
    Clear();
    if (payload.empty() || payload.size() > kMaxTaxiPayload) return false;
    struct Raw {
        double lat, lon;
        bool stop;
    };
    std::vector<Raw> raw;
    std::stringstream ss(payload);
    std::string item;
    while (std::getline(ss, item, ';')) {
        std::stringstream is(item);
        std::string a, b, c;
        std::getline(is, a, ',');
        std::getline(is, b, ',');
        std::getline(is, c, ',');
        Raw r{};
        if (!ParseDouble(a, r.lat) || !ParseDouble(b, r.lon) || std::abs(r.lat) > 90 || std::abs(r.lon) > 180) {
            return false;
        }
        if (!c.empty() && c != "S") return false;
        r.stop = c == "S";
        raw.push_back(r);
    }
    if (raw.size() < 2) return false;

    lat0_ = raw[0].lat;
    lon0_ = raw[0].lon;
    cos_lat0_ = std::cos(lat0_ * kDegToRad);
    std::vector<double> stop_alongs;
    for (const auto& r : raw) {
        Point p;
        ToLocal(r.lat, r.lon, p.x, p.y);
        if (!points_.empty()) {
            const Point& q = points_.back();
            const double d = std::hypot(p.x - q.x, p.y - q.y);
            if (d > 5000) { // not one airport
                Clear();
                return false;
            }
            p.along = q.along + d;
        }
        points_.push_back(p);
        if (r.stop) stop_alongs.push_back(p.along);
    }
    length_m_ = points_.back().along;
    if (length_m_ < 1) {
        Clear();
        return false;
    }

    // Heading of the segment containing `along`.
    auto heading_at = [&](double along) {
        for (size_t i = 1; i < points_.size(); i++) {
            if (points_[i].along >= along && points_[i].along > points_[i - 1].along) {
                const double dx = points_[i].x - points_[i - 1].x;
                const double dy = points_[i].y - points_[i - 1].y;
                return std::fmod(std::atan2(dx, dy) * kRadToDeg + 360.0, 360.0);
            }
        }
        return 0.0;
    };
    auto point_at = [&](double along, double& x, double& y) {
        for (size_t i = 1; i < points_.size(); i++) {
            if (points_[i].along >= along) {
                const double seg = points_[i].along - points_[i - 1].along;
                const double f = seg > 0 ? (along - points_[i - 1].along) / seg : 0;
                x = points_[i - 1].x + (points_[i].x - points_[i - 1].x) * f;
                y = points_[i - 1].y + (points_[i].y - points_[i - 1].y) * f;
                return;
            }
        }
        x = points_.back().x;
        y = points_.back().y;
    };

    // Greens every kLightSpacingM, plus one at every corner so turns are
    // drawn sharply.
    std::vector<double> alongs;
    for (double a = 0; a < length_m_; a += kLightSpacingM) alongs.push_back(a);
    for (size_t i = 1; i + 1 < points_.size(); i++) alongs.push_back(points_[i].along);
    alongs.push_back(length_m_);
    std::sort(alongs.begin(), alongs.end());
    double last = -1e9;
    for (double a : alongs) {
        if (a - last < kLightSpacingM * 0.4) continue;
        last = a;
        GuideLight l;
        double x, y;
        point_at(a, x, y);
        ToLatLon(x, y, l.lat, l.lon);
        l.heading_deg = heading_at(std::max(a, 0.01));
        l.along_m = a;
        lights_.push_back(l);
    }

    for (double a : stop_alongs) {
        GuideStop s;
        s.along_m = a;
        double cx, cy;
        point_at(a, cx, cy);
        const double hdg = heading_at(std::max(a, 0.01));
        const double h = hdg * kDegToRad;
        // Across the route: perpendicular to the heading.
        const double px = std::cos(h), py = -std::sin(h);
        for (int k = 0; k < kStopBarLights; k++) {
            const double off = -kStopBarHalfWidthM + 2 * kStopBarHalfWidthM * k / (kStopBarLights - 1);
            GuideLight l;
            ToLatLon(cx + px * off, cy + py * off, l.lat, l.lon);
            l.heading_deg = hdg;
            l.along_m = a;
            s.bar.push_back(l);
        }
        stops_.push_back(s);
    }
    return true;
}

bool TaxiGuide::Project(double x, double y, double from_along, double to_along, double& along, double& dist) const {
    bool found = false;
    dist = std::numeric_limits<double>::infinity();
    for (size_t i = 1; i < points_.size(); i++) {
        const Point& a = points_[i - 1];
        const Point& b = points_[i];
        if (b.along < from_along || a.along > to_along) continue;
        const double dx = b.x - a.x, dy = b.y - a.y;
        const double l2 = dx * dx + dy * dy;
        const double seg = b.along - a.along;
        // Only the part of the segment inside the window.
        const double t_lo = seg > 0 ? std::max(0.0, (from_along - a.along) / seg) : 0.0;
        const double t_hi = seg > 0 ? std::min(1.0, (to_along - a.along) / seg) : 1.0;
        double t = l2 > 0 ? ((x - a.x) * dx + (y - a.y) * dy) / l2 : 0;
        t = std::clamp(t, t_lo, t_hi);
        const double d = std::hypot(x - (a.x + dx * t), y - (a.y + dy * t));
        if (d < dist) {
            dist = d;
            along = a.along + (b.along - a.along) * t;
            found = true;
        }
    }
    return found;
}

GuideView TaxiGuide::Update(double lat, double lon, double groundspeed_kt, double dt_s) {
    GuideView v;
    if (!Active()) return v;
    double x, y;
    ToLocal(lat, lon, x, y);
    double along = 0, d = 0;
    bool ok = false;
    if (along_m_ >= 0) {
        // Near where we were - so a route that passes the same spot twice
        // (or runs close to itself) doesn't make the aircraft jump ahead.
        ok = Project(x, y, along_m_ - 30, along_m_ + 150, along, d) && d < kOffRouteM;
    }
    // The whole route too (a few hundred segments at most): a much better
    // match elsewhere means a reposition or a jump - take that one.
    double g_along = 0, g_d = 0;
    Project(x, y, -1, length_m_ + 1, g_along, g_d);
    if (!ok || g_d + 20 < d) {
        along = g_along;
        d = g_d;
    }
    along_m_ = along;
    v.along_m = along;
    v.off_route_m = d;

    // Next stop bar not yet cleared.
    int next = -1;
    for (size_t i = 0; i < stops_.size(); i++) {
        if (stops_[i].cleared) continue;
        if (along > stops_[i].along_m + 5) {
            stops_[i].cleared = true; // rolled through it
            continue;
        }
        next = static_cast<int>(i);
        break;
    }
    if (next >= 0) {
        GuideStop& s = stops_[next];
        if (s.along_m - along < kStopApproachM && groundspeed_kt < 2.0) {
            hold_s_ += dt_s;
            if (hold_s_ >= kHoldClearS) {
                s.cleared = true;
                hold_s_ = 0;
                next = -1;
                for (size_t i = 0; i < stops_.size(); i++) {
                    if (!stops_[i].cleared) {
                        next = static_cast<int>(i);
                        break;
                    }
                }
            }
        } else {
            hold_s_ = 0;
        }
    }
    v.stop = next;

    double lit_to = along + kLitAheadM;
    if (next >= 0) lit_to = std::min(lit_to, stops_[next].along_m - 1.0);
    const double lit_from = along + 4.0; // the one under the nose goes out
    size_t b = 0;
    while (b < lights_.size() && lights_[b].along_m < lit_from) b++;
    size_t e = b;
    while (e < lights_.size() && lights_[e].along_m <= lit_to) e++;
    v.green_begin = b;
    v.green_end = e;

    if (length_m_ - along < kEndReachedM && d < 40) {
        end_s_ += dt_s;
        if (end_s_ >= kEndHoldS) v.finished = true;
    } else {
        end_s_ = 0;
    }
    return v;
}

} // namespace flytogether
