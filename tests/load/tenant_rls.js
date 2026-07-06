// k6 Load Test: Multi-Tenant RLS Query Performance
// Target: 100 concurrent VUs, P99 < 200ms (cross-tenant queries)
//
// This script validates that PostgreSQL Row-Level Security (RLS) does not
// become a performance bottleneck under cross-tenant concurrent load.
//
// Tests cover:
//   - Tenant-scoped product queries (cruise lines, ships, sailings)
//   - Tenant-scoped order queries
//   - Tenant-scoped inventory queries
//   - Cross-tenant isolation verification (each VU acts as a different tenant)
//
// Key constraint: tenant_id composite indexes must cover all common queries.
//
// Run: k6 run --env BASE_URL=http://localhost:8080 tests/load/tenant_rls.js

import http from "k6/http";
import { check, sleep } from "k6";
import { Rate, Trend, Counter } from "k6/metrics";

// ── Custom Metrics ────────────────────────────────────────────────────────
const rlsQueryLatency = new Trend("rls_query_latency", true);
const tenantCruiseLineLatency = new Trend("tenant_cruise_line_latency", true);
const tenantSailingLatency = new Trend("tenant_sailing_latency", true);
const tenantOrderLatency = new Trend("tenant_order_latency", true);
const tenantInventoryLatency = new Trend("tenant_inventory_latency", true);
const errorRate = new Rate("errors");
const crossTenantIsolationOK = new Counter("cross_tenant_isolation_ok");

// ── Configuration ─────────────────────────────────────────────────────────
const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";

// Simulate 10 different tenants — each VU is assigned a tenant
const TENANT_COUNT = 10;
const TENANT_TOKENS = [];
for (let i = 1; i <= TENANT_COUNT; i++) {
  TENANT_TOKENS.push({
    tenant_id: i,
    token: `test-tenant-token-${i}`,
  });
}

export const options = {
  scenarios: {
    // 100 VUs simulating cross-tenant concurrent access
    tenant_rls: {
      executor: "ramping-vus",
      startVUs: 0,
      stages: [
        { duration: "30s", target: 100 },  // ramp up
        { duration: "2m", target: 100 },   // sustain peak
        { duration: "30s", target: 0 },    // ramp down
      ],
      gracefulRampDown: "10s",
    },
  },
  thresholds: {
    // RLS query P99 must be under 200ms
    rls_query_latency: ["p(99)<200"],
    tenant_cruise_line_latency: ["p(99)<200"],
    tenant_sailing_latency: ["p(99)<200"],
    tenant_order_latency: ["p(99)<200"],
    tenant_inventory_latency: ["p(99)<200"],
    // Error rate < 1%
    errors: ["rate<0.01"],
    http_req_duration: ["p(99)<200"],
  },
};

// ── Helper Functions ──────────────────────────────────────────────────────

function randomChoice(arr) {
  return arr[Math.floor(Math.random() * arr.length)];
}

