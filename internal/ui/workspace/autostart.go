package workspace

import (
	"strings"

	"mewossh/internal/vault"

	"github.com/egoist/mygo"
)

type desktopAutoStartHooks struct {
	enabled    func() bool
	setEnabled func(bool) error
}

// AttachNativeAutoStart binds MyGo's native login-item API (Windows Run key,
// macOS SMAppService / LaunchAgent, Linux XDG autostart) and reconciles the
// saved preference with actual OS state without enabling it on first run.
func (c *Controller) AttachNativeAutoStart() {
	c.autoStartHooks = &desktopAutoStartHooks{
		enabled:    mygo.App.OpenAtLogin,
		setEnabled: mygo.App.SetOpenAtLogin,
	}
	c.SyncLaunchAtLoginState()
}

// SyncLaunchAtLoginState refreshes LaunchAtLogin from the OS when native hooks
// are attached (for example after changes in Task Manager or System Settings).
func (c *Controller) SyncLaunchAtLoginState() {
	if c.autoStartHooks == nil || c.autoStartHooks.enabled == nil {
		return
	}
	actual := c.autoStartHooks.enabled()
	if c.Prefs.LaunchAtLogin == actual {
		return
	}
	c.Prefs.LaunchAtLogin = actual
	c.SavePrefsAsync()
}

// SetLaunchAtLogin updates OS launch-at-login registration when attached,
// persists the setting, and emits toast feedback.
func (c *Controller) SetLaunchAtLogin(enabled bool) {
	if c.autoStartHooks != nil && c.autoStartHooks.setEnabled != nil {
		if err := c.autoStartHooks.setEnabled(enabled); err != nil {
			actual := !enabled
			if c.autoStartHooks.enabled != nil {
				actual = c.autoStartHooks.enabled()
			}
			if c.Prefs.LaunchAtLogin != actual {
				c.Prefs.LaunchAtLogin = actual
				c.SavePrefsAsync()
			}
			c.PushToast(ToastError, formatAutoStartError(err))
			if c.Win != nil && !c.Win.IsDestroyed() {
				c.Win.Invalidate()
			}
			return
		}
		if c.autoStartHooks.enabled != nil {
			if actual := c.autoStartHooks.enabled(); actual != enabled {
				if c.Prefs.LaunchAtLogin != actual {
					c.Prefs.LaunchAtLogin = actual
					c.SavePrefsAsync()
				}
				c.PushToast(ToastError, trUI("设置开机自启失败"))
				if c.Win != nil && !c.Win.IsDestroyed() {
					c.Win.Invalidate()
				}
				return
			}
		}
	}
	if c.Prefs.LaunchAtLogin != enabled {
		c.Prefs.LaunchAtLogin = enabled
		c.SavePrefsAsync()
	}
	if enabled {
		c.PushToast(ToastSuccess, trUI("已开启开机自启"))
	} else {
		c.PushToast(ToastSuccess, trUI("已关闭开机自启"))
	}
	if c.Win != nil && !c.Win.IsDestroyed() {
		c.Win.Invalidate()
	}
}

func formatAutoStartError(err error) string {
	if err == nil {
		return ""
	}
	raw := strings.TrimSpace(vault.SanitizeLogText(err.Error()))
	lower := strings.ToLower(raw)
	switch {
	case strings.Contains(lower, "needs an app bundle"):
		return trUI("开机自启需要在 macOS 应用包 (.app) 中运行")
	case strings.Contains(lower, "login items") || strings.Contains(lower, "system settings"):
		return trUI("请在“系统设置 > 通用 > 登录项”中允许 MewoSSH 开机启动")
	default:
		clean := strings.TrimSpace(strings.TrimPrefix(raw, "mygo:"))
		if clean == "" {
			return trUI("设置开机自启失败")
		}
		return trUI("设置开机自启失败：") + clean
	}
}
