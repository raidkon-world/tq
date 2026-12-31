@echo off
setlocal EnableExtensions EnableDelayedExpansion

set "REPO=raidkon-world/tq"
if "%TQ_VERSION%"=="" (set "VERSION=latest") else (set "VERSION=%TQ_VERSION%")
if "%TQ_INSTALL_DIR%"=="" (
  set "INSTALL_DIR=%LOCALAPPDATA%\tq"
) else (
  set "INSTALL_DIR=%TQ_INSTALL_DIR%"
)

set "ARCH=%PROCESSOR_ARCHITECTURE%"
if /I "%ARCH%"=="AMD64" set "ARCH=amd64"
if /I "%ARCH%"=="ARM64" set "ARCH=arm64"
if /I "%PROCESSOR_ARCHITEW6432%"=="AMD64" set "ARCH=amd64"
if /I "%PROCESSOR_ARCHITEW6432%"=="ARM64" set "ARCH=arm64"

if /I not "%ARCH%"=="amd64" if /I not "%ARCH%"=="arm64" (
  echo tq install: unsupported architecture: %PROCESSOR_ARCHITECTURE%
  exit /b 1
)

set "ASSET=tq.windows.%ARCH%.exe"

if /I "%VERSION%"=="latest" (
  set "URL=https://github.com/%REPO%/releases/latest/download/%ASSET%"
) else (
  echo %VERSION%| findstr /B /C:"v" >nul
  if errorlevel 1 (set "TAG=v%VERSION%") else (set "TAG=%VERSION%")
  set "URL=https://github.com/%REPO%/releases/download/%TAG%/%ASSET%"
)

if not exist "%INSTALL_DIR%" mkdir "%INSTALL_DIR%"

echo Downloading %URL%
where curl >nul 2>&1
if %ERRORLEVEL%==0 (
  curl -fsSL "%URL%" -o "%INSTALL_DIR%\tq.exe"
) else (
  powershell -NoProfile -Command "Invoke-WebRequest -Uri '%URL%' -OutFile '%INSTALL_DIR%\tq.exe'"
)
if errorlevel 1 (
  echo tq install: download failed
  exit /b 1
)

echo Installed %INSTALL_DIR%\tq.exe

echo %PATH% | find /I "%INSTALL_DIR%" >nul
if errorlevel 1 (
  echo Adding %INSTALL_DIR% to the user PATH
  powershell -NoProfile -Command ^
    "$dir = [Environment]::GetEnvironmentVariable('TQ_INSTALL_DIR','Process');" ^
    "if (-not $dir) { $dir = Join-Path $env:LOCALAPPDATA 'tq' };" ^
    "$userPath = [Environment]::GetEnvironmentVariable('Path','User');" ^
    "if (-not $userPath) { $userPath = '' };" ^
    "if ($userPath -notlike ('*' + $dir + '*')) {" ^
    "  $newPath = ($userPath.TrimEnd(';') + ';' + $dir).TrimStart(';');" ^
    "  [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')" ^
    "}"
  echo Open a new Command Prompt and run: tq --help
) else (
  echo Run: tq --help
)

endlocal
