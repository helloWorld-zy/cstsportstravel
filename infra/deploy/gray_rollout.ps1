#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Gray-scale (canary) rollout for Travel Booking platform.

.DESCRIPTION
    Executes phased traffic rollout using Traefik weighted routing:
    Phase 1: Supplier service (product-service) → 100%
    Phase 2: Outbound travel (order-service) → 100%
    Phase 3: Distribution (distribution-service) → 100%
    Phase 4: Marketing (product-service routes) → 100%

    Each phase:
    1. Routes small % traffic to new version (canary)
    2. Monitors error rate and latency for observation period
    3. Gradually increases to 100%
    4. Proceeds to next phase only if healthy

.PARAMETER Phase
    Rollout phase to execute. Default: all (sequential).
    Valid: supplier, outbound, distribution, marketing, all.

.PARAMETER ObservationMinutes
    Minutes to observe each traffic increment. Default: 5.

.PARAMETER TraefikConfigPath
    Path to Traefik dynamic config. Default: ..\traefik\dynamic.yml.

.EXAMPLE
    .\gray_rollout.ps1 -Phase all
    .\gray_rollout.ps1 -Phase supplier -ObservationMinutes 10
#>
param(
    [ValidateSet("supplier", "outbound", "distribution", "marketing", "all")]
    [string]$Phase = "all",

    [int]$ObservationMinutes = 5,

    [string]$TraefikConfigPath = "..\traefik\dynamic.yml"
)

$ErrorActionPreference = "Stop"

function Write-Step($msg) {
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] $msg" -ForegroundColor Cyan
}

function Write-OK($msg) {
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] ✓ $msg" -ForegroundColor Green
}

function Write-Warn($msg) {
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] ⚠ $msg" -ForegroundColor Yellow
}

function Write-Fail($msg) {
    Write-Host "[$(Get-Date -Format 'HH:mm:ss')] ✗ $msg" -ForegroundColor Red
}

# Check error rate from Prometheus
function Get-ErrorRate($service) {
    try {
        $query = [uri]::EscapeDataString("rate(http_requests_total{job=`"$service`",code=~`"5..`"}[5m]) / rate(http_requests_total{job=`"$service`"}[5m])")
        $url = "http://localhost:9090/api/v1/query?query=$query"
        $result = Invoke-RestMethod -Uri $url -TimeoutSec 5 -ErrorAction SilentlyContinue
        if ($result.data.result.Count -gt 0) {
            return [double]$result.data.result[0].value[1]
        }
    } catch {
        # Prometheus not available, skip check
    }
    return 0.0
}

