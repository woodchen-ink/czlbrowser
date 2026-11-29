package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/woodchen-ink/czlbrowser/desktop/internal/errcode"
)

// CookieInfo 是实例里的一条 Cookie (实例详情页「Cookie」)。
type CookieInfo struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	Domain   string  `json:"domain"`
	Path     string  `json:"path"`
	Expires  float64 `json:"expires"`
	HttpOnly bool    `json:"httpOnly"`
	Secure   bool    `json:"secure"`
	SameSite string  `json:"sameSite"`
}

// runningDebugPort 返回运行中实例的调试端口。
func (a *App) runningDebugPort(profileID string) (int, error) {
	a.browserMgr.Mutex.Lock()
	defer a.browserMgr.Mutex.Unlock()
	p, ok := a.browserMgr.Profiles[profileID]
	if !ok {
		return 0, fmt.Errorf("profile not found: %s", profileID)
	}
	if !p.Running || p.DebugPort == 0 {
		return 0, errors.New("实例未运行或调试端口不可用")
	}
	return p.DebugPort, nil
}

// BrowserGetCookies 读取运行中实例的全部 Cookie。
func (a *App) BrowserGetCookies(profileID string) ([]CookieInfo, error) {
	port, err := a.runningDebugPort(profileID)
	if err != nil {
		return nil, err
	}
	cookies := []CookieInfo{}
	err = withBrowserCDP(port, func(c *cdpConn) error {
		res, err := c.call("Storage.getCookies", nil, "")
		if err != nil {
			return err
		}
		raw, _ := json.Marshal(res["cookies"])
		return json.Unmarshal(raw, &cookies)
	})
	return cookies, err
}

// BrowserClearCookies 清空运行中实例的全部 Cookie。
func (a *App) BrowserClearCookies(profileID string) error {
	port, err := a.runningDebugPort(profileID)
	if err != nil {
		return err
	}
	return withBrowserCDP(port, func(c *cdpConn) error {
		_, err := c.call("Storage.clearCookies", nil, "")
		return err
	})
}

// BrowserExportCookies 把运行中实例的 Cookie 存成文件 (弹出另存为对话框), 返回写入条数, 用户取消返回 0。
// format 为 json / netscape; domain 非空时只导出域名包含该关键字的, 与 Cookie 卡片的过滤一致。
func (a *App) BrowserExportCookies(profileID, format, domain string) (int, error) {
	cookies, err := a.BrowserGetCookies(profileID)
	if err != nil {
		return 0, err
	}
	if cookies = filterCookies(cookies, domain); len(cookies) == 0 {
		return 0, errors.New("没有可导出的 Cookie")
	}
	data, ext, err := encodeCookies(cookies, format)
	if err != nil {
		return 0, err
	}
	filter := runtime.FileFilter{DisplayName: "JSON 文件 (*.json)", Pattern: "*.json"}
	if ext == ".txt" {
		filter = runtime.FileFilter{DisplayName: "文本文件 (*.txt)", Pattern: "*.txt"}
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出 Cookie",
		DefaultFilename: cookieFileName(a.profileName(profileID), ext, time.Now()),
		Filters:         []runtime.FileFilter{filter},
	})
	if err != nil {
		return 0, errcode.ErrFileWrite.Wrap(err)
	}
	if path == "" {
		return 0, nil
	}
	// Cookie 等同登录凭证, 只给当前用户读写
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return 0, errcode.ErrFileWrite.Wrap(err)
	}
	return len(cookies), nil
}

// CookieImportResult 是一次 Cookie 导入的结果。
type CookieImportResult struct {
	Imported int `json:"imported"`
	// Skipped 是已过期、缺字段或被浏览器拒收的条数
	Skipped int `json:"skipped"`
}

// maxCookieFileSize 是导入文件的大小上限, 正常的 Cookie 文件远小于此。
const maxCookieFileSize = 16 << 20

// BrowserImportCookies 选择 Cookie 文件 (JSON / Netscape cookies.txt) 写入运行中的实例, 同名 Cookie 被覆盖。
// 用户取消返回 nil。
func (a *App) BrowserImportCookies(profileID string) (*CookieImportResult, error) {
	port, err := a.runningDebugPort(profileID)
	if err != nil {
		return nil, err
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "导入 Cookie",
		Filters: []runtime.FileFilter{
			{DisplayName: "Cookie 文件 (*.json;*.txt)", Pattern: "*.json;*.txt"},
			{DisplayName: "所有文件 (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return nil, err
	}
	if info, err := os.Stat(path); err != nil {
		return nil, err
	} else if info.Size() > maxCookieFileSize {
		return nil, errors.New("文件过大，不像是 Cookie 文件")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	params, skipped, err := decodeCookies(data, time.Now())
	if err != nil {
		return nil, err
	}
	if len(params) == 0 {
		return nil, fmt.Errorf("文件里没有可导入的 Cookie（%d 条已过期或缺少字段）", skipped)
	}
	imported, rejected, err := setCookies(port, params)
	if err != nil {
		return nil, err
	}
	return &CookieImportResult{Imported: imported, Skipped: skipped + rejected}, nil
}

// setCookies 写入 Cookie。整批写入时一条不合法会导致整批失败, 这时逐条重试并跳过被拒收的。
func setCookies(port int, params []cookieParam) (imported, rejected int, err error) {
	err = withBrowserCDP(port, func(c *cdpConn) error {
		if _, err := c.call("Storage.setCookies", map[string]any{"cookies": params}, ""); err == nil {
			imported = len(params)
			return nil
		}
		for _, p := range params {
			if _, err := c.call("Storage.setCookies", map[string]any{"cookies": []cookieParam{p}}, ""); err != nil {
				rejected++
			} else {
				imported++
			}
		}
		return nil
	})
	return imported, rejected, err
}

// profileName 返回实例名称, 找不到时为空。
func (a *App) profileName(profileID string) string {
	a.browserMgr.Mutex.Lock()
	defer a.browserMgr.Mutex.Unlock()
	if p, ok := a.browserMgr.Profiles[profileID]; ok {
		return p.ProfileName
	}
	return ""
}
