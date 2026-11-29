package main

import (
	"errors"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/woodchen-ink/czlbrowser/desktop/internal/browser"
)

// 从 Chrome 应用商店安装扩展。
// 官方 Chrome 打开商店详情页, 由用户点「添加至 Chrome」。
// Clearcote 基于 ungoogled-chromium, 商店页的添加按钮不可用: 改为打开商店的 CRX 下载地址,
// 内核带 clearcoteCRXSwitch 启动 (buildKernelLaunchPlan), 浏览器会弹出「要添加 xx 吗」确认。
// 这类扩展不会自动更新, 重新安装一次即升级到最新版。

const clearcoteCRXSwitch = "--extension-mime-request-handling"

// extensionIDPattern 是 Chrome 扩展 ID: 32 位 a-p 小写字母。
var extensionIDPattern = regexp.MustCompile(`^[a-p]{32}$`)

// BrowserInstanceInstallExtension 在运行中的实例里打开扩展安装页, 返回内核类型 (chrome / clearcote),
// 界面据此提示用户下一步在浏览器里点什么。input 为商店详情链接或扩展 ID。
func (a *App) BrowserInstanceInstallExtension(profileID, input string) (string, error) {
	id, ok := parseExtensionID(input)
	if !ok {
		return "", errors.New("无法识别扩展：请粘贴 Chrome 应用商店的扩展详情链接，或 32 位扩展 ID")
	}
	exe, port, err := a.runningKernel(profileID)
	if err != nil {
		return "", err
	}
	kind := browser.DetectCoreKind(exe)
	version := ""
	if kind == browser.CoreKindClearcote {
		if version = a.browserMgr.GetChromeVersion(filepath.Dir(exe)); version == "" {
			return "", errors.New("无法读取内核版本号，请到内核管理确认该内核完整后重试")
		}
	}
	target := extensionInstallURL(kind, id, version)
	err = withBrowserCDP(port, func(c *cdpConn) error {
		_, err := c.call("Target.createTarget", map[string]any{"url": target}, "")
		return err
	})
	if err != nil {
		return "", err
	}
	return string(kind), nil
}

// runningKernel 返回运行中实例的 chrome.exe 与调试端口。
// 取实际启动的进程路径, 不重新解析: 实例启动后默认内核可能已被改掉。
func (a *App) runningKernel(profileID string) (string, int, error) {
	m := a.browserMgr
	m.Mutex.Lock()
	defer m.Mutex.Unlock()
	p, ok := m.Profiles[profileID]
	if !ok {
		return "", 0, errProfileNotFound
	}
	if !p.Running || p.DebugPort == 0 {
		return "", 0, errors.New("实例未运行，请先启动实例")
	}
	if cmd := m.BrowserProcesses[profileID]; cmd != nil && cmd.Path != "" {
		return cmd.Path, p.DebugPort, nil
	}
	exe, err := m.ResolveChromeBinary(p)
	return exe, p.DebugPort, err
}

// parseExtensionID 从商店详情链接 (新旧两种商店域名均可, 可不带 https://) 或裸 ID 里取出扩展 ID。
func parseExtensionID(input string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(input))
	if extensionIDPattern.MatchString(s) {
		return s, true
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", false
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := len(segs) - 1; i >= 0; i-- {
		if extensionIDPattern.MatchString(segs[i]) {
			return segs[i], true
		}
	}
	return "", false
}

// extensionInstallURL 返回实例里要打开的安装地址。
// prodversion 决定商店返回哪个兼容版本, 传内核的真实版本号。
func extensionInstallURL(kind browser.CoreKind, id, version string) string {
	if kind != browser.CoreKindClearcote {
		return "https://chromewebstore.google.com/detail/" + id
	}
	q := url.Values{}
	q.Set("response", "redirect")
	q.Set("acceptformat", "crx2,crx3")
	q.Set("prodversion", version)
	q.Set("x", "id="+id+"&installsource=ondemand&uc")
	return "https://clients2.google.com/service/update2/crx?" + q.Encode()
}
