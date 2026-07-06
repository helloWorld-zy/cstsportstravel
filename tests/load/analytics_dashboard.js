// k6 Load Test: Analytics Dashboard Query Scenario
// Target: 20 concurrent VUs, P99 < 2s (complex aggregation queries)
//
// This script tests the analytics dashboard API endpoints:
//   - GET /api/v1/analytics/sales/dashboard     — sales overview with charts
//   - GET /api/v1/analytics/sales/hot-products   — hot products ranking
//   - GET /api/v1/analytics/funnel               — conversion funnel
//   - GET /api/v1/analytics/users/dashboard      — user analytics
//   - GET /api/v1/analytics/users/rfm            — RFM analysis
//   - GET /api/v1/analytics/finance/revenue-report — revenue report
//   - GET /api/v1/analytics/finance/gross-profit — gross profit analysis
//
// Run: k6 run --env BASE_URL=http://localhost:8080 --env AUTH_TOKEN=xxx tests/load/analytics_dashboard.js

import http from "k6/http";
import { check, sleep } from "k6";
import { Rate, Trend, Counter } from "k6/metrics";

// ── Custom Metrics ────────────────────────────────────────────────────────
const salesDashboardLatency = new Trend("sales_dashboard_latency", true);
const hotProductsLatency = new Trend("hot_products_latency", true);
const funnelLatency = new Trend("funnel_latency", true);
const userDashboardLatency = new Trend("user_dashboard_latency", true);
const rfmLatency = new Trend("rfm_latency", true);
const revenueReportLatency = new Trend("revenue_report_latency", true);
const grossProfitLatency = new Trend("gross_profit_latency", true);
const errorRate = new Rate("errors");

// ── Configuration ─────────────────────────────────────────────────────────
const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";
const AUTH_TOKEN = __ENV.AUTH_TOKEN || "test-admin-token";

// Date ranges for analytics queries
const DATE_RANGES = [
  { from: "2026-06-01", to: "2026-06-30" },
  { from: "2026-05-01", to: "2026-05-31" },
  { from: "2026-04-01", to: "2026-04-30" },
  { from: "2026-01-01", to: "2026-06-30" },
];

const GRANULARITIES = ["day", "week", "month"];
const DIMENSIONS = ["product_type", "destination", "supplier", "channel"];

export const options = {
  scenarios: {
    // 20 VUs — dashboard queries are admin-only, lower concurrency
    analytics_dashboard: {
      executor: "ramping-vus",
      startVUs: 0,
      stages: [
        { duration: "15s", target: 20 },   // ramp up
        { duration: "2m", target: 20 },    // sustain
        { duration: "15s", target: 0 },    // ramp down
      ],
      gracefulRampDown: "10s",
    },
  },
  thresholds: {
    // All dashboard queries P99 < 2s
    sales_dashboard_latency: ["p(99)<2000"],
    hot_products_latency: ["p(99)<2000"],
    funnel_latency: ["p(99)<2000"],
    user_dashboard_latency: ["p(99)<2000"],
    rfm_latency: ["p(99)<2000"],
    revenue_report_latency: ["p(99)<2000"],
    gross_profit_latency: ["p(99)<2000"],
    // Error rate < 1%
    errors: ["rate<0.01"],
    http_req_duration: ["p(99)<2000"],
  },
};

// ── Helper Functions ──────────────────────────────────────────────────────

function randomChoice(arr) {
  return arr[Math.floor(Math.random() * arr.length)];
}

function authHeaders() {
  return {
    "Content-Type": "application/json",
    Authorization: `Bearer ${AUTH_TOKEN}`,
  };
}

function randomDateRange() {
  return randomChoice(DATE_RANGES);
}

// ── Analytics Endpoints ───────────────────────────────────────────────────
// Weighted distribution mirrors real admin dashboard usage:
//   Sales dashboard 30%, Hot products 15%, Funnel 10%,
//   User dashboard 15%, RFM 10%, Revenue 10%, Gross profit 10%