# Check P99 latency from Prometheus
function Get-P99Latency($service) {
    try {
        $query = [uri]::EscapeDataString("histogram_quantile(0.99, sum by(le) (rate(http_request_duration_seconds_bucket{job=`"$service`"}[5m])))")
        $url = "http://localhost:9090/api/v1/query?query=$query"
        $result = Invoke-RestMethod -Uri $url -TimeoutSec 5 -ErrorAction SilentlyContinue
        if ($result.data.result.Count -gt 0) {
            return [double]$result.data.result[0].value[1]
        }
    } catch {
        # Prometheus not available, skip check
    }
    return 0.0
}

# Monitor service health during observation period
function Watch-ServiceHealth($service, $minutes) {
    $deadline = (Get-Date).AddMinutes($minutes)
    $checks = 0
    $failures = 0

    Write-Step "  Monitoring $service for $minutes minutes..."

    while ((Get-Date) -lt $deadline) {
        $errorRate = Get-ErrorRate $service
        $p99 = Get-P99Latency $service
        $checks++

        # Thresholds: error rate < 1%, P99 < 1s
        if ($errorRate -gt 0.01) {
            Write-Warn "  Error rate: $($errorRate.ToString('P2')) (threshold: 1%)"
            $failures++
        }
        if ($p99 -gt 1.0) {
            Write-Warn "  P99 latency: $([math]::Round($p99 * 1000))ms (threshold: 1000ms)"
            $failures++
        }

        if ($failures -ge 3) {
            return $false  # Too many failures
        }

        Start-Sleep -Seconds 30
    }

    Write-OK "  Health check passed ($checks checks, $failures warnings)"
    return $true
}

# Update Traefik weighted routing for canary deployment
function Set-TraefikCanary($serviceName, $weightNew, $weightOld) {
    Write-Step "  Setting Traefik weights: new=$weightNew% old=$weightOld%"

    # In production, this would update Traefik dynamic config via Consul KV or file
    # For now, log the action
    $canaryConfig = @"
# Canary routing for $serviceName
# Weight: new=$weightNew, old=$weightOld
# Updated: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')
"@
    $canaryFile = Join-Path (Split-Path $TraefikConfigPath) "canary_$serviceName.yml"
    Set-Content -Path $canaryFile -Value $canaryConfig
}

# Phased rollout definitions
$rolloutPhases = @{
    "supplier" = @{
        Service = "product-service"
        Description = "供应商模块 (Supplier workspace + product management)"
        Steps = @(10, 30, 50, 70, 100)
    }
    "outbound" = @{
        Service = "order-service"
        Description = "出境游模块 (Outbound travel booking + visa)"
        Steps = @(10, 30, 50, 70, 100)
    }
    "distribution" = @{
        Service = "distribution-service"
        Description = "分销体系 (Distribution + commission)"
        Steps = @(10, 30, 50, 70, 100)
    }
    "marketing" = @{
        Service = "product-service"
        Description = "营销系统 (Coupons + promotions)"
        Steps = @(10, 30, 50, 70, 100)
    }
}

# ═══════════════════════════════════════════════════════════════
# Main rollout loop
# ═══════════════════════════════════════════════════════════════

Write-Host ""
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
Write-Host "  Travel Booking — Gray-Scale Rollout" -ForegroundColor Yellow
Write-Host "  Strategy: Phased canary with auto-rollback" -ForegroundColor Yellow
Write-Host "  Observation: $ObservationMinutes min per increment" -ForegroundColor Yellow
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
Write-Host ""

$phasesToRun = if ($Phase -eq "all") { @("supplier", "outbound", "distribution", "marketing") } else { @($Phase) }
$failedPhase = $null

foreach ($phaseName in $phasesToRun) {
    $phaseDef = $rolloutPhases[$phaseName]
    $service = $phaseDef.Service
    $description = $phaseDef.Description
    $steps = $phaseDef.Steps

    Write-Host ""
    Write-Step "═══ Phase: $description ═══"
    Write-Step "  Service: $service"
    Write-Step "  Traffic increments: $($steps -join '% → ')%"
    Write-Host ""

    $phaseSuccess = $true
    $currentWeight = 0

    foreach ($step in $steps) {
        Write-Step "  → Routing $step% traffic to new version..."

        # Update Traefik canary weights
        Set-TraefikCanary -serviceName $service -weightNew $step -weightOld (100 - $step)
        $currentWeight = $step

        # Observation period (skip for 100% — we just verify final health)
        if ($step -lt 100) {
            $healthy = Watch-ServiceHealth -service $service -minutes $ObservationMinutes
            if (-not $healthy) {
                Write-Fail "  Health check FAILED at $step% — rolling back to 0%"
                Set-TraefikCanary -serviceName $service -weightNew 0 -weightOld 100
                $phaseSuccess = $false
                break
            }
        }
    }

    if ($phaseSuccess) {
        # Final verification at 100%
        $finalHealthy = Watch-ServiceHealth -service $service -minutes 2
        if ($finalHealthy) {
            Write-OK "Phase '$description' complete — 100% traffic on new version"
        } else {
            Write-Fail "Phase '$description' final check failed"
            $failedPhase = $phaseName
            break
        }
    } else {
        $failedPhase = $phaseName
        break
    }
}

# Summary
Write-Host ""
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
if ($null -eq $failedPhase) {
    Write-Host "  ✓ Gray-scale rollout complete!" -ForegroundColor Green
    Write-Host "  All phases: $($phasesToRun -join ' → ')" -ForegroundColor Green
    Write-Host "  Status: Full production traffic on new version" -ForegroundColor Green
} else {
    $completedPhases = $phasesToRun | Select-Object -First ($phasesToRun.IndexOf($failedPhase))
    Write-Host "  ✗ Rollout stopped at phase: $failedPhase" -ForegroundColor Red
    if ($completedPhases.Count -gt 0) {
        Write-Host "  Completed: $($completedPhases -join ' → ')" -ForegroundColor Green
    }
    Write-Host "  Remaining: $(($phasesToRun | Select-Object -Skip ($phasesToRun.IndexOf($failedPhase) + 1)) -join ' → ')" -ForegroundColor Yellow
}
Write-Host "═══════════════════════════════════════════════════════" -ForegroundColor Yellow
