package workspace

import (
	"context"
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestLaunchAtLoginDefaultOffAndToggle(t *testing.T) {
	dir := t.TempDir()
	c, err := NewController(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Prefs.LaunchAtLogin {
		t.Fatal("LaunchAtLogin must default to false")
	}

	osEnabled := false
	var calls []bool
	c.autoStartHooks = &desktopAutoStartHooks{
		enabled: func() bool { return osEnabled },
		setEnabled: func(v bool) error {
			calls = append(calls, v)
			osEnabled = v
			return nil
		},
	}

	c.openSettingsPage(settingsGeneral)
	tt := ui.NewTesterWith(c.View, 1100, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()

	sw, ok := tt.AccessByRole(ui.RoleSwitch, "开机自启")
	if !ok || sw.Checked || sw.Offscreen {
		t.Fatalf("expected unchecked visible Launch at login switch, got %+v (ok=%v)", sw, ok)
	}

	if err := tt.Click("开机自启"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !c.Prefs.LaunchAtLogin || !osEnabled || len(calls) != 1 || !calls[0] {
		t.Fatalf("enabling launch at login failed: pref=%v os=%v calls=%v", c.Prefs.LaunchAtLogin, osEnabled, calls)
	}
	if sw, ok = tt.AccessByRole(ui.RoleSwitch, "开机自启"); !ok || !sw.Checked {
		t.Fatalf("switch should be checked after enabling: %+v", sw)
	}

	// Verify persistence across restart.
	c.Close()
	reloaded, err := NewController(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.Close()
	if !reloaded.Prefs.LaunchAtLogin {
		t.Fatal("LaunchAtLogin did not persist across reload")
	}

	// External OS change (e.g., disabled in Task Manager / macOS Login Items) reconciles on open.
	osEnabled = false
	reloaded.autoStartHooks = &desktopAutoStartHooks{
		enabled: func() bool { return osEnabled },
		setEnabled: func(v bool) error {
			calls = append(calls, v)
			osEnabled = v
			return nil
		},
	}
	reloaded.openSettingsPage(settingsGeneral)
	if reloaded.Prefs.LaunchAtLogin {
		t.Fatal("LaunchAtLogin should reconcile to false when OS disabled it externally")
	}
}

func TestLaunchAtLoginErrorHandlingAndEnglishSearch(t *testing.T) {
	c, err := NewController(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	osEnabled := false
	failErr := errors.New("mygo: allow MewoSSH to open at login in System Settings > General > Login Items")
	c.autoStartHooks = &desktopAutoStartHooks{
		enabled:    func() bool { return osEnabled },
		setEnabled: func(bool) error { return failErr },
	}

	c.SetLaunchAtLogin(true)
	if c.Prefs.LaunchAtLogin {
		t.Fatal("failed SetLaunchAtLogin must keep preference false")
	}
	if len(c.Toasts) == 0 || c.Toasts[0].Kind != ToastError ||
		c.Toasts[0].Text != "请在“系统设置 > 通用 > 登录项”中允许 MewoSSH 开机启动" {
		t.Fatalf("unexpected error toast: %+v", c.Toasts)
	}

	failErr = errors.New("mygo: starting at login needs an app bundle")
	c.SetLaunchAtLogin(true)
	if c.Toasts[0].Text != "开机自启需要在 macOS 应用包 (.app) 中运行" {
		t.Fatalf("unexpected macOS bundle error toast: %+v", c.Toasts[0])
	}

	// Verify English copy and settings search keywords.
	c.SetLanguage("en")
	defer c.SetLanguage("zh-Hans")
	if !matchSettingsSections(settingsGeneral, "autostart").has(0) ||
		!matchSettingsSections(settingsGeneral, "开机自启").has(0) {
		t.Fatal("settings search did not match launch at login keywords")
	}
	c.openSettingsPage(settingsGeneral)
	tt := ui.NewTesterWith(c.View, 1100, 760, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.Frame()
	if sw, ok := tt.AccessByRole(ui.RoleSwitch, "Launch at login"); !ok || sw.Checked || sw.Offscreen {
		t.Fatalf("expected English Launch at login switch unchecked, got %+v (ok=%v)", sw, ok)
	}
}
