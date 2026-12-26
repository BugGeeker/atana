param(
    [string]$Output = (Join-Path (Split-Path -Parent $PSScriptRoot) 'release')
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$frontend = Join-Path $root 'frontend'
$backend = Join-Path $root 'backend'

Write-Host '[1/3] 构建前端...'
Push-Location $frontend
try {
    if (Test-Path 'package-lock.json') { npm ci } else { npm install }
    if ($LASTEXITCODE -ne 0) { throw '前端依赖安装失败' }
    npm run build
    if ($LASTEXITCODE -ne 0) { throw '前端构建失败' }
} finally {
    Pop-Location
}

Write-Host '[2/3] 编译后端...'
New-Item -ItemType Directory -Force -Path $Output | Out-Null
Push-Location $backend
try {
    $env:CGO_ENABLED = '0'
    go build -trimpath -ldflags '-s -w' -o (Join-Path $Output 'atana.exe') .
    if ($LASTEXITCODE -ne 0) { throw '后端编译失败' }
} finally {
    Pop-Location
}

Write-Host '[3/3] 整理发布目录...'
$dist = Join-Path $Output 'dist'
if (Test-Path $dist) { Remove-Item -Recurse -Force $dist }
Copy-Item -Recurse (Join-Path $frontend 'dist') $dist
New-Item -ItemType Directory -Force -Path (Join-Path $Output 'data\media'), (Join-Path $Output 'scrapers') | Out-Null

Write-Host "构建完成：$Output"
Write-Host "运行 scripts\run-windows.ps1 即可启动服务（默认 http://127.0.0.1:8888）。"
