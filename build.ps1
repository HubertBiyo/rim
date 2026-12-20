$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

Write-Host "[1/2] Stopping running Rim instances..."
Get-Process -Name Rim -ErrorAction SilentlyContinue | Stop-Process -Force

Write-Host "[2/2] Building Rim.exe..."
go build -ldflags "-H windowsgui -s -w" -o Rim.exe .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "Build complete:"
Get-Item Rim.exe | Select-Object Name, Length, LastWriteTime | Format-Table -AutoSize
