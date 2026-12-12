//go:build windows && (amd64 || arm64)

package windows

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// TestAcrylicFlyoutStyles checks that WS_CAPTION is added only for focusable
// DirectComposition flyouts using the system acrylic backdrop on Windows 11
// 22H2+ (build 22621+), so DWM renders Acrylic rather than the solid fallback.
func TestAcrylicFlyoutStyles(t *testing.T) {
	build := windowsBuild
	t.Cleanup(func() { windowsBuild = build })
	for _, c := range []struct {
		name       string
		build      uint32
		focusable  bool
		noRedirect bool
		vibrancy   string
		wantCap    bool
	}{
		{"win11_acrylic_focusable", 22621, true, true, "acrylic", true},
		{"win11_24h2_acrylic_focusable", 26100, true, true, "acrylic", true},
		{"win11_21h2_no_system_backdrops", 22000, true, true, "acrylic", false},
		{"win10_no_system_backdrops", 19045, true, true, "acrylic", false},
		{"non_focusable", 26100, false, true, "acrylic", false},
		{"redirected_surface", 26100, true, false, "acrylic", false},
		{"other_material", 26100, true, true, "popover", false},
		{"no_material", 26100, true, true, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			windowsBuild = func() uint32 { return c.build }
			w := &window{
				noRedirect: c.noRedirect,
				opts: &platform.WindowOptions{
					Flyout:   &platform.Flyout{Focusable: c.focusable},
					Vibrancy: c.vibrancy,
				},
			}
			style, _ := w.flyoutStyles()
			gotCap := style&wsCaption != 0
			if gotCap != c.wantCap {
				t.Errorf("wsCaption = %v, want %v (style=%#x)", gotCap, c.wantCap, style)
			}
		})
	}
}
