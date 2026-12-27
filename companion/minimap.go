package main

import (
	"errors"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Mini map: the companion's own window turns into a small, frameless map in
// a corner of X-Plane's monitor, in front of the sim. Only the window is
// handled here (minimap_linux.go / minimap_windows.go do the native part);
// what it shows is the frontend's body.mini-map (map.js, style.css).

// MiniMapSettings is what Setup → Preferences offers.
type MiniMapSettings struct {
	Corner string `json:"corner"` // "tl", "tr", "bl", "br"
	Size   string `json:"size"`   // "s", "m", "l" or "custom" (dragged)
	Width  int    `json:"width"`  // the custom size, logical pixels
	Height int    `json:"height"`
}

// screenRect is in the window system's own pixels.
type screenRect struct{ X, Y, W, H int }

const (
	miniMinWidth  = 240
	miniMinHeight = 180
	miniMargin    = 12
	// The window manager applies the restored geometry a moment after we
	// ask for it; trackWindow must not save the steps in between.
	miniSettleTime = 3 * time.Second
)

var errMiniMapWindow = errors.New("the app's window wasn't found")

// normalized fills in defaults for missing or invalid values.
func (m MiniMapSettings) normalized() MiniMapSettings {
	switch m.Corner {
	case "tl", "tr", "bl", "br":
	default:
		m.Corner = "tr"
	}
	switch m.Size {
	case "s", "m", "l":
	case "custom":
		if m.Width <= 0 || m.Height <= 0 {
			m.Size = "m"
		}
	default:
		m.Size = "m"
	}
	return m
}

// pixels is the size of the map in logical pixels.
func (m MiniMapSettings) pixels() (width, height int) {
	switch m.Size {
	case "s":
		return 360, 270
	case "l":
		return 640, 480
	case "custom":
		return m.Width, m.Height
	}
	return 480, 360
}

// miniMapRect puts a width x height (logical pixels) window into a corner of
// the area, never smaller than usable and never bigger than the area.
func miniMapRect(area screenRect, scale float64, width, height int, corner string) screenRect {
	px := func(v int) int { return int(float64(v)*scale + 0.5) }
	margin := px(miniMargin)
	r := screenRect{
		W: min(max(px(width), px(miniMinWidth)), area.W-2*margin),
		H: min(max(px(height), px(miniMinHeight)), area.H-2*margin),
	}
	r.X, r.Y = area.X+margin, area.Y+margin
	if corner == "tr" || corner == "br" {
		r.X = area.X + area.W - margin - r.W
	}
	if corner == "bl" || corner == "br" {
		r.Y = area.Y + area.H - margin - r.H
	}
	return r
}

// covers reports whether r fills all of area (X-Plane in fullscreen).
func (r screenRect) covers(area screenRect) bool {
	return r.X <= area.X && r.Y <= area.Y && r.X+r.W >= area.X+area.W && r.Y+r.H >= area.Y+area.H
}

// GetMiniMapSettings returns the saved corner and size.
func (a *App) GetMiniMapSettings() MiniMapSettings {
	if m := loadConfig().MiniMap; m != nil {
		return m.normalized()
	}
	return MiniMapSettings{}.normalized()
}

// SetMiniMapSettings saves corner and size preset, keeping a dragged size
// so that "custom" can be picked again later.
func (a *App) SetMiniMapSettings(corner, size string) (MiniMapSettings, error) {
	m := a.GetMiniMapSettings()
	m.Corner, m.Size = corner, size
	m = m.normalized()
	return m, updateConfig(func(cfg *companionConfig) { cfg.MiniMap = &m })
}

// EnterMiniMap shrinks the window into its corner in front of X-Plane.
func (a *App) EnterMiniMap() (MiniMapSettings, error) {
	a.miniMu.Lock()
	defer a.miniMu.Unlock()
	m := a.GetMiniMapSettings()
	if a.miniActive {
		return m, nil
	}
	area, scale, err := miniWindowArea()
	if err != nil {
		return m, err
	}
	a.miniArea, a.miniScale = area, scale
	w, h := m.pixels()
	wailsruntime.WindowSetMinSize(a.ctx, miniMinWidth, miniMinHeight)
	if err := miniWindowEnter(miniMapRect(area, scale, w, h, m.Corner)); err != nil {
		wailsruntime.WindowSetMinSize(a.ctx, minWindowWidth, minWindowHeight)
		return m, err
	}
	a.miniActive = true
	return m, nil
}

// ResizeMiniMap follows the drag handle; the corner stays put. The size is
// saved once, when the drag ends.
func (a *App) ResizeMiniMap(width, height int, save bool) error {
	a.miniMu.Lock()
	defer a.miniMu.Unlock()
	if !a.miniActive {
		return nil
	}
	m := a.GetMiniMapSettings()
	r := miniMapRect(a.miniArea, a.miniScale, width, height, m.Corner)
	if err := miniWindowMove(r); err != nil || !save {
		return err
	}
	m.Size = "custom"
	m.Width, m.Height = int(float64(r.W)/a.miniScale+0.5), int(float64(r.H)/a.miniScale+0.5)
	return updateConfig(func(cfg *companionConfig) { cfg.MiniMap = &m })
}

// LeaveMiniMap brings the normal window back as it was.
func (a *App) LeaveMiniMap() error {
	a.miniMu.Lock()
	defer a.miniMu.Unlock()
	if !a.miniActive {
		return nil
	}
	if err := miniWindowLeave(); err != nil {
		return err
	}
	wailsruntime.WindowSetMinSize(a.ctx, minWindowWidth, minWindowHeight)
	a.miniActive = false
	a.miniLeftAt = time.Now()
	return nil
}
