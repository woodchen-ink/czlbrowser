# 打发版标签并推送, 触发 CI 构建安装包、发布 Release 与在线更新。
#
#   pwsh scripts/release.ps1 -NotesFile notes.md     # 版本说明写在文件里 (推荐, Markdown 原样保留)
#   pwsh scripts/release.ps1 -Message "- 修复 ..."   # 说明直接写在参数里
#   pwsh scripts/release.ps1                         # 打开 git 编辑器写说明 (以 # 开头的行会被丢掉)
#   pwsh scripts/release.ps1 -NotesFile notes.md -NoPush   # 只在本地打标签
#
# 版本号 = 东八区当天日期 + 当天第几次发布, 如 v2026.11.29.1; 标签说明就是版本说明,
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
$date = $now.ToString('yyyy.MM.dd')
$seq = 0
foreach ($t in @(git tag --list "v$date.*")) {
  if ($t -match '^v\d{4}\.\d{2}\.\d{2}\.(\d+)$') { $seq = [Math]::Max($seq, [int]$Matches[1]) }
}
$tag = "v$date.$($seq + 1)"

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
