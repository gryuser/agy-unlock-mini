@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"
where python >nul 2>nul
if %errorlevel%==0 (
  python "%~dp0agy_unlock.py" run cli -- %*
) else (
  py -3 "%~dp0agy_unlock.py" run cli -- %*
)
endlocal
exit /b %errorlevel%
