# Instalador de Mimus.
#
# Desde una copia del repo:   clic derecho > "Ejecutar con PowerShell"
# Sin descargar nada antes:   irm https://raw.githubusercontent.com/miguelacaceresrios/mimus/master/instalar.ps1 | iex
#
# Necesita Go (https://go.dev/dl) para compilar. Todo queda en %LOCALAPPDATA%\Mimus,
# sin permisos de administrador. Para quitarlo: mimus desinstalar.

$ErrorActionPreference = 'Stop'

function Fallar($msg) {
  Write-Host "`n  $msg`n" -ForegroundColor Red
  if (-not $env:MIMUS_SIN_PAUSA) { Read-Host 'Pulsa Enter para cerrar' | Out-Null }
  exit 1
}

Write-Host "`n  Mimus  ·  instalador`n" -ForegroundColor Magenta

# 1. El código: esta carpeta si es el repo; si no, el zip de GitHub.
$repo = $PSScriptRoot
# Vale una copia del repo (con cmd\mimus) o el zip publicado (con bin\mimus.exe).
$local = $repo -and ((Test-Path (Join-Path $repo 'cmd\mimus')) -or (Test-Path (Join-Path $repo 'bin\mimus.exe')))
if (-not $local) {
  $tmp = Join-Path $env:TEMP "mimus-instalar-$PID"
  New-Item -ItemType Directory -Force $tmp | Out-Null
  Write-Host '  Descargando Mimus...'
  $zip = Join-Path $tmp 'mimus.zip'
  Invoke-WebRequest 'https://github.com/miguelacaceresrios/mimus/archive/refs/heads/master.zip' -OutFile $zip -UseBasicParsing
  Expand-Archive $zip $tmp -Force
  $repo = (Get-ChildItem $tmp -Directory | Select-Object -First 1).FullName
}

# 2. Compilar (o usar binarios ya hechos si vienen en el paquete).
$bin = Join-Path $repo 'bin'
if (-not (Test-Path (Join-Path $bin 'mimus.exe'))) {
  if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Fallar 'Falta Go para compilar Mimus. Instálalo desde https://go.dev/dl (o: winget install GoLang.Go) y vuelve a ejecutar esto.'
  }
  Write-Host '  Compilando...'
  Push-Location $repo
  try {
    go build -o bin\mimus.exe .\cmd\mimus
    if ($LASTEXITCODE) { Fallar 'No se pudo compilar mimus.exe' }
    go build -ldflags -H=windowsgui -o bin\mimusw.exe .\cmd\mimus
    if ($LASTEXITCODE) { Fallar 'No se pudo compilar mimusw.exe' }
  } finally { Pop-Location }
}

# 3. Instalar: copia, acceso en el menú Inicio, arranque con Windows y abrir.
Push-Location $repo
try {
  & (Join-Path $bin 'mimus.exe') instalar @args
  if ($LASTEXITCODE) { Fallar 'La instalación falló (mira el mensaje de arriba).' }
} finally { Pop-Location }

Write-Host "`n  Mimus ya vive junto al reloj. Clic derecho en su icono para el menú.`n" -ForegroundColor Green
if (-not $env:MIMUS_SIN_PAUSA -and $MyInvocation.InvocationName -ne '&' -and $PSScriptRoot) {
  Read-Host 'Pulsa Enter para cerrar' | Out-Null
}
