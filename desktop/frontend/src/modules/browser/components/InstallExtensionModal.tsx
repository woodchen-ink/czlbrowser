import { useEffect, useState } from 'react'
import { Button, FormItem, Input, Modal, toast } from '../../../shared/components'
import { installBrowserExtension } from '../api'
import type { BrowserProfile } from '../types'
import { actionError } from '../utils/actionErrors'

interface Props {
  /** 要安装扩展的实例 (须在运行中); null 时关闭 */
  profile: Pick<BrowserProfile, 'profileId' | 'profileName'> | null
  onClose: () => void
}

/**
 * 从 Chrome 应用商店安装扩展。Clearcote 内核商店页的添加按钮不可用,
 * 由后端打开 CRX 地址让浏览器弹出安装确认; 官方 Chrome 打开商店详情页。
 */
export function InstallExtensionModal({ profile, onClose }: Props) {
  const [input, setInput] = useState('')
  const [busy, setBusy] = useState(false)

  // 每次打开清空; 打开期间列表刷新换了 profile 对象也不清
  const open = profile !== null
  useEffect(() => {
    if (open) setInput('')
  }, [open])

  const submit = async () => {
    if (!profile || !input.trim() || busy) return
    setBusy(true)
    try {
      const kind = await installBrowserExtension(profile.profileId, input.trim())
      toast.success(kind === 'clearcote' ? '请在浏览器弹出的窗口里点「添加扩展程序」' : '已打开商店页, 请在浏览器里点「添加至 Chrome」')
      onClose()
    } catch (e) {
      toast.error(actionError(e, '安装失败'))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={profile ? `安装扩展 · ${profile.profileName}` : '安装扩展'}
      width="480px"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            取消
          </Button>
          <Button onClick={submit} loading={busy} disabled={!input.trim()}>
            安装
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <FormItem label="商店链接或扩展 ID" required hint="在 Chrome 应用商店打开扩展详情页, 复制地址栏的链接粘贴到这里">
          <Input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => e.key === 'Enter' && submit()}
            placeholder="https://chromewebstore.google.com/detail/..."
            autoFocus
          />
        </FormItem>
        <p className="text-xs leading-5 text-[var(--color-text-muted)]">
          扩展经实例的代理从 Google 下载, 代理需要能访问 Google。Clearcote 内核装的扩展不会自动更新, 重新安装一次即升级到最新版。
        </p>
      </div>
    </Modal>
  )
}
