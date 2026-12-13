@echo off
rem Doble clic para abrir Mimus. Si ya esta abierto, abre el chat.
rem La primera vez compila los ejecutables (necesita Go).
cd /d "%~dp0"
if not exist bin\mimusw.exe (
  where go >nul 2>nul || (echo Falta Go: https://go.dev/dl  o usa instalar.cmd & pause & exit /b 1)
  echo Compilando Mimus...
  go build -o bin\mimus.exe .\cmd\mimus || (pause & exit /b 1)
  go build -ldflags -H=windowsgui -o bin\mimusw.exe .\cmd\mimus || (pause & exit /b 1)
  if not exist mimus.toml copy mimus.toml.ejemplo mimus.toml >nul
)
start "" bin\mimusw.exe abrir
