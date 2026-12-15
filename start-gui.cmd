@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"
where python >nul 2>nul
if %errorlevel%==0 (
  start "" pythonw "%~dp0agy_unlock.py" gui
) else (
  start "" pyw -3 "%~dp0agy_unlock.py" gui
)
endlocal
