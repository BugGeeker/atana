param(
    [int]$Port = 8888,
    [string]$AppDir = ''
)

$ErrorActionPreference = 'Stop'
if (-not $AppDir) {
    $release = Join-Path (Split-Path -Parent $PSScriptRoot) 'release'
    if (Test-Path (Join-Path $release 'atana.exe')) {
        $AppDir = $release
    } else {
        $AppDir = Split-Path -Parent $PSScriptRoot
    }
}
$exe = Join-Path $AppDir 'atana.exe'
if (-not (Test-Path $exe)) {
    throw "未找到 $exe，请先运行 scripts\build-windows.ps1"
}

$dataDir = Join-Path $AppDir 'data'
$env:ATANA_ADDR = ":$Port"
$env:ATANA_DATA_DIR = $dataDir
$env:ATANA_STATIC_DIR = Join-Path $AppDir 'dist'
$env:ATANA_SCRAPERS_DIR = Join-Path $AppDir 'scrapers'
if (-not (Test-Path $dataDir)) { New-Item -ItemType Directory -Force -Path (Join-Path $dataDir 'media') | Out-Null }

Write-Host "Atana 启动中：http://127.0.0.1:$Port  数据目录：$dataDir"
Set-Location $AppDir
& $exe
