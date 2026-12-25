@echo off
setlocal enabledelayedexpansion
chcp 65001 >nul

set "GO_BIN=go"
if exist "C:\Users\asheng\sdk\go\bin\go.exe" set "GO_BIN=C:\Users\asheng\sdk\go\bin\go.exe"
if exist "C:\Program Files\Go\bin\go.exe" set "GO_BIN=C:\Program Files\Go\bin\go.exe"

set "CGO_ENABLED=0"
if "%GOPROXY%"=="" set "GOPROXY=https://goproxy.cn,direct"

echo [1/3] Running Go unit tests...
"%GO_BIN%" test -v ./...
if errorlevel 1 exit /b 1

echo [2/3] Preparing portable folder dist\52KouQing\data\songs ...
if not exist "dist\52KouQing\data\songs" mkdir "dist\52KouQing\data\songs"

echo [3/3] Building portable 52KouQing.exe (MyGo GPU Native UI, zero WebView2)...
"%GO_BIN%" build -trimpath -tags mygo_noinspector -ldflags "-s -w -H=windowsgui -X github.com/egoist/mygo.production=1" -o "dist\52KouQing\52KouQing.exe" .
if errorlevel 1 exit /b 1

echo.
echo Build succeeded:
dir "dist\52KouQing\52KouQing.exe"
endlocal
