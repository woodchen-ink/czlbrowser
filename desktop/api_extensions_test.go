package main

import (
	"net/url"
	"testing"

	"github.com/woodchen-ink/czlbrowser/desktop/internal/browser"
)

func TestParseExtensionID(t *testing.T) {
	const id = "ddkjiahejlhfcafbddmgiahcphecmpfh"
	ok := []string{
		id,
		"  DDKJIAHEJLHFCAFBDDMGIAHCPHECMPFH ",
		"https://chromewebstore.google.com/detail/ublock-origin-lite/" + id + "?hl=zh-CN",
		"https://chromewebstore.google.com/detail/" + id,
		"chromewebstore.google.com/detail/ublock-origin-lite/" + id,
		"https://chrome.google.com/webstore/detail/ublock-origin-lite/" + id + "/",
	}
	for _, in := range ok {
		if got, found := parseExtensionID(in); !found || got != id {
			t.Errorf("parseExtensionID(%q) = %q, %v", in, got, found)
		}
	}
	bad := []string{"", "ublock", "https://chromewebstore.google.com/", "zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz", id + "a"}
	for _, in := range bad {
		if got, found := parseExtensionID(in); found {
			t.Errorf("parseExtensionID(%q) 不应识别, got %q", in, got)
		}
	}
}

func TestExtensionInstallURL(t *testing.T) {
	const id = "ddkjiahejlhfcafbddmgiahcphecmpfh"
	if got := extensionInstallURL(browser.CoreKindChrome, id, ""); got != "https://chromewebstore.google.com/detail/"+id {
		t.Fatalf("官方 Chrome 应打开商店详情页: %s", got)
	}
	u, err := url.Parse(extensionInstallURL(browser.CoreKindClearcote, id, "151.0.7922.108"))
	if err != nil || u.Host != "clients2.google.com" || u.Path != "/service/update2/crx" {
		t.Fatalf("Clearcote 应打开 CRX 地址: %v %v", u, err)
	}
	q := u.Query()
	if q.Get("response") != "redirect" || q.Get("prodversion") != "151.0.7922.108" || q.Get("x") != "id="+id+"&installsource=ondemand&uc" {
		t.Fatalf("CRX 地址参数不对: %s", u.RawQuery)
	}
}
