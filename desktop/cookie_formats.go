package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Cookie 文件格式, 导出与导入共用。
// json: Cookie-Editor / EditThisCookie 的数组格式, 多数指纹浏览器也认; 导入时还接受 Playwright storageState
// ({"cookies": [...]}) 和 CDP 的字段名 (expires)。
// netscape: curl / yt-dlp 用的 cookies.txt, "#HttpOnly_" 开头的行表示 HttpOnly。

const (
	cookieFormatJSON     = "json"
	cookieFormatNetscape = "netscape"
)

// filterCookies 按域名关键字过滤 (不区分大小写的包含匹配, 与 Cookie 卡片的过滤一致), 关键字为空时原样返回。
func filterCookies(cookies []CookieInfo, keyword string) []CookieInfo {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	if keyword == "" {
		return cookies
	}
	out := make([]CookieInfo, 0, len(cookies))
	for _, c := range cookies {
		if strings.Contains(strings.ToLower(c.Domain), keyword) {
			out = append(out, c)
		}
	}
	return out
}

// cookieEditorItem 是 Cookie-Editor 导出 JSON 的一项。
type cookieEditorItem struct {
	Domain         string   `json:"domain"`
	ExpirationDate *float64 `json:"expirationDate,omitempty"`
	HostOnly       bool     `json:"hostOnly"`
	HttpOnly       bool     `json:"httpOnly"`
	Name           string   `json:"name"`
	Path           string   `json:"path"`
	SameSite       string   `json:"sameSite"`
	Secure         bool     `json:"secure"`
	Session        bool     `json:"session"`
	StoreID        *string  `json:"storeId"`
	Value          string   `json:"value"`
}

// encodeCookies 按格式序列化 Cookie, 返回内容与文件扩展名。
func encodeCookies(cookies []CookieInfo, format string) ([]byte, string, error) {
	switch format {
	case cookieFormatJSON:
		items := make([]cookieEditorItem, 0, len(cookies))
		for _, c := range cookies {
			item := cookieEditorItem{
				Domain: c.Domain, HostOnly: !strings.HasPrefix(c.Domain, "."), HttpOnly: c.HttpOnly,
				Name: c.Name, Path: c.Path, SameSite: editorSameSite(c.SameSite), Secure: c.Secure,
				Session: c.Expires <= 0, Value: c.Value,
			}
			if c.Expires > 0 {
				exp := c.Expires
				item.ExpirationDate = &exp
			}
			items = append(items, item)
		}
		data, err := json.MarshalIndent(items, "", "  ")
		return data, ".json", err
	case cookieFormatNetscape:
		var b strings.Builder
		b.WriteString("# Netscape HTTP Cookie File\n# Exported by CZL Browser\n\n")
		for _, c := range cookies {
			domain := c.Domain
			if c.HttpOnly {
				domain = "#HttpOnly_" + domain
			}
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s\t%d\t%s\t%s\n",
				domain, netscapeBool(strings.HasPrefix(c.Domain, ".")), c.Path, netscapeBool(c.Secure),
				max(int64(c.Expires), 0), c.Name, c.Value)
		}
		return []byte(b.String()), ".txt", nil
	}
	return nil, "", fmt.Errorf("不支持的导出格式: %s", format)
}

func netscapeBool(b bool) string {
	if b {
		return "TRUE"
	}
	return "FALSE"
}

// editorSameSite 把 CDP 的 SameSite 取值换成 Cookie-Editor 的写法。
func editorSameSite(v string) string {
	switch strings.ToLower(v) {
	case "none":
		return "no_restriction"
	case "lax":
		return "lax"
	case "strict":
		return "strict"
	}
	return "unspecified"
}

// cookieParam 是写回浏览器的一条 Cookie (CDP Network.CookieParam 的子集)。
// 仅当前域名可用的 Cookie 用 URL 指定, 否则用 "." 开头的 Domain。
type cookieParam struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	URL      string  `json:"url,omitempty"`
	Domain   string  `json:"domain,omitempty"`
	Path     string  `json:"path,omitempty"`
	Secure   bool    `json:"secure,omitempty"`
	HttpOnly bool    `json:"httpOnly,omitempty"`
	SameSite string  `json:"sameSite,omitempty"`
	Expires  float64 `json:"expires,omitempty"`
}

// importedCookie 兼容 Cookie-Editor / EditThisCookie / Playwright / CDP 几种 JSON 写法。
type importedCookie struct {
	Name           string   `json:"name"`
	Value          string   `json:"value"`
	Domain         string   `json:"domain"`
	Path           string   `json:"path"`
	ExpirationDate *float64 `json:"expirationDate"`
	Expires        *float64 `json:"expires"`
	HostOnly       *bool    `json:"hostOnly"`
	HttpOnly       bool     `json:"httpOnly"`
	Secure         bool     `json:"secure"`
	Session        bool     `json:"session"`
	SameSite       string   `json:"sameSite"`
}

