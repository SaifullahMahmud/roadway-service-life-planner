@echo off
REM Builds RoadwayServiceLifePlanner.exe from the web app. Needs Go 1.21+ (https://go.dev/dl/).
cd /d "%~dp0"
copy /Y "..\web\index.html" "index.html" >nul
go build -ldflags="-s -w" -o RoadwayServiceLifePlanner.exe .
echo Built %CD%\RoadwayServiceLifePlanner.exe
