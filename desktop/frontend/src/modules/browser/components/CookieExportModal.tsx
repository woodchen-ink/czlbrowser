import { useEffect, useState } from 'react'
import { Button, FormItem, Input, Modal, Segmented, toast } from '../../../shared/components'
import { exportBrowserCookies } from '../api'
import type { BrowserProfile, CookieFormat } from '../types'
import { actionError } from '../utils/actionErrors'

interface Props {
  /** 要导出的实例 (须在运行中); null 时关闭 */
  profile: Pick<BrowserProfile, 'profileId' | 'profileName'> | null
  /** 打开时预填的域名过滤 (Cookie 卡片当前的过滤) */
  domain?: string
  onClose: () => void
}

const FORMATS: { value: CookieFormat; label: string; hint: string }[] = [
  { value: 'json', label: 'JSON', hint: 'Cookie-Editor、EditThisCookie 等扩展和多数指纹浏览器可直接导入, 保留 HttpOnly / SameSite' },
  { value: 'netscape', label: 'cookies.txt', hint: 'Netscape 格式, curl、yt-dlp 等命令行工具使用' },
]

/** 导出 Cookie: 选格式与域名过滤, 由后端弹出另存为对话框写文件。 */
export function CookieExportModal({ profile, domain = '', onClose }: Props) {
  const [format, setFormat] = useState<CookieFormat>('json')
  const [filter, setFilter] = useState('')
  const [busy, setBusy] = useState(false)

  // 每次打开带上当前过滤; 打开期间列表刷新换了 profile 对象不重置
  const open = profile !== null
  useEffect(() => {
    if (open) setFilter(domain)
  }, [open, domain])

  const submit = async () => {
    if (!profile || busy) return
    setBusy(true)
    try {
      const n = await exportBrowserCookies(profile.profileId, format, filter.trim())
      if (n > 0) {
        toast.success(`已导出 ${n} 条 Cookie`)
        onClose()
      }
    } catch (e) {
      toast.error(actionError(e, '导出失败'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={profile ? `导出 Cookie · ${profile.profileName}` : '导出 Cookie'}
      width="460px"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            取消
          </Button>
          <Button onClick={submit} loading={busy}>
            导出
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <FormItem label="格式" hint={FORMATS.find((f) => f.value === format)?.hint}>
          <Segmented size="sm" value={format} onChange={setFormat} options={FORMATS} />
        </FormItem>
        <FormItem label="只导出这些域名" hint="填域名关键字, 如 google.com; 留空导出全部">
          <Input value={filter} onChange={(e) => setFilter(e.target.value)} onKeyDown={(e) => e.key === 'Enter' && submit()} placeholder="全部域名" />
        </FormItem>
        <p className="text-xs leading-5 text-[var(--color-text-muted)]">Cookie 文件等同于登录凭证, 拿到它就能登录对应网站, 不要发给不信任的人。</p>
      </div>
    </Modal>
  )
}
