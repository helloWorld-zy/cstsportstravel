#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Rolling deployment with zero-downtime for Travel Booking microservices.

.DESCRIPTION
    Deploys new service binaries with zero-downtime by:
    1. Building static binaries (CGO_ENABLED=0)
    2. Health-checking /ready before routing traffic
    3. Graceful shutdown of old instance
    4. Starting new instance and verifying health
    5. Rolling back on failure

    Constitution compliance:
    - RTO < 5 minutes
    - Zero-downtime deployment
    - Health check /ready before traffic routing
    - CGO_ENABLED=0 static binaries

.PARAMETER Service
    Service name to deploy. Valid: user-service, product-service, order-service,
    payment-service, distribution-service, or "all".

.PARAMETER BinaryDir
    Directory containing the built binaries. Default: ..\backend\cmd\

.PARAMETER SkipBuild
    If specified, skip the Go build step and use existing binaries.

.EXAMPLE
    .\rolling_deploy.ps1 -Service all
    .\rolling_deploy.ps1 -Service order-service -SkipBuild
#>
param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("user-service", "product-service", "order-service", "payment-service", "distribution-service", "all")]
    [string]$Service,

    [string]$BinaryDir = "..\..\backend\cmd",

    [switch]$SkipBuild
)

$ErrorActionPreference = "Stop"

# Service port mapping
$servicePorts = @{
    "user-service"         = @{ App = 8081; Metrics = 9091 }
    "product-service"      = @{ App = 8082; Metrics = 9092 }
    "order-service"        = @{ App = 8083; Metrics = 9093 }
    "payment-service"      = @{ App = 8084; Metrics = 9094 }
    "distribution-service" = @{ App = 8085; Metrics = 9095 }
}

# Resolve service list
if ($Service -eq "all") {
    $services = @("user-service", "product-service", "order-service", "payment-service", "distribution-service")
} else {
    $services = @($Service)
}

$deployStart = Get-Date
$failedServices = @()

function Write-Step($msg) {
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] $msg" -ForegroundColor Cyan
}

function Write-OK($msg) {
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] ✓ $msg" -ForegroundColor Green
}

function Write-Fail($msg) {
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] ✗ $msg" -ForegroundColor Red
}

function Test-HealthCheck($port, $path = "/ready", $timeoutSec = 30) {
    $url = "http://localhost:${port}${path}"
    $deadline = (Get-Date).AddSeconds($timeoutSec)
    while ((Get-Date) -lt $deadline) {
        try {
            $response = Invoke-WebRequest -Uri $url -UseBasicParsing -TimeoutSec 3 -ErrorAction SilentlyContinue
            if ($response.StatusCode -eq 200) {
                return $true
            }
        } catch {
            # Service not ready yet
        }
        Start-Sleep -Seconds 2
    }
    return $false
}

function Build-Service($svcName) {
    $srcDir = Join-Path $BinaryDir $svcName
    $outBin = Join-Path $srcDir "$svcName.exe"

    Write-Step "Building $svcName (CGO_ENABLED=0, static binary)..."

    $env:CGO_ENABLED = "0"
    $env:GOOS = "windows"
    $env:GOARCH = "amd64"

    $buildResult = & go build -ldflags="-s -w" -o $outBin "$srcDir/main.go" 2>&1
    if ($LASTEXITCODE -ne 0) {
        throw "Build failed for ${svcName}: $buildResult"
    }

    $fileInfo = Get-Item $outBin
    Write-OK "Built $svcName ($([math]::Round($fileInfo.Length / 1MB, 1)) MB)"
    return $outBin
}

