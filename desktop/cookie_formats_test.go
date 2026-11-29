package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var cookieTestNow = time.Unix(1_800_000_000, 0)

func sampleCookies() []CookieInfo {
	return []CookieInfo{
		{Name: "sid", Value: "a b", Domain: ".example.com", Path: "/", Expires: 1_900_000_000, HttpOnly: true, Secure: true, SameSite: "None"},
		{Name: "pref", Value: "", Domain: "www.example.com", Path: "/app", Expires: -1, SameSite: "Lax"},
		{Name: "other", Value: "1", Domain: ".other.org", Path: "/", Expires: 1_900_000_000},
	}
}

func TestFilterCookies(t *testing.T) {
	if got := filterCookies(sampleCookies(), " EXAMPLE "); len(got) != 2 {
		t.Fatalf("按域名过滤应得 2 条, got %d", len(got))
	}
	if got := filterCookies(sampleCookies(), ""); len(got) != 3 {
		t.Fatalf("空关键字应原样返回, got %d", len(got))
	}
}

// 导出再导入, 两种格式都应保住名称、值、作用域、HttpOnly、Secure、过期时间。
func TestCookieRoundTrip(t *testing.T) {
	for _, format := range []string{cookieFormatJSON, cookieFormatNetscape} {
		data, _, err := encodeCookies(sampleCookies(), format)
		if err != nil {
			t.Fatal(err)
		}
		params, skipped, err := decodeCookies(data, cookieTestNow)
		if err != nil || skipped != 0 || len(params) != 3 {
			t.Fatalf("%s: params=%d skipped=%d err=%v", format, len(params), skipped, err)
		}
		sid, pref := params[0], params[1]
		if sid.Domain != ".example.com" || sid.URL != "" || !sid.HttpOnly || !sid.Secure || sid.Expires != 1_900_000_000 || sid.Value != "a b" {
			t.Errorf("%s: sid 不对: %+v", format, sid)
		}
		if pref.URL != "http://www.example.com/app" || pref.Domain != "" || pref.Expires != 0 || pref.HttpOnly {
			t.Errorf("%s: 仅当前域名的会话 Cookie 不对: %+v", format, pref)
		}
		if format == cookieFormatJSON && (sid.SameSite != "None" || pref.SameSite != "Lax") {
			t.Errorf("JSON 应保留 SameSite: %+v %+v", sid, pref)
		}
	}
}

func TestEncodeCookieEditorJSON(t *testing.T) {
	data, ext, _ := encodeCookies(sampleCookies()[:2], cookieFormatJSON)
	var items []map[string]any
	if ext != ".json" || json.Unmarshal(data, &items) != nil || len(items) != 2 {
		t.Fatalf("JSON 导出不对: %s", data)
	}
	if items[0]["sameSite"] != "no_restriction" || items[0]["hostOnly"] != false || items[0]["expirationDate"] != float64(1_900_000_000) {
		t.Errorf("sid 字段不符合 Cookie-Editor 格式: %v", items[0])
	}
	if items[1]["session"] != true || items[1]["hostOnly"] != true || items[1]["expirationDate"] != nil {
		t.Errorf("会话 Cookie 不应带过期时间: %v", items[1])
	}
}

func TestDecodeCookiesVariants(t *testing.T) {
	playwright := `{"cookies":[{"name":"a","value":"1","domain":"example.com","path":"/","expires":-1,"httpOnly":false,"secure":true,"sameSite":"Strict"}],"origins":[]}`
	params, _, err := decodeCookies([]byte(playwright), cookieTestNow)
	if err != nil || len(params) != 1 || params[0].URL != "https://example.com/" || params[0].SameSite != "Strict" || params[0].Expires != 0 {
		t.Fatalf("Playwright 格式: %+v %v", params, err)
	}

	// 已过期、缺名称的跳过; SameSite=None 但非 Secure 时不传 SameSite
	editor := "\xef\xbb\xbf" + `[{"name":"old","value":"1","domain":".a.com","expirationDate":1000},
		{"name":"","value":"1","domain":".a.com"},
		{"name":"ok","value":"1","domain":".a.com","sameSite":"no_restriction","secure":false}]`
	params, skipped, err := decodeCookies([]byte(editor), cookieTestNow)
	if err != nil || skipped != 2 || len(params) != 1 || params[0].SameSite != "" {
		t.Fatalf("Cookie-Editor 格式: %+v skipped=%d err=%v", params, skipped, err)
	}

	// 值为空且没有结尾制表符的行、注释行、坏行
	netscape := "# Netscape HTTP Cookie File\r\n.a.com\tTRUE\t/\tFALSE\t0\tempty\r\nbad line\r\n"
	params, skipped, err = decodeCookies([]byte(netscape), cookieTestNow)
	if err != nil || skipped != 1 || len(params) != 1 || params[0].Value != "" || params[0].Domain != ".a.com" {
		t.Fatalf("Netscape 格式: %+v skipped=%d err=%v", params, skipped, err)
	}

	for _, bad := range []string{"", "hello world", `{"foo":1}`, "[1,2"} {
		if _, _, err := decodeCookies([]byte(bad), cookieTestNow); err == nil {
			t.Errorf("%q 应报无法识别", bad)
		}
	}
}

func TestCookieFileName(t *testing.T) {
	got := cookieFileName(` a:b/c?. `, ".json", cookieTestNow)
	if strings.ContainsAny(got, `:/?`) || !strings.HasPrefix(got, "cookies_a_b_c_") || !strings.HasSuffix(got, ".json") {
		t.Fatalf("文件名没处理干净: %q", got)
	}
	if got := cookieFileName("", ".txt", cookieTestNow); !strings.HasPrefix(got, "cookies_instance_") {
		t.Fatalf("空名称应有兜底: %q", got)
	}
}
