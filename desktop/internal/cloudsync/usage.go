package cloudsync

import (
	"encoding/json"
	"sort"
	"time"

	"github.com/woodchen-ink/czlbrowser/desktop/internal/space"
)

// StateUsage 是一个实例的登录态在云端占的空间, 来自本机已确认的 states 清单, 不联网。
// 空间总用量来自服务端, 还含删除的实例与旧版本登录态的分片 (blob 引用上报后约 30 天才回收), 所以可能比各实例之和大。
type StateUsage struct {
	ProfileID   string `json:"profileId"`
	ProfileName string `json:"profileName"`
	// Pending 有新的登录态还没上传完, 此时不给大小
	Pending bool `json:"pending"`
	// Size 清单里登录态包的字节数
	Size int64 `json:"size"`
	// SavedAt 最近一次上传的登录态打包时间 (RFC3339), 待上传时为空
	SavedAt string `json:"savedAt"`
	// Device 上传这份登录态的设备名
	Device string `json:"device"`
}

// StateUsage 列出同步空间里每个实例登录态的云端占用: 已上传的按大小倒序, 待上传的排在最后。本机空间返回空。
// 读不出的清单 (更新版本的格式) 不列出。
func (s *Service) StateUsage(key string) ([]StateUsage, error) {
	out := []StateUsage{}
	if !space.IsSynced(key) {
		return out, nil
	}
	rows, err := s.opts.Store.StateUsage(key)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		u := StateUsage{ProfileID: r.ProfileID, ProfileName: r.ProfileName, Pending: r.Pending}
		if !r.Pending {
			var m StateManifest
			if err := json.Unmarshal([]byte(r.Payload), &m); err != nil || m.V != 1 {
				continue
			}
			u.Size, u.Device = m.Size, m.Device
			if !m.SavedAt.IsZero() {
				u.SavedAt = m.SavedAt.UTC().Format(time.RFC3339)
			}
		}
		out = append(out, u)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Pending != b.Pending {
			return !a.Pending
		}
		if a.Size != b.Size {
			return a.Size > b.Size
		}
		return a.ProfileName < b.ProfileName
	})
	return out, nil
}
