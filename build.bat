@echo off
setlocal enabledelayedexpansion
cd /d "%~dp0"

set "VCVARS="
if exist "C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\VC\Auxiliary\Build\vcvars64.bat" (
  set "VCVARS=C:\Program Files (x86)\Microsoft Visual Studio\2022\BuildTools\VC\Auxiliary\Build\vcvars64.bat"
) else if exist "C:\Program Files\Microsoft Visual Studio\18\Insiders\VC\Auxiliary\Build\vcvars64.bat" (
  set "VCVARS=C:\Program Files\Microsoft Visual Studio\18\Insiders\VC\Auxiliary\Build\vcvars64.bat"
)

if "%VCVARS%"=="" (
  echo [ERROR] Could not find Visual Studio vcvars64.bat!
  exit /b 1
)

call "%VCVARS%" >nul
if errorlevel 1 exit /b 1

if not exist build mkdir build
if not exist dist\52KouQing\data\songs mkdir dist\52KouQing\data\songs

echo [1/3] Compiling and running unit tests...
cl /nologo /std:c++20 /EHsc /utf-8 /O2 /MT /W3 /Isrc ^
  tests\test_core.cpp ^
  src\core\jianpu.cpp ^
  src\core\midi.cpp ^
  src\core\hotkeys.cpp ^
  src\core\library.cpp ^
  /Fe:build\test_core.exe /Fo:build\ ^
  user32.lib advapi32.lib
if errorlevel 1 exit /b 1

build\test_core.exe
if errorlevel 1 exit /b 1

echo [2/3] Compiling Win32 resources...
rc /nologo /fo build\app.res assets\app.rc
if errorlevel 1 exit /b 1

echo [3/3] Compiling portable 52KouQing.exe...
cl /nologo /std:c++20 /EHsc /utf-8 /O2 /GL /MT /W3 /DUNICODE /D_UNICODE /Isrc ^
  src\main.cpp ^
  src\core\jianpu.cpp ^
  src\core\midi.cpp ^
  src\core\hotkeys.cpp ^
  src\core\audition.cpp ^
  src\core\library.cpp ^
  src\core\player.cpp ^
  src\ui\dialogs.cpp ^
  src\ui\app_window.cpp ^
  build\app.res ^
  /Fe:dist\52KouQing\52KouQing.exe /Fo:build\ ^
  /link /SUBSYSTEM:WINDOWS /LTCG /OPT:REF /OPT:ICF ^
  user32.lib gdi32.lib comdlg32.lib comctl32.lib shell32.lib advapi32.lib ole32.lib ^
  d2d1.lib dwrite.lib dwmapi.lib winmm.lib
if errorlevel 1 exit /b 1

echo.
echo [DONE] Portable build ready: dist\52KouQing\52KouQing.exe
dir dist\52KouQing\52KouQing.exe | findstr 52KouQing.exe
endlocal