var errCookieFileFormat = errors.New("无法识别的 Cookie 文件：支持 JSON (Cookie-Editor / EditThisCookie / Playwright) 与 Netscape cookies.txt")

// decodeCookies 解析 Cookie 文件 (按内容判断格式), 返回可写入的 Cookie 和跳过的条数 (已过期或缺少名称 / 域名)。
func decodeCookies(data []byte, now time.Time) ([]cookieParam, int, error) {
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
	if len(data) == 0 {
		return nil, 0, errCookieFileFormat
	}
	if data[0] == '[' || data[0] == '{' {
		return decodeJSONCookies(data, now)
	}
	return decodeNetscapeCookies(string(data), now)
}

func decodeJSONCookies(data []byte, now time.Time) ([]cookieParam, int, error) {
	var items []importedCookie
	if data[0] == '{' {
		var wrapped struct {
			Cookies []importedCookie `json:"cookies"`
		}
		if err := json.Unmarshal(data, &wrapped); err != nil || wrapped.Cookies == nil {
			return nil, 0, errCookieFileFormat
		}
		items = wrapped.Cookies
	} else if err := json.Unmarshal(data, &items); err != nil {
		return nil, 0, errCookieFileFormat
	}
	var out []cookieParam
	skipped := 0
	for _, it := range items {
		expires := 0.0
		if it.ExpirationDate != nil {
			expires = *it.ExpirationDate
		} else if it.Expires != nil {
			expires = *it.Expires
		}
		if it.Session {
			expires = 0
		}
		hostOnly := !strings.HasPrefix(strings.TrimSpace(it.Domain), ".")
		if it.HostOnly != nil {
			hostOnly = *it.HostOnly
		}
		p, ok := newCookieParam(it.Name, it.Value, it.Domain, it.Path, hostOnly, it.Secure, it.HttpOnly, it.SameSite, expires, now)
		if !ok {
			skipped++
			continue
		}
		out = append(out, p)
	}
	return out, skipped, nil
}

func decodeNetscapeCookies(text string, now time.Time) ([]cookieParam, int, error) {
	var out []cookieParam
	skipped, parsedLines := 0, 0
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		httpOnly := false
		if rest, ok := strings.CutPrefix(line, "#HttpOnly_"); ok {
			line, httpOnly = rest, true
		} else if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) == 6 {
			f = append(f, "") // 值为空时有的工具不写最后一个制表符
		}
		if len(f) != 7 {
			skipped++
			continue
		}
		parsedLines++
		exp, err := strconv.ParseFloat(strings.TrimSpace(f[4]), 64)
		if err != nil {
			skipped++
			continue
		}
		hostOnly := !strings.EqualFold(strings.TrimSpace(f[1]), "TRUE")
		secure := strings.EqualFold(strings.TrimSpace(f[3]), "TRUE")
		p, ok := newCookieParam(f[5], f[6], f[0], f[2], hostOnly, secure, httpOnly, "", exp, now)
		if !ok {
			skipped++
			continue
		}
		out = append(out, p)
	}
	if parsedLines == 0 {
		return nil, 0, errCookieFileFormat
	}
	return out, skipped, nil
}

// newCookieParam 组装一条要写入的 Cookie; 已过期或缺少名称 / 域名时返回 false。expires <= 0 表示会话 Cookie。
func newCookieParam(name, value, domain, path string, hostOnly, secure, httpOnly bool, sameSite string, expires float64, now time.Time) (cookieParam, bool) {
	name = strings.TrimSpace(name)
	host := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(domain)), ".")
	if name == "" || host == "" {
		return cookieParam{}, false
	}
	if expires > 0 && expires < float64(now.Unix()) {
		return cookieParam{}, false
	}
	if path = strings.TrimSpace(path); path == "" {
		path = "/"
	}
	p := cookieParam{Name: name, Value: value, Path: path, Secure: secure, HttpOnly: httpOnly, SameSite: cdpSameSite(sameSite, secure)}
	if expires > 0 {
		p.Expires = expires
	}
	if hostOnly {
		scheme := "http://"
		if secure {
			scheme = "https://"
		}
		p.URL = scheme + host + path
	} else {
		p.Domain = "." + host
	}
	return p, true
}

// cdpSameSite 把各工具的 SameSite 写法换成 CDP 的取值。SameSite=None 必须同时 Secure, 否则浏览器会拒收, 这时不传。
func cdpSameSite(v string, secure bool) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "no_restriction", "none":
		if secure {
			return "None"
		}
	case "lax":
		return "Lax"
	case "strict":
		return "Strict"
	}
	return ""
}

// cookieFileName 是导出文件的默认文件名, 去掉 Windows 文件名里不能用的字符。
func cookieFileName(profileName, ext string, now time.Time) string {
	name := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(profileName))
	name = strings.TrimRight(name, ". ")
	if name == "" {
		name = "instance"
	}
	return fmt.Sprintf("cookies_%s_%s%s", name, now.Format("2006-01-02"), ext)
}
