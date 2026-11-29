import { Button, Modal } from '../../../shared/components'
import { formatBytes, spaceLabel, type SpaceInfo } from '../api'
import { stateUsageTitle, useStateUsage } from '../useStateUsage'

const th = 'h-8 whitespace-nowrap border-b border-[var(--color-border-default)] px-3 text-left font-medium'

/** 按实例查看一个同步空间的登录态云端占用, 按大小倒序 (排序在后端)。 */
export function StateUsageModal({ sp, open, onClose }: { sp: SpaceInfo; open: boolean; onClose: () => void }) {
  const { list } = useStateUsage(sp.key, open)
  const total = (list ?? []).reduce((n, u) => n + (u.pending ? 0 : u.size), 0)

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={`「${spaceLabel(sp)}」按实例的云端占用`}
      width="560px"
      footer={<Button onClick={onClose}>关闭</Button>}
    >
      <div className="space-y-2.5">
        <div className="max-h-[50vh] overflow-auto rounded-lg border border-[var(--color-border-default)]">
          <table className="w-full text-[13px]">
            <thead className="sticky top-0 bg-[var(--color-bg-surface)] text-xs text-[var(--color-text-muted)]">
              <tr>
                <th className={th}>实例</th>
                <th className={`${th} w-24 text-right`}>大小</th>
                <th className={`${th} w-40`}>最近上传</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--color-border-muted)]" data-selectable>
              {list === null && (
                <tr>
                  <td colSpan={3} className="px-3 py-6 text-center text-xs text-[var(--color-text-muted)]">
                    正在读取…
                  </td>
                </tr>
              )}
              {list?.length === 0 && (
                <tr>
                  <td colSpan={3} className="px-3 py-6 text-center text-xs text-[var(--color-text-muted)]">
                    还没有上传过登录态。实例关闭后会自动上传。
                  </td>
                </tr>
              )}
              {list?.map((u) => (
                <tr key={u.profileId} title={stateUsageTitle(u)}>
                  <td className="max-w-0 truncate px-3 py-1.5 text-[var(--color-text-primary)]">{u.profileName || u.profileId}</td>
                  <td className="whitespace-nowrap px-3 py-1.5 text-right tabular-nums text-[var(--color-text-secondary)]">
                    {u.pending ? <span className="text-[var(--color-text-muted)]">待上传</span> : formatBytes(u.size)}
                  </td>
                  <td className="truncate px-3 py-1.5 text-xs text-[var(--color-text-muted)]">
                    {u.savedAt ? new Date(u.savedAt).toLocaleString('zh-CN', { dateStyle: 'short', timeStyle: 'short' }) : '-'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="text-xs text-[var(--color-text-muted)]">
          合计 {formatBytes(total)}。删除的实例与旧版本登录态约 30 天后才从空间用量中扣除, 所以空间用量可能高于这里的合计。
        </p>
      </div>
    </Modal>
  )
}
