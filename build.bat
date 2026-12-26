@echo off
setlocal enabledelayedexpansion

set "GO_BIN=go"
if exist "C:\Users\asheng\sdk\go\bin\go.exe" set "GO_BIN=C:\Users\asheng\sdk\go\bin\go.exe"
if exist "C:\Program Files\Go\bin\go.exe" set "GO_BIN=C:\Program Files\Go\bin\go.exe"

set "CGO_ENABLED=0"
if "%GOPROXY%"=="" set "GOPROXY=https://goproxy.cn,direct"

echo [1/4] Running Go unit and UI tests...
"%GO_BIN%" test -count=1 -v ./...
if errorlevel 1 exit /b 1

echo [2/4] Preparing portable folder dist\52KouQin\data\songs ...
if not exist "dist\52KouQin\data\songs" mkdir "dist\52KouQin\data\songs"
if exist "LICENSE" copy /y "LICENSE" "dist\52KouQin\LICENSE" >nul
powershell -NoProfile -Command "[System.IO.File]::WriteAllText('dist\52KouQin\data\songs\README.md', '# 52KouQin Songs Folder' + [Environment]::NewLine + [Environment]::NewLine + 'Drop .mid / .midi / .txt / .json score files here or drag-and-drop onto the 52KouQin window to import.' + [Environment]::NewLine, [System.Text.UTF8Encoding]::new($false))"

echo [3/4] Building portable 52KouQin.exe (MyGo GPU Native UI, zero WebView2)...
"%GO_BIN%" build -trimpath -tags mygo_noinspector -ldflags "-s -w -H=windowsgui -X github.com/egoist/mygo.production=1" -o "dist\52KouQin\52KouQin.exe" .
if errorlevel 1 exit /b 1

echo [4/4] Packaging clean portable archive dist\52KouQin-portable.zip ...
set "STAGE=dist\_pkg_stage\52KouQin"
if exist "dist\_pkg_stage" rmdir /s /q "dist\_pkg_stage"
if exist "dist\52KouQin-portable.zip" del /f /q "dist\52KouQin-portable.zip"
mkdir "%STAGE%\data\songs"
copy /y "dist\52KouQin\52KouQin.exe" "%STAGE%\52KouQin.exe" >nul
if exist "LICENSE" copy /y "LICENSE" "%STAGE%\LICENSE" >nul
copy /y "dist\52KouQin\data\songs\README.md" "%STAGE%\data\songs\README.md" >nul

powershell -NoProfile -Command "Compress-Archive -Path 'dist\_pkg_stage\52KouQin' -DestinationPath 'dist\52KouQin-portable.zip' -Force"
if errorlevel 1 exit /b 1
rmdir /s /q "dist\_pkg_stage"

echo.
echo Build succeeded:
dir "dist\52KouQin\52KouQin.exe"
dir "dist\52KouQin-portable.zip"
echo.
echo SHA-256:
powershell -NoProfile -Command "(Get-FileHash 'dist\52KouQin-portable.zip' -Algorithm SHA256).Hash + '  52KouQin-portable.zip'"
endlocal
