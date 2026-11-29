import { toast } from '../../../shared/components'
import { importBrowserCookies } from '../api'
import { actionError } from './actionErrors'

/** 选择文件给运行中的实例导入 Cookie 并提示结果; 导入了内容返回 true, 取消或失败返回 false。 */
export async function importCookiesWithToast(profileId: string): Promise<boolean> {
  try {
    const r = await importBrowserCookies(profileId)
    if (!r) return false
    toast.success(`已导入 ${r.imported} 条 Cookie${r.skipped ? `, 跳过 ${r.skipped} 条 (已过期或无效)` : ''}`)
    return true
  } catch (e) {
    toast.error(actionError(e, '导入失败'))
    return false
  }
}
