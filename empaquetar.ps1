# Genera dist/mimus-<version>-windows-amd64.zip listo para publicar.
# El zip trae los ejecutables compilados: quien lo descarga no necesita Go,
# solo descomprimir y ejecutar instalar.cmd.

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$version = (Select-String -Path cmd\mimus\main.go -Pattern 'const version = "(.+)"').Matches[0].Groups[1].Value
$nombre = "mimus-$version-windows-amd64"
$tmp = Join-Path $env:TEMP $nombre
Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force "$tmp\bin" | Out-Null

$env:GOOS = 'windows'; $env:GOARCH = 'amd64'
go build -trimpath -ldflags '-s -w' -o "$tmp\bin\mimus.exe" .\cmd\mimus
if ($LASTEXITCODE) { throw 'falló la compilación de mimus.exe' }
go build -trimpath -ldflags '-s -w -H=windowsgui' -o "$tmp\bin\mimusw.exe" .\cmd\mimus
if ($LASTEXITCODE) { throw 'falló la compilación de mimusw.exe' }

# Solo los personajes del repositorio (los locales con arte de terceros no).
New-Item -ItemType Directory -Force "$tmp\mods" | Out-Null
foreach ($m in git ls-files mods | ForEach-Object { ($_ -split '/')[1] } | Sort-Object -Unique) {
  Copy-Item -Recurse "mods\$m" "$tmp\mods\$m" -Force
}
Copy-Item instalar.cmd, instalar.ps1, mimus.toml.ejemplo, README.md, MODS.md $tmp

New-Item -ItemType Directory -Force dist | Out-Null
$zip = "dist\$nombre.zip"
Remove-Item $zip -ErrorAction SilentlyContinue
Compress-Archive -Path "$tmp\*" -DestinationPath $zip
Remove-Item -Recurse -Force $tmp
Write-Host "creado $zip"
