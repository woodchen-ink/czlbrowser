import { useCallback, useEffect, useState } from 'react'
import { useCloudStore } from '../../store/cloudStore'
import { cloudApi, LOCAL_SPACE, type StateUsage } from './api'

/**
 * 同步空间里每个实例登录态的云端占用 (后端读本机已确认的清单, 不联网), 已按大小倒序。
 * 本机空间返回 null。空间切换、拉到修改 (changeTick)、这个空间同步完成或待上传数变化时重新读。
 */
export function useStateUsage(key: string | undefined, enabled = true) {
  const synced = !!key && key !== LOCAL_SPACE && enabled
  const changeTick = useCloudStore((s) => s.changeTick)
  const sp = useCloudStore((s) => s.sync?.spaces?.find((x) => x.key === key))
  const [list, setList] = useState<StateUsage[] | null>(null)

  const reload = useCallback(() => {
    if (!synced || !key) return setList(null)
    cloudApi.stateUsage(key).then(
      (l) => setList(l || []),
      () => setList([]),
    )
  }, [synced, key])

  useEffect(reload, [reload, changeTick, sp?.syncedAt, sp?.pending])

  return { list: synced ? list : null, reload }
}

/** 悬停说明: 最近上传时间与设备。 */
export function stateUsageTitle(u: StateUsage): string {
  if (u.pending) return '登录态有更新, 等待上传'
  const parts = [u.savedAt && `最近上传 ${new Date(u.savedAt).toLocaleString('zh-CN')}`, u.device && `来自 ${u.device}`]
  return parts.filter(Boolean).join('\n')
}