export default function () {
  const rand = Math.random();
  const headers = authHeaders();
  const dateRange = randomDateRange();

  if (rand < 0.30) {
    // ── Sales Dashboard (30%) ───────────────────────────────────────────
    const granularity = randomChoice(GRANULARITIES);
    const url = `${BASE_URL}/api/v1/analytics/sales/dashboard?date_from=${dateRange.from}&date_to=${dateRange.to}&granularity=${granularity}`;

    const res = http.get(url, {
      headers,
      tags: { name: "analytics_sales_dashboard" },
      timeout: "10s",
    });

    salesDashboardLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "sales dashboard status 200": (r) => r.status === 200,
      "sales dashboard latency < 2s": (r) => r.timings.duration < 2000,
    });
  } else if (rand < 0.45) {
    // ── Hot Products (15%) ─────────────────────────────────────────────
    const days = randomChoice([7, 14, 30]);
    const url = `${BASE_URL}/api/v1/analytics/sales/hot-products?days=${days}&limit=10`;

    const res = http.get(url, {
      headers,
      tags: { name: "analytics_hot_products" },
      timeout: "10s",
    });

    hotProductsLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "hot products status 200": (r) => r.status === 200,
      "hot products latency < 2s": (r) => r.timings.duration < 2000,
    });
  } else if (rand < 0.55) {
    // ── Funnel (10%) ───────────────────────────────────────────────────
    const channel = randomChoice(["web", "miniprogram", "all"]);
    const url = `${BASE_URL}/api/v1/analytics/funnel?date_from=${dateRange.from}&date_to=${dateRange.to}&channel=${channel}`;

    const res = http.get(url, {
      headers,
      tags: { name: "analytics_funnel" },
      timeout: "10s",
    });

    funnelLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "funnel status 200": (r) => r.status === 200,
      "funnel latency < 2s": (r) => r.timings.duration < 2000,
    });
  } else if (rand < 0.70) {
    // ── User Dashboard (15%) ───────────────────────────────────────────
    const url = `${BASE_URL}/api/v1/analytics/users/dashboard?date_from=${dateRange.from}&date_to=${dateRange.to}`;

    const res = http.get(url, {
      headers,
      tags: { name: "analytics_user_dashboard" },
      timeout: "10s",
    });

    userDashboardLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "user dashboard status 200": (r) => r.status === 200,
      "user dashboard latency < 2s": (r) => r.timings.duration < 2000,
    });
  } else if (rand < 0.80) {
    // ── RFM Analysis (10%) ─────────────────────────────────────────────
    const url = `${BASE_URL}/api/v1/analytics/users/rfm`;

    const res = http.get(url, {
      headers,
      tags: { name: "analytics_rfm" },
      timeout: "15s",
    });

    rfmLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "rfm status 200": (r) => r.status === 200,
      "rfm latency < 2s": (r) => r.timings.duration < 2000,
    });
  } else if (rand < 0.90) {
    // ── Revenue Report (10%) ───────────────────────────────────────────
    const reportType = randomChoice(["daily", "weekly", "monthly"]);
    const url = `${BASE_URL}/api/v1/analytics/finance/revenue-report?date_from=${dateRange.from}&date_to=${dateRange.to}&report_type=${reportType}`;

    const res = http.get(url, {
      headers,
      tags: { name: "analytics_revenue_report" },
      timeout: "10s",
    });

    revenueReportLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "revenue report status 200": (r) => r.status === 200,
      "revenue report latency < 2s": (r) => r.timings.duration < 2000,
    });
  } else {
    // ── Gross Profit (10%) ─────────────────────────────────────────────
    const dimension = randomChoice(DIMENSIONS);
    const url = `${BASE_URL}/api/v1/analytics/finance/gross-profit?date_from=${dateRange.from}&date_to=${dateRange.to}&dimension=${dimension}`;

    const res = http.get(url, {
      headers,
      tags: { name: "analytics_gross_profit" },
      timeout: "10s",
    });

    grossProfitLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "gross profit status 200": (r) => r.status === 200,
      "gross profit latency < 2s": (r) => r.timings.duration < 2000,
    });
  }

  // Admin users check dashboards every 30-60 seconds
  sleep(randomInt(30, 60) / 10);
}

// ── Summary Handler ───────────────────────────────────────────────────────
export function handleSummary(data) {
  const metrics = [
    "sales_dashboard_latency",
    "hot_products_latency",
    "funnel_latency",
    "user_dashboard_latency",
    "rfm_latency",
    "revenue_report_latency",
    "gross_profit_latency",
  ];

  const p99Actual = {};
  for (const m of metrics) {
    p99Actual[m] = data.metrics[m]
      ? `${data.metrics[m].values["p(99)"]}ms`
      : "N/A";
  }

  const summary = {
    scenario: "Analytics Dashboard",
    target_vus: 20,
    p99_target: "< 2000ms",
    p99_actual: p99Actual,
    error_rate: data.metrics.errors
      ? `${(data.metrics.errors.values.rate * 100).toFixed(2)}%`
      : "N/A",
    total_requests: data.metrics.http_reqs
      ? data.metrics.http_reqs.values.count
      : 0,
  };

  console.log("\n═══════════════════════════════════════════");
  console.log("  ANALYTICS DASHBOARD LOAD TEST RESULTS");
  console.log("═══════════════════════════════════════════");
  for (const [k, v] of Object.entries(p99Actual)) {
    console.log(`  ${k}: ${v} (target: < 2000ms)`);
  }
  console.log(`  Error Rate:    ${summary.error_rate}`);
  console.log(`  Total Reqs:    ${summary.total_requests}`);
  console.log("═══════════════════════════════════════════\n");

  return {
    "tests/load/results/analytics_dashboard_summary.json": JSON.stringify(summary, null, 2),
    stdout: textSummary(data, { indent: "  ", enableColors: true }),
  };
}

import { textSummary } from "https://jslib.k6.io/k6-summary/0.1.0/index.js";