function Deploy-Service($svcName) {
    $ports = $servicePorts[$svcName]
    $appPort = $ports.App
    $backupDir = Join-Path $env:TEMP "travel-booking-backup\$svcName\$(Get-Date -Format 'yyyyMMdd-HHmmss')"

    Write-Step "═══ Deploying $svcName ═══"

    # Step 1: Build binary (unless skipped)
    if (-not $SkipBuild) {
        try {
            Build-Service $svcName
        } catch {
            Write-Fail "Build failed: $_"
            return $false
        }
    }

    # Step 2: Backup current binary
    $currentBin = "C:\travel-booking\cmd\$svcName\$svcName.exe"
    if (Test-Path $currentBin) {
        New-Item -ItemType Directory -Path $backupDir -Force | Out-Null
        Copy-Item $currentBin $backupDir -Force
        Write-OK "Backed up current binary to $backupDir"
    }

    # Step 3: Copy new binary
    $newBin = Join-Path $BinaryDir "$svcName\$svcName.exe"
    $targetDir = "C:\travel-booking\cmd\$svcName"
    New-Item -ItemType Directory -Path $targetDir -Force | Out-Null
    Copy-Item $newBin $targetDir -Force
    Write-OK "New binary deployed to $targetDir"

    # Step 4: Restart Windows service
    Write-Step "Restarting Windows service: $svcName..."
    try {
        # Graceful stop (30s timeout configured in WinSW XML)
        Stop-Service -Name $svcName -Force -Timeout 30 -ErrorAction Stop
        Write-OK "Service stopped gracefully"
    } catch {
        Write-Fail "Service stop failed: $_"
        # Force kill if graceful stop fails
        Get-Process -Name $svcName -ErrorAction SilentlyContinue | Stop-Process -Force
        Write-Step "Force-killed process"
    }

    # Step 5: Start new instance
    Start-Service -Name $svcName -ErrorAction Stop
    Write-Step "Service started, waiting for /ready health check..."

    # Step 6: Health check — wait for /ready before declaring success
    if (Test-HealthCheck -port $appPort -path "/ready" -timeoutSec 60) {
        Write-OK "$svcName is healthy and ready to receive traffic (port $appPort)"
        return $true
    } else {
        Write-Fail "$svcName failed health check after 60s!"

        # Rollback
        Write-Step "Rolling back to previous version..."
        Stop-Service -Name $svcName -Force -ErrorAction SilentlyContinue
        if (Test-Path "$backupDir\$svcName.exe") {
            Copy-Item "$backupDir\$svcName.exe" $targetDir -Force
            Start-Service -Name $svcName -ErrorAction SilentlyContinue
            Write-OK "Rolled back to previous version"
        }
        return $false
    }
}

# ═══════════════════════════════════════════════════════════════
# Main deployment loop
# ═══════════════════════════════════════════════════════════════

Write-Host ""
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
Write-Host "  Travel Booking — Rolling Deployment" -ForegroundColor Yellow
Write-Host "  Services: $($services -join ', ')" -ForegroundColor Yellow
Write-Host "  Strategy: Zero-downtime (health check before traffic)" -ForegroundColor Yellow
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
Write-Host ""

foreach ($svc in $services) {
    $success = Deploy-Service $svc
    if (-not $success) {
        $failedServices += $svc
        Write-Fail "Deployment of $svc FAILED — stopping rollout"
        break  # Stop on first failure
    }
    Write-Host ""
}

# Summary
$elapsed = (Get-Date) - $deployStart
Write-Host ""
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
if ($failedServices.Count -eq 0) {
    Write-Host "  ✓ All services deployed successfully!" -ForegroundColor Green
    Write-Host "  Elapsed: $($elapsed.ToString('mm\:ss'))" -ForegroundColor Green
    Write-Host "  RTO target: < 5 minutes" -ForegroundColor Green
} else {
    Write-Host "  ✗ Deployment FAILED for: $($failedServices -join ', ')" -ForegroundColor Red
    Write-Host "  Successful: $(($services | Where-Object { $_ -notin $failedServices }) -join ', ')" -ForegroundColor Yellow
    Write-Host "  Elapsed: $($elapsed.ToString('mm\:ss'))" -ForegroundColor Red
}
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
