@echo off
title File Organizer ^& Dupe Cleaner
cd /d "%~dp0"

if not exist "file-organizer.exe" (
    echo Building file-organizer.exe...
    go build -o file-organizer.exe .
    if errorlevel 1 (
        echo Build failed. Make sure Go is installed: https://go.dev/dl/
        pause
        exit /b 1
    )
)

echo Cleaning up your Downloads folder...
echo.
file-organizer.exe -duplicates
echo.
pause
