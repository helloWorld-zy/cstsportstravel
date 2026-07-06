#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Install all Travel Booking services via WinSW.

.DESCRIPTION
    Registers 8 microservices as Windows services with auto-start and crash recovery.
    Run as Administrator. Requires WinSW binary at $PSScriptRoot\winsw.exe.

    Services:
      - user-service         :8081 (user auth, profiles, travellers)
      - product-service      :8082 (product catalog, categories, suppliers)
      - order-service        :8083 (order lifecycle, visa, bookings)
      - payment-service      :8084 (payment processing, refunds)
      - distribution-service :8085 (distribution, commissions)
      - cruise-service       :8086 (cruise lines, ships, sailings, cabins)
      - marketing-service    :8087 (coupons, banners, campaigns, analytics)
      - tenant-service       :8088 (multi-tenant management)
      - file-service         :8089 (file uploads, cruise docs, ship tickets)

.PARAMETER Uninstall
    If specified, uninstalls all services instead of installing them.

.EXAMPLE
    .\install_all.ps1              # Install all services
    .\install_all.ps1 -Uninstall   # Uninstall all services
#>
param(
    [switch]$Uninstall
)

$ErrorActionPreference = "Stop"

$services = @(
    "user-service",
    "product-service",
    "order-service",
    "payment-service",
    "distribution-service",
    "cruise-service",
    "marketing-service",
    "tenant-service",
    "file-service"
)

$winswPath = Join-Path $PSScriptRoot "winsw.exe"

if (-not (Test-Path $winswPath)) {
    Write-Error "WinSW binary not found at $winswPath. Download from https://github.com/winsw/winsw/releases"
    exit 1
}

foreach ($svc in $services) {
    $xmlPath = Join-Path $PSScriptRoot "$svc.xml"
    if (-not (Test-Path $xmlPath)) {
        Write-Warning "Config not found: $xmlPath, skipping $svc"
        continue
    }

    # Copy winsw.exe as <service>.exe (WinSW convention)
    $exePath = Join-Path $PSScriptRoot "$svc.exe"
    if (-not (Test-Path $exePath)) {
        Copy-Item $winswPath $exePath -Force
    }

    if ($Uninstall) {
        Write-Host "Uninstalling $svc..." -ForegroundColor Yellow
        & $exePath uninstall 2>&1 | Out-Null
        Write-Host "  $svc uninstalled." -ForegroundColor Green
    } else {
        Write-Host "Installing $svc..." -ForegroundColor Cyan
        & $exePath install $xmlPath 2>&1 | Out-Null

        # Set service to auto-start and restart on failure
        sc.exe failure $svc reset= 86400 actions= restart/5000/restart/10000/restart/30000 | Out-Null
        sc.exe config $svc start= auto | Out-Null

        Write-Host "  $svc installed (auto-start, crash recovery enabled)." -ForegroundColor Green
    }
}

Write-Host ""
if ($Uninstall) {
    Write-Host "All services uninstalled." -ForegroundColor Yellow
} else {
    Write-Host "All services installed. Use 'Start-Service <name>' to start each service." -ForegroundColor Green
    Write-Host ""
    Write-Host "Service ports:" -ForegroundColor Cyan
    Write-Host "  user-service:         :8081 (metrics :9091)"
    Write-Host "  product-service:      :8082 (metrics :9092)"
    Write-Host "  order-service:        :8083 (metrics :9093)"
    Write-Host "  payment-service:      :8084 (metrics :9094)"
    Write-Host "  distribution-service: :8085 (metrics :9095)"
    Write-Host "  cruise-service:       :8086 (metrics :9096)"
    Write-Host "  marketing-service:    :8087 (metrics :9097)"
    Write-Host "  tenant-service:       :8088 (metrics :9098)"
    Write-Host "  file-service:         :8089 (metrics :9099)"
}
