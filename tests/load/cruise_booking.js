// k6 Load Test: Cruise Booking Scenario
// Target: 50 concurrent VUs, P99 < 1s (includes inventory pre-deduction)
//
// This script tests the cruise booking flow:
//   1. GET  /api/v1/cruise/search          — find available sailings
//   2. GET  /api/v1/cruise/price-calc      — calculate total price
//   3. POST /api/v1/cruise/cabin-inventory/reserve — reserve inventory (pre-deduction)
//   4. POST /api/v1/cruise/orders          — create order
//   5. POST /api/v1/cruise/cabin-inventory/release  — release on failure
//
// Run: k6 run --env BASE_URL=http://localhost:8080 tests/load/cruise_booking.js

import http from "k6/http";
import { check, sleep, group } from "k6";
import { Rate, Trend, Counter } from "k6/metrics";

// ── Custom Metrics ────────────────────────────────────────────────────────
const bookingFlowLatency = new Trend("booking_flow_latency", true);
const reserveLatency = new Trend("reserve_latency", true);
const orderLatency = new Trend("order_latency", true);
const errorRate = new Rate("errors");
const bookingSuccess = new Counter("booking_success");
const bookingFailure = new Counter("booking_failure");
const inventoryConflict = new Counter("inventory_conflict");

// ── Configuration ─────────────────────────────────────────────────────────
const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";

// Test data
const SAILING_IDS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];
const CABIN_CATEGORY_IDS = [1, 2, 3, 4]; // interior, oceanview, balcony, suite
const GUEST_NAMES = ["张三", "李四", "王五", "赵六", "孙七", "周八"];

export const options = {
  scenarios: {
    // 50 VUs sustained for 2 minutes — booking is write-heavy
    cruise_booking: {
      executor: "ramping-vus",
      startVUs: 0,
      stages: [
        { duration: "20s", target: 50 },   // ramp up
        { duration: "2m", target: 50 },    // sustain peak
        { duration: "20s", target: 0 },    // ramp down
      ],
      gracefulRampDown: "10s",
    },
  },
  thresholds: {
    // Full booking flow P99 < 1s
    booking_flow_latency: ["p(99)<1000"],
    // Reserve (pre-deduction) P99 < 200ms
    reserve_latency: ["p(99)<200"],
    // Order creation P99 < 500ms
    order_latency: ["p(99)<500"],
    // Error rate < 2% (higher tolerance due to concurrent inventory contention)
    errors: ["rate<0.02"],
    http_req_duration: ["p(99)<1000"],
  },
};

// ── Helper Functions ──────────────────────────────────────────────────────

function randomChoice(arr) {
  return arr[Math.floor(Math.random() * arr.length)];
}

