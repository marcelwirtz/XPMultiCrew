#pragma once

#include <cstddef>
#include <string>
#include <vector>

namespace flytogether {

// "Follow the Greens" taxi guidance - the sim-independent part. The
// companion plans a route over the airport's taxi network (companion/
// taxiroute.go) and sends it as TAXI_ROUTE "lat,lon;lat,lon,S;..." (",S" =
// a red stop bar stands at that point: the route enters a runway's
// protected area there). This class lays green centreline lights along the
// route every kLightSpacingM and, fed the aircraft's position, says which
// of them are lit: the stretch ahead of the aircraft up to the next stop
// bar, like real follow-the-greens systems. A stop bar clears once the
// aircraft has stopped in front of it (kHoldClearS) - or rolled through
// it. Passing the route's end finishes the guidance.
// plugin_main.cpp turns this into XPLMInstances of our own light objects.

constexpr double kLightSpacingM = 12.0;
constexpr double kLitAheadM = 320.0;   // how far ahead the greens are lit
constexpr double kStopApproachM = 45.0; // "in front of the bar" for clearing it
constexpr double kHoldClearS = 2.0;     // stopped this long at the bar clears it
constexpr double kStopBarHalfWidthM = 7.5;
constexpr int kStopBarLights = 6;
constexpr size_t kMaxTaxiPayload = 7600;

struct GuideLight {
    double lat = 0;
    double lon = 0;
    double heading_deg = 0; // direction of travel (true)
    double along_m = 0;
};

struct GuideStop {
    double along_m = 0;
    std::vector<GuideLight> bar; // red lights across the route
    bool cleared = false;
};

struct GuideView {
    // Green lights to show: indices [green_begin, green_end) into Lights().
    size_t green_begin = 0;
    size_t green_end = 0;
    int stop = -1;          // index into Stops() whose bar is lit, -1 = none
    bool finished = false;  // the aircraft reached the end - clear the route
    double along_m = 0;
    double off_route_m = 0;
};

class TaxiGuide {
public:
    // Parses a TAXI_ROUTE payload; false (and no route) if it's malformed.
    bool SetRoute(const std::string& payload);
    void Clear();
    bool Active() const { return !points_.empty(); }

    // Call regularly with the aircraft's position and groundspeed.
    GuideView Update(double lat, double lon, double groundspeed_kt, double dt_s);

    const std::vector<GuideLight>& Lights() const { return lights_; }
    const std::vector<GuideStop>& Stops() const { return stops_; }
    double LengthM() const { return length_m_; }

private:
    struct Point {
        double x = 0, y = 0; // metres east/north of points_[0]
        double along = 0;
    };
    void ToLocal(double lat, double lon, double& x, double& y) const;
    void ToLatLon(double x, double y, double& lat, double& lon) const;
    // Closest point on the route, searching segments that overlap
    // [from_along, to_along]; returns false if none.
    bool Project(double x, double y, double from_along, double to_along, double& along, double& dist) const;

    double lat0_ = 0, lon0_ = 0, cos_lat0_ = 1;
    std::vector<Point> points_;
    std::vector<GuideLight> lights_;
    std::vector<GuideStop> stops_;
    double length_m_ = 0;
    double along_m_ = -1; // last known position along the route, -1 = not yet
    double hold_s_ = 0;
    double end_s_ = 0;
};

} // namespace flytogether
