@echo off
title File Organizer - Preview Only
cd /d "%~dp0"

if not exist "file-organizer.exe" (
    go build -o file-organizer.exe .
)

file-organizer.exe -duplicates -dry-run
echo.
pause
