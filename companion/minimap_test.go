package main

import "testing"

func TestMiniMapRect(t *testing.T) {
	second := screenRect{2560, 360, 1920, 1080}
	for corner, want := range map[string]screenRect{
		"tl": {2572, 372, 480, 360},
		"tr": {3988, 372, 480, 360},
		"bl": {2572, 1068, 480, 360},
		"br": {3988, 1068, 480, 360},
	} {
		if got := miniMapRect(second, 1, 480, 360, corner); got != want {
			t.Errorf("%s: %+v, want %+v", corner, got, want)
		}
	}
	if got := miniMapRect(screenRect{0, 0, 3840, 2160}, 1.5, 480, 360, "tr"); got != (screenRect{3102, 18, 720, 540}) {
		t.Errorf("scaled: %+v", got)
	}
	if got := miniMapRect(second, 1, 10, 10, "tl"); got.W != miniMinWidth || got.H != miniMinHeight {
		t.Errorf("too small: %+v", got)
	}
	if got := miniMapRect(second, 1, 9000, 9000, "br"); got != (screenRect{2572, 372, 1896, 1056}) {
		t.Errorf("too big: %+v", got)
	}
}

func TestCovers(t *testing.T) {
	monitor := screenRect{0, 0, 2560, 1440}
	if !monitor.covers(monitor) || (screenRect{0, 0, 1280, 720}).covers(monitor) || (screenRect{}).covers(monitor) {
		t.Fatal("fullscreen not told apart from a window")
	}
}

func TestMiniMapSettings(t *testing.T) {
	useTempConfigDir(t)
	a := NewApp()
	if m := a.GetMiniMapSettings(); m.Corner != "tr" || m.Size != "m" {
		t.Fatalf("defaults: %+v", m)
	}
	if m, err := a.SetMiniMapSettings("bl", "l"); err != nil || a.GetMiniMapSettings() != m || m.Corner != "bl" || m.Size != "l" {
		t.Fatalf("not saved: %+v %v", m, err)
	}
	if m, _ := a.SetMiniMapSettings("nowhere", "custom"); m.Corner != "tr" || m.Size != "m" {
		t.Fatalf("custom without a dragged size falls back: %+v", m)
	}
}
