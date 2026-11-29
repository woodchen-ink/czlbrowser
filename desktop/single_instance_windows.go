//go:build windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

var procAllowSetForegroundWindow = windows.NewLazySystemDLL("user32.dll").NewProc("AllowSetForegroundWindow")

// foregroundMutex 在进程存活期间一直持有, 让后启动的进程能判断自己是不是第二个。
var foregroundMutex windows.Handle

// singleInstanceID 按数据目录生成单实例锁标识: 同一份数据只允许一个进程,
// 开发版与安装版的数据目录不同, 可以同时运行。
func singleInstanceID(dataDir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dataDir))))
	return "czl-browser-" + hex.EncodeToString(sum[:8])
}

// yieldForegroundIfRunning 已有进程使用同一份数据时, 把本进程的前台权限让出去,
// 否则已有进程从托盘唤起的窗口会被 Windows 前台锁挡在其它窗口后面。
// 之后 wails.Run 的单实例锁会把启动参数转交给已有进程并退出本进程。
func yieldForegroundIfRunning(id string) {
	name, err := windows.UTF16PtrFromString(`Local\` + id + "-fg")
	if err != nil {
		return
	}
	h, err := windows.CreateMutex(nil, false, name)
	if err == windows.ERROR_ALREADY_EXISTS {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
		const asfwAny = uintptr(^uint32(0)) // ASFW_ANY = (DWORD)-1
		_, _, _ = procAllowSetForegroundWindow.Call(asfwAny)
		return
	}
	if err == nil {
		foregroundMutex = h
	}
}
