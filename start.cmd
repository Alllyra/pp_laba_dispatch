REM
@echo off
setlocal
cd /d "%~dp0"
docker info >nul 2>&1
if errorlevel 1 (
  echo Start Docker Desktop in Linux containers mode and run this file again.
  pause
  exit /b 1
)
if not exist ".env" (
  powershell.exe -NoProfile -Command "$ErrorActionPreference='Stop'; ('POSTGRES_PASSWORD='+[guid]::NewGuid().ToString('N')) | Set-Content -LiteralPath .env -Encoding ascii"
  if errorlevel 1 goto failure
)
docker compose up -d --build
if errorlevel 1 goto failure
powershell.exe -NoProfile -Command "for($i=0;$i -lt 40;$i++){try{if((Invoke-WebRequest -UseBasicParsing -TimeoutSec 2 http://127.0.0.1:8080/openapi.json).Content -match 'SDN'){exit 0}}catch{}; Start-Sleep 1};exit 1"
if errorlevel 1 goto failure
start "" "http://127.0.0.1:8080/"
exit /b 0
:failure
echo Check Docker Desktop and ports 8080, 5432, 6379 and 9092.
docker compose ps -a
pause
exit /b 1
