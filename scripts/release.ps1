# 打发版标签并推送, 触发 CI 构建安装包、发布 Release 与在线更新。
#
#   pwsh scripts/release.ps1 -NotesFile notes.md     # 版本说明写在文件里 (推荐, Markdown 原样保留)
#   pwsh scripts/release.ps1 -Message "- 修复 ..."   # 说明直接写在参数里
#   pwsh scripts/release.ps1                         # 打开 git 编辑器写说明 (以 # 开头的行会被丢掉)
#   pwsh scripts/release.ps1 -NotesFile notes.md -NoPush   # 只在本地打标签
#
# 版本号 = 东八区 年.月.当月第几次发布 (从 0 起, 月不补零), 如 v2026.12.0; 标签说明就是版本说明,
# 会原样出现在 GitHub Release、CZL Connect 下载页和客户端「软件更新」里, 按面向用户的口吻写。
# 发版的是当前 HEAD, 它必须已经推送到 origin/main。
param(
  [string]$NotesFile,
  [string]$Message,
  [switch]$NoPush
)
$ErrorActionPreference = 'Stop'
Set-Location (Resolve-Path (Join-Path $PSScriptRoot '..'))

if ($NotesFile -and $Message) { throw '-NotesFile 和 -Message 只能给一个' }
if ($NotesFile -and -not (Test-Path $NotesFile)) { throw "找不到说明文件: $NotesFile" }

git fetch --quiet --tags origin main
if ($LASTEXITCODE -ne 0) { throw '拉取 origin 失败' }
git merge-base --is-ancestor HEAD origin/main
if ($LASTEXITCODE -ne 0) { throw '当前 HEAD 还不在 origin/main 上, 先推送再发版' }

$now = [TimeZoneInfo]::ConvertTimeBySystemTimeZoneId([DateTime]::UtcNow, 'China Standard Time')
$tags = @(git tag --list 'v*')
if ($now -lt [DateTime]'2026-12-01') {
  # 过渡: 2026-11 已发过四段号 (v2026.11.29.37), 当月的三段号 2026.11.N 会被客户端判成旧版, 11 月内沿用四段; 2026-12 后可删
  $prefix = $now.ToString('yyyy.MM.dd')
  $seq = 0
  foreach ($t in $tags) {
    if ($t -match "^v$([regex]::Escape($prefix))\.(\d+)$") { $seq = [Math]::Max($seq, [int]$Matches[1]) }
  }
  $tag = "v$prefix.$($seq + 1)"
} else {
  # 年.月.序号: 月不补零, 序号为当月第几次发布、从 0 起
  $prefix = $now.ToString('yyyy.M')
  $seq = -1
  foreach ($t in $tags) {
    if ($t -match "^v$([regex]::Escape($prefix))\.(\d+)$") { $seq = [Math]::Max($seq, [int]$Matches[1]) }
  }
  $tag = "v$prefix.$($seq + 1)"
}

# 客户端逐段按数字比较版本, 新号必须大于已有的所有版本号, 否则已安装的客户端收不到更新
$latest = $tags | Where-Object { $_ -match '^v\d+(\.\d+){2,3}$' } | ForEach-Object { [version]$_.Substring(1) } | Sort-Object -Descending | Select-Object -First 1
if ($latest -and [version]$tag.Substring(1) -le $latest) { throw "新版本号 $tag 不大于已有的 v$latest" }

if ($NotesFile) {
  git tag -a $tag --cleanup=whitespace -F $NotesFile
} elseif ($Message) {
  git tag -a $tag --cleanup=whitespace -m $Message
} else {
  git tag -a $tag
}
if ($LASTEXITCODE -ne 0) { throw "打标签 $tag 失败" }

Write-Host "已创建 $tag -> $(git rev-parse --short HEAD)"
git tag -n99 --list $tag

if ($NoPush) {
  Write-Host "没有推送; 确认无误后执行: git push origin $tag"
  return
}
git push origin $tag
if ($LASTEXITCODE -ne 0) { throw "推送 $tag 失败" }
Write-Host "已推送 $tag, CI 开始构建发布"
