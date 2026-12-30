@echo off
chcp 65001 >nul
"%~dp0PC-CONTROL.exe" --configure-apps
echo.
pause
