// k6 Load Test: Cruise Search Scenario
// Target: 100 concurrent VUs, P99 < 50ms (Meilisearch baseline)
//
// This script tests the C-end cruise search API endpoints:
//   - GET /api/v1/cruise/search       — full-text search with filters
//   - GET /api/v1/cruise/calendar      — price calendar for a sailing
//   - GET /api/v1/cruise/ships/:id/detail — ship detail with cabin comparison
//
// Run: k6 run --env BASE_URL=http://localhost:8080 tests/load/cruise_search.js

import http from "k6/http";
import { check, sleep } from "k6";
import { Rate, Trend, Counter } from "k6/metrics";

// ── Custom Metrics ────────────────────────────────────────────────────────
const searchLatency = new Trend("search_latency", true);
const calendarLatency = new Trend("calendar_latency", true);
const detailLatency = new Trend("detail_latency", true);
const errorRate = new Rate("errors");
const searchOK = new Counter("search_ok");

// ── Configuration ─────────────────────────────────────────────────────────
const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";

// Test data — these IDs should exist in the test database
const SHIP_IDS = [1, 2, 3, 4, 5];
const SAILING_IDS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];
const DESTINATIONS = ["日本", "东南亚", "地中海", "阿拉斯加", "加勒比"];
const DEPARTURE_PORTS = ["上海", "天津", "深圳", "广州"];

