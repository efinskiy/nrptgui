# build.ps1 — Build script for NRPT Manager
# Requirements: Go 1.21+, rsrc tool (github.com/akavel/rsrc)
#
# Usage:
#   .\build.ps1           — full build with manifest embedding
#   .\build.ps1 -SkipRsrc — quick build without manifest (for debugging)

param(
    [switch]$SkipRsrc
)

$ErrorActionPreference = "Stop"

# Tidy dependencies
Write-Host "==> go mod tidy" -ForegroundColor Cyan
go mod tidy
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

if (-not $SkipRsrc) {
    # Install rsrc if not present
    if (-not (Get-Command rsrc -ErrorAction SilentlyContinue)) {
        Write-Host "==> Installing github.com/akavel/rsrc" -ForegroundColor Cyan
        go install github.com/akavel/rsrc@latest
        if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    }

    Write-Host "==> Generating rsrc.syso from app.manifest" -ForegroundColor Cyan
    rsrc -manifest app.manifest -o rsrc.syso
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

Write-Host "==> go build" -ForegroundColor Cyan
go build -ldflags "-H windowsgui" -o nrptgui.exe .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host ""
Write-Host "Build complete: nrptgui.exe" -ForegroundColor Green