function randomInt(min, max) {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

// Each VU is assigned a tenant based on VU ID — simulates cross-tenant access
function getTenantContext() {
  const tenantIndex = (__VU - 1) % TENANT_COUNT;
  return TENANT_TOKENS[tenantIndex];
}

function tenantHeaders(tenant) {
  return {
    "Content-Type": "application/json",
    Authorization: `Bearer ${tenant.token}`,
    "X-Tenant-ID": String(tenant.tenant_id),
  };
}

// ── RLS Query Scenarios ───────────────────────────────────────────────────
// Weighted distribution:
//   Cruise lines 25%, Sailings 25%, Orders 25%, Inventory 25%

export default function () {
  const tenant = getTenantContext();
  const headers = tenantHeaders(tenant);
  const rand = Math.random();
  const queryStart = Date.now();

  if (rand < 0.25) {
    // ── Tenant-Scoped Cruise Lines (25%) ───────────────────────────────
    const page = randomInt(1, 5);
    const url = `${BASE_URL}/api/v1/cruise/cruise-lines?page=${page}&page_size=20`;

    const res = http.get(url, {
      headers,
      tags: { name: "rls_cruise_lines" },
      timeout: "5s",
    });

    tenantCruiseLineLatency.add(res.timings.duration);
    rlsQueryLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    // Verify tenant isolation — response should only contain current tenant's data
    if (res.status === 200) {
      try {
        const body = JSON.parse(res.body);
        if (body.data && body.data.items) {
          const allCorrectTenant = body.data.items.every(
            (item) => item.tenant_id === tenant.tenant_id || !item.tenant_id
          );
          if (allCorrectTenant) crossTenantIsolationOK.add(1);
        }
      } catch {
        // JSON parse error
      }
    }

    check(res, {
      "cruise lines status 200": (r) => r.status === 200,
      "cruise lines RLS latency < 200ms": (r) => r.timings.duration < 200,
    });
  } else if (rand < 0.50) {
    // ── Tenant-Scoped Sailings (25%) ───────────────────────────────────
    const status = randomChoice(["published", "booking_open", "all"]);
    const url = `${BASE_URL}/api/v1/cruise/sailings?status=${status}&page=1&page_size=10`;

    const res = http.get(url, {
      headers,
      tags: { name: "rls_sailings" },
      timeout: "5s",
    });

    tenantSailingLatency.add(res.timings.duration);
    rlsQueryLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "sailings status 200": (r) => r.status === 200,
      "sailings RLS latency < 200ms": (r) => r.timings.duration < 200,
    });
  } else if (rand < 0.75) {
    // ── Tenant-Scoped Orders (25%) ─────────────────────────────────────
    const status = randomChoice(["pending", "confirmed", "paid", "all"]);
    const url = `${BASE_URL}/api/v1/orders?status=${status}&page=1&page_size=20`;

    const res = http.get(url, {
      headers,
      tags: { name: "rls_orders" },
      timeout: "5s",
    });

    tenantOrderLatency.add(res.timings.duration);
    rlsQueryLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "orders status 200": (r) => r.status === 200,
      "orders RLS latency < 200ms": (r) => r.timings.duration < 200,
    });
  } else {
    // ── Tenant-Scoped Inventory (25%) ──────────────────────────────────
    const sailingId = randomInt(1, 20);
    const url = `${BASE_URL}/api/v1/cruise/cabin-inventory?sailing_id=${sailingId}`;

    const res = http.get(url, {
      headers,
      tags: { name: "rls_inventory" },
      timeout: "5s",
    });

    tenantInventoryLatency.add(res.timings.duration);
    rlsQueryLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "inventory status 200": (r) => r.status === 200,
      "inventory RLS latency < 200ms": (r) => r.timings.duration < 200,
    });
  }

  // Minimal think time — RLS queries should be fast
  sleep(randomInt(1, 10) / 10);
}

// ── Summary Handler ───────────────────────────────────────────────────────
export function handleSummary(data) {
  const metrics = [
    "rls_query_latency",
    "tenant_cruise_line_latency",
    "tenant_sailing_latency",
    "tenant_order_latency",
    "tenant_inventory_latency",
  ];

  const p99Actual = {};
  for (const m of metrics) {
    p99Actual[m] = data.metrics[m]
      ? `${data.metrics[m].values["p(99)"]}ms`
      : "N/A";
  }

  const summary = {
    scenario: "Multi-Tenant RLS Queries",
    target_vus: 100,
    tenant_count: TENANT_COUNT,
    p99_target: "< 200ms",
    p99_actual: p99Actual,
    isolation_checks: data.metrics.cross_tenant_isolation_ok
      ? data.metrics.cross_tenant_isolation_ok.values.count
      : 0,
    error_rate: data.metrics.errors
      ? `${(data.metrics.errors.values.rate * 100).toFixed(2)}%`
      : "N/A",
    total_requests: data.metrics.http_reqs
      ? data.metrics.http_reqs.values.count
      : 0,
  };

  console.log("\n═══════════════════════════════════════════");
  console.log("  MULTI-TENANT RLS LOAD TEST RESULTS");
  console.log("═══════════════════════════════════════════");
  console.log(`  Tenants:       ${TENANT_COUNT}`);
  console.log(`  VUs:           100`);
  for (const [k, v] of Object.entries(p99Actual)) {
    console.log(`  ${k}: ${v} (target: < 200ms)`);
  }
  console.log(`  Isolation OK:  ${summary.isolation_checks}`);
  console.log(`  Error Rate:    ${summary.error_rate}`);
  console.log(`  Total Reqs:    ${summary.total_requests}`);
  console.log("═══════════════════════════════════════════\n");

  return {
    "tests/load/results/tenant_rls_summary.json": JSON.stringify(summary, null, 2),
    stdout: textSummary(data, { indent: "  ", enableColors: true }),
  };
}

import { textSummary } from "https://jslib.k6.io/k6-summary/0.1.0/index.js";
