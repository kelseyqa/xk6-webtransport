import { Options } from "k6/options";

/**
 * Ramping scenario with specified rps arrival rate
 *
 * Scales up to 10rps, 50rps, 100rps, and back down to 10rps over a 70s scenario.
 * */
export const k6Options: Options = {
  scenarios: {
    weighted_wt_ramp: {
      executor: "ramping-arrival-rate",
      startRate: 10,
      timeUnit: "1s",
      preAllocatedVUs: 5,
      maxVUs: 100,
      gracefulStop: "30s",
      stages: [
        { duration: "10s", target: 10 },
        { duration: "20s", target: 50 },
        { duration: "20s", target: 50 },
        { duration: "10s", target: 100 },
        { duration: "10s", target: 10 },
      ],
    },
  },
  thresholds: {
    checks: ["rate>0.99"],
    dropped_iterations: ["count==0"],
    wt_session_reconnects: ["rate<1", "count<60"],
    wt_operation_duration_ms: ["p(95)<500"],
  },
  insecureSkipTLSVerify: true,
};

export interface WeightedMessage {
  name: "heartbeat" | "get_data" | "put_data" | "delete_stale_item";
  weight: number;
  op: string;
  buildPayload: () => Record<string, string | number | boolean>;
}

/**
 * Test messages with mock payloads.
 *
 * Weights represent share of load in percent */
export const MESSAGES: WeightedMessage[] = [
  {
    name: "heartbeat",
    weight: 88,
    op: "heartbeat",
    buildPayload: () => ({ ts: Date.now() }),
  },
  {
    name: "get_data",
    weight: 8,
    op: "get",
    buildPayload: () => ({ resource: "items" }),
  },
  {
    name: "put_data",
    weight: 3,
    op: "put",
    buildPayload: () => ({ id: 42, status: "updated" }),
  },
  {
    name: "delete_stale_item",
    weight: 1,
    op: "delete",
    buildPayload: () => ({ id: 42 }),
  },
];

export const TOTAL_WEIGHT = MESSAGES.reduce((acc, m) => acc + m.weight, 0);

const CUMULATIVE_WEIGHTS: number[] = MESSAGES.reduce<number[]>((acc, m) => {
  const next = (acc.length > 0 ? acc[acc.length - 1] : 0) + m.weight;
  acc.push(next);
  return acc;
}, []);

/** Pseudorandom selection of messages given by weights */
export function pickWeightedMessage(): WeightedMessage {
  const roll = Math.random() * TOTAL_WEIGHT;
  const idx = CUMULATIVE_WEIGHTS.findIndex((upper) => roll < upper);
  return idx >= 0 ? MESSAGES[idx] : MESSAGES[MESSAGES.length - 1];
}

export function encodeJsonBytes(obj: Record<string, unknown>): number[] {
  const json = JSON.stringify(obj);
  return Array.from(
    { length: json.length },
    (_, i) => json.charCodeAt(i) & 0xff,
  );
}

export function decodeBytesToString(bytes: number[]): string {
  return bytes.map((b) => String.fromCharCode(b)).join("");
}

export function bytesMatch(actual: number[], expected: number[]): boolean {
  return (
    actual.length === expected.length &&
    actual.every((byte, idx) => byte === expected[idx])
  );
}
