@echo off
setlocal
cd /d "%~dp0"
where geode >nul 2>&1 || (echo Install Geode CLI and SDK from docs.geode-sdk.org first. & pause & exit /b 1)
geode build
if errorlevel 1 (echo Build failed. See error above. & pause & exit /b 1)
echo Build completed. Look for the .geode package in the build folder.
pause