export const options = {
  scenarios: {
    // Ramp up to 100 VUs over 30s, sustain for 2min, ramp down
    cruise_search: {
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
    // P99 search latency must be under 50ms (Meilisearch baseline)
    search_latency: ["p(99)<50"],
    // Calendar and detail can be slightly higher (DB queries)
    calendar_latency: ["p(99)<100"],
    detail_latency: ["p(99)<100"],
    // Error rate must stay under 1%
    errors: ["rate<0.01"],
    // HTTP request duration — overall P99 < 200ms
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

function buildSearchParams() {
  const params = {};
  const dest = randomChoice(DESTINATIONS);
  const port = randomChoice(DEPARTURE_PORTS);
  const month = randomChoice(["2026-07", "2026-08", "2026-09", "2026-10"]);

  params.destination = dest;
  params.departure_port = port;
  params.month = month;
  params.page = 1;
  params.page_size = randomChoice([10, 20]);

  // Randomly add optional filters
  if (Math.random() > 0.5) {
    params.cabin_type = randomChoice(["interior", "oceanview", "balcony", "suite"]);
  }
  if (Math.random() > 0.7) {
    params.min_price = randomInt(2000, 5000);
    params.max_price = randomInt(8000, 20000);
  }

  return params;
}

// ── Scenario Weights ──────────────────────────────────────────────────────
// 70% search, 20% calendar, 10% detail — mirrors real traffic distribution

export default function () {
  const rand = Math.random();

  if (rand < 0.70) {
    // ── Search Request (70% of traffic) ──────────────────────────────────
    const params = buildSearchParams();
    const queryString = Object.entries(params)
      .map(([k, v]) => `${k}=${encodeURIComponent(v)}`)
      .join("&");

    const url = `${BASE_URL}/api/v1/cruise/search?${queryString}`;
    const res = http.get(url, {
      headers: { "Content-Type": "application/json" },
      tags: { name: "cruise_search" },
      timeout: "5s",
    });

    searchLatency.add(res.timings.duration);
    const ok = res.status === 200;
    errorRate.add(!ok);
    if (ok) searchOK.add(1);

    check(res, {
      "search status 200": (r) => r.status === 200,
      "search has results": (r) => {
        if (r.status !== 200) return false;
        try {
          const body = JSON.parse(r.body);
          return body.data !== undefined;
        } catch {
          return false;
        }
      },
      "search latency < 50ms": (r) => r.timings.duration < 50,
    });
  } else if (rand < 0.90) {
    // ── Calendar Request (20% of traffic) ────────────────────────────────
    const sailingId = randomChoice(SAILING_IDS);
    const url = `${BASE_URL}/api/v1/cruise/calendar?sailing_id=${sailingId}&month=${randomChoice(["2026-07", "2026-08"])}`;

    const res = http.get(url, {
      headers: { "Content-Type": "application/json" },
      tags: { name: "cruise_calendar" },
      timeout: "5s",
    });

    calendarLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "calendar status 200": (r) => r.status === 200,
      "calendar latency < 100ms": (r) => r.timings.duration < 100,
    });
  } else {
    // ── Ship Detail Request (10% of traffic) ─────────────────────────────
    const shipId = randomChoice(SHIP_IDS);
    const url = `${BASE_URL}/api/v1/cruise/ships/${shipId}/detail`;

    const res = http.get(url, {
      headers: { "Content-Type": "application/json" },
      tags: { name: "cruise_detail" },
      timeout: "5s",
    });

    detailLatency.add(res.timings.duration);
    errorRate.add(res.status !== 200);

    check(res, {
      "detail status 200": (r) => r.status === 200,
      "detail has ship info": (r) => {
        if (r.status !== 200) return false;
        try {
          const body = JSON.parse(r.body);
          return body.data && body.data.ship !== undefined;
        } catch {
          return false;
        }
      },
      "detail latency < 100ms": (r) => r.timings.duration < 100,
    });
  }

  // Simulate realistic user think time (1-3 seconds)
  sleep(randomInt(1, 30) / 10);
}

// ── Summary Handler ───────────────────────────────────────────────────────
export function handleSummary(data) {
  const searchP99 = data.metrics.search_latency
    ? data.metrics.search_latency.values["p(99)"]
    : "N/A";
  const calendarP99 = data.metrics.calendar_latency
    ? data.metrics.calendar_latency.values["p(99)"]
    : "N/A";
  const detailP99 = data.metrics.detail_latency
    ? data.metrics.detail_latency.values["p(99)"]
    : "N/A";

  const summary = {
    scenario: "Cruise Search",
    target_vus: 100,
    p99_targets: {
      search: "< 50ms",
      calendar: "< 100ms",
      detail: "< 100ms",
    },
    p99_actual: {
      search: `${searchP99}ms`,
      calendar: `${calendarP99}ms`,
      detail: `${detailP99}ms`,
    },
    http_req_duration_p99: data.metrics.http_req_duration
      ? `${data.metrics.http_req_duration.values["p(99)"]}ms`
      : "N/A",
    error_rate: data.metrics.errors
      ? `${(data.metrics.errors.values.rate * 100).toFixed(2)}%`
      : "N/A",
    total_requests: data.metrics.http_reqs
      ? data.metrics.http_reqs.values.count
      : 0,
  };

  console.log("\n═══════════════════════════════════════════");
  console.log("  CRUISE SEARCH LOAD TEST RESULTS");
  console.log("═══════════════════════════════════════════");
  console.log(`  Search P99:    ${summary.p99_actual.search} (target: ${summary.p99_targets.search})`);
  console.log(`  Calendar P99:  ${summary.p99_actual.calendar} (target: ${summary.p99_targets.calendar})`);
  console.log(`  Detail P99:    ${summary.p99_actual.detail} (target: ${summary.p99_targets.detail})`);
  console.log(`  Overall P99:   ${summary.http_req_duration_p99}`);
  console.log(`  Error Rate:    ${summary.error_rate}`);
  console.log(`  Total Reqs:    ${summary.total_requests}`);
  console.log("═══════════════════════════════════════════\n");

  return {
    "tests/load/results/cruise_search_summary.json": JSON.stringify(summary, null, 2),
    stdout: textSummary(data, { indent: "  ", enableColors: true }),
  };
}

// Import k6 text summary helper
import { textSummary } from "https://jslib.k6.io/k6-summary/0.1.0/index.js";