function randomInt(min, max) {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

function randomPhone() {
  const prefixes = ["138", "139", "150", "151", "186", "188"];
  return randomChoice(prefixes) + String(randomInt(10000000, 99999999));
}

function generateGuestInfo(count) {
  const guests = [];
  for (let i = 0; i < count; i++) {
    guests.push({
      name: randomChoice(GUEST_NAMES) + String(randomInt(1, 99)),
      id_type: "id_card",
      id_number: String(randomInt(10000000000000000, 99999999999999999)),
      phone: randomPhone(),
      guest_ordinal: i + 1,
    });
  }
  return guests;
}

// ── Main Booking Flow ─────────────────────────────────────────────────────

export default function () {
  const flowStart = Date.now();
  let flowSuccess = false;

  group("booking_flow", function () {
    // Step 1: Search for available sailings
    const searchRes = http.get(
      `${BASE_URL}/api/v1/cruise/search?destination=日本&page=1&page_size=5`,
      {
        headers: { "Content-Type": "application/json" },
        tags: { name: "booking_search" },
        timeout: "5s",
      }
    );

    if (searchRes.status !== 200) {
      errorRate.add(true);
      return;
    }

    const sailingId = randomChoice(SAILING_IDS);
    const categoryId = randomChoice(CABIN_CATEGORY_IDS);
    const guestCount = randomInt(1, 4);

    // Step 2: Calculate price
    const priceRes = http.get(
      `${BASE_URL}/api/v1/cruise/price-calc?sailing_id=${sailingId}&cabin_category_id=${categoryId}&guests=${guestCount}`,
      {
        headers: { "Content-Type": "application/json" },
        tags: { name: "booking_price_calc" },
        timeout: "5s",
      }
    );

    if (priceRes.status !== 200) {
      errorRate.add(true);
      return;
    }

    // Step 3: Reserve inventory (pre-deduction)
    const reservePayload = JSON.stringify({
      sailing_id: sailingId,
      cabin_category_id: categoryId,
      quantity: 1,
      hold_minutes: 15,
    });

    const reserveStart = Date.now();
    const reserveRes = http.post(
      `${BASE_URL}/api/v1/cruise/cabin-inventory/reserve`,
      reservePayload,
      {
        headers: {
          "Content-Type": "application/json",
          "Idempotency-Key": `reserve-${__VU}-${__ITER}-${Date.now()}`,
        },
        tags: { name: "booking_reserve" },
        timeout: "10s",
      }
    );
    reserveLatency.add(Date.now() - reserveStart);

    if (reserveRes.status === 409) {
      // Inventory conflict — expected under high concurrency
      inventoryConflict.add(1);
      errorRate.add(false); // Not a system error
      return;
    }

    if (reserveRes.status !== 200 && reserveRes.status !== 201) {
      errorRate.add(true);
      bookingFailure.add(1);
      return;
    }

    // Extract reservation token
    let reservationToken = "";
    try {
      const body = JSON.parse(reserveRes.body);
      reservationToken = body.data ? body.data.reservation_token : "";
    } catch {
      // Fallback
    }

    if (!reservationToken) {
      errorRate.add(true);
      bookingFailure.add(1);
      return;
    }

    // Step 4: Create order
    const orderPayload = JSON.stringify({
      sailing_id: sailingId,
      cabin_category_id: categoryId,
      reservation_token: reservationToken,
      guest_count: guestCount,
      guests: generateGuestInfo(guestCount),
      contact: {
        name: "测试用户",
        phone: randomPhone(),
        email: "test@example.com",
      },
      remark: "k6 load test order",
    });

    const orderStart = Date.now();
    const orderRes = http.post(
      `${BASE_URL}/api/v1/cruise/orders`,
      orderPayload,
      {
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer test-token-${__VU}`,
          "Idempotency-Key": `order-${__VU}-${__ITER}-${Date.now()}`,
        },
        tags: { name: "booking_order" },
        timeout: "15s",
      }
    );
    orderLatency.add(Date.now() - orderStart);

    if (orderRes.status === 200 || orderRes.status === 201) {
      flowSuccess = true;
      bookingSuccess.add(1);
    } else {
      bookingFailure.add(1);
      // Release inventory on failure
      if (reservationToken) {
        http.post(
          `${BASE_URL}/api/v1/cruise/cabin-inventory/release`,
          JSON.stringify({ reservation_token: reservationToken }),
          {
            headers: { "Content-Type": "application/json" },
            tags: { name: "booking_release" },
            timeout: "5s",
          }
        );
      }
    }

    errorRate.add(!flowSuccess);
  });

  bookingFlowLatency.add(Date.now() - flowStart);

  // Simulate user think time
  sleep(randomInt(2, 5));
}

// ── Summary Handler ───────────────────────────────────────────────────────
export function handleSummary(data) {
  const flowP99 = data.metrics.booking_flow_latency
    ? data.metrics.booking_flow_latency.values["p(99)"]
    : "N/A";
  const reserveP99 = data.metrics.reserve_latency
    ? data.metrics.reserve_latency.values["p(99)"]
    : "N/A";
  const orderP99 = data.metrics.order_latency
    ? data.metrics.order_latency.values["p(99)"]
    : "N/A";

  const summary = {
    scenario: "Cruise Booking",
    target_vus: 50,
    p99_targets: {
      booking_flow: "< 1000ms",
      reserve: "< 200ms",
      order: "< 500ms",
    },
    p99_actual: {
      booking_flow: `${flowP99}ms`,
      reserve: `${reserveP99}ms`,
      order: `${orderP99}ms`,
    },
    counters: {
      booking_success: data.metrics.booking_success
        ? data.metrics.booking_success.values.count
        : 0,
      booking_failure: data.metrics.booking_failure
        ? data.metrics.booking_failure.values.count
        : 0,
      inventory_conflict: data.metrics.inventory_conflict
        ? data.metrics.inventory_conflict.values.count
        : 0,
    },
    error_rate: data.metrics.errors
      ? `${(data.metrics.errors.values.rate * 100).toFixed(2)}%`
      : "N/A",
  };

  console.log("\n═══════════════════════════════════════════");
  console.log("  CRUISE BOOKING LOAD TEST RESULTS");
  console.log("═══════════════════════════════════════════");
  console.log(`  Booking Flow P99: ${summary.p99_actual.booking_flow} (target: ${summary.p99_targets.booking_flow})`);
  console.log(`  Reserve P99:      ${summary.p99_actual.reserve} (target: ${summary.p99_targets.reserve})`);
  console.log(`  Order P99:        ${summary.p99_actual.order} (target: ${summary.p99_targets.order})`);
  console.log(`  Success:          ${summary.counters.booking_success}`);
  console.log(`  Failure:          ${summary.counters.booking_failure}`);
  console.log(`  Inv Conflicts:    ${summary.counters.inventory_conflict}`);
  console.log(`  Error Rate:       ${summary.error_rate}`);
  console.log("═══════════════════════════════════════════\n");

  return {
    "tests/load/results/cruise_booking_summary.json": JSON.stringify(summary, null, 2),
    stdout: textSummary(data, { indent: "  ", enableColors: true }),
  };
}

import { textSummary } from "https://jslib.k6.io/k6-summary/0.1.0/index.js";
