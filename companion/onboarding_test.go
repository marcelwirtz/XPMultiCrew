package main

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeXPlane(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "Resources"), 0755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestFindXPlaneInstalls(t *testing.T) {
	home := t.TempDir()
	a := fakeXPlane(t, filepath.Join(home, "Games", "X-Plane 12"))
	b := fakeXPlane(t, filepath.Join(home, "lib2", "steamapps", "common", "X-Plane 12"))
	c := fakeXPlane(t, filepath.Join(home, "X-Plane 12"))
	_ = os.MkdirAll(filepath.Join(home, ".x-plane"), 0755)
	// the same install twice (trailing slash), one that's gone
	_ = os.WriteFile(filepath.Join(home, ".x-plane", "x-plane_install_12.txt"), []byte(a+"/\n"+a+"\n/nowhere/X-Plane 12\n"), 0644)
	steam := filepath.Join(home, ".steam", "steam", "steamapps")
	_ = os.MkdirAll(steam, 0755)
	_ = os.WriteFile(filepath.Join(steam, "libraryfolders.vdf"), []byte(`"libraryfolders" { "0" { "path" "`+filepath.Join(home, "lib2")+`" } }`), 0644)

	got := findXPlaneInstalls(home, "", "linux")
	if len(got) != 3 || got[0] != a || got[1] != b || got[2] != c {
		t.Fatalf("%v", got)
	}
	if n := len(findXPlaneInstalls(t.TempDir(), "", "linux")); n != 0 {
		t.Fatalf("found %d in an empty home", n)
	}
	if l := xplaneInstallLists(`C:\Users\x`, `C:\Users\x\AppData\Local`, "windows"); l[0] != filepath.Join(`C:\Users\x\AppData\Local`, "x-plane_install_12.txt") {
		t.Fatalf("%v", l)
	}
}

func TestOnboardingNeeded(t *testing.T) {
	useTempConfigDir(t)
	app := NewApp()
	if !app.GetOnboardingState().Needed {
		t.Fatal("fresh config: assistant not offered")
	}
	if _, err := app.SetXPlanePath(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if app.GetOnboardingState().Needed {
		t.Fatal("offered although X-Plane is set (an existing user)")
	}
	_ = app.FinishOnboarding()
	if !loadConfig().OnboardingDone {
		t.Fatal("not remembered")
	}
}
