import { check } from "k6";
import { textSummary } from "https://jslib.k6.io/k6-summary/0.0.2/index.js";
import {
  bytesMatch,
  decodeBytesToString,
  encodeJsonBytes,
  k6Options,
  MESSAGES,
  pickWeightedMessage,
  TOTAL_WEIGHT,
} from "./config";
import { operationDuration, SessionClient } from "./session";

export const options = k6Options;

const wtUrl = __ENV.WT_URL || "https://localhost:443/webtransport";
const persistentSession = __ENV.PERSISTENT_SESSION !== "false";
const client = new SessionClient(wtUrl, persistentSession);

interface SummaryData {
  metrics?: Record<string, { values?: { count?: number } }>;
}

export function handleSummary(data: SummaryData): Record<string, string> {
  const base = textSummary(data as never, { indent: " ", enableColors: true });
  const total = data.metrics?.wt_sent_total?.values?.count ?? 0;

  const lines = ["", "  WEIGHTED TRAFFIC SHARE (ACTUAL VS TARGET)", ""];

  for (const msg of MESSAGES) {
    const count = data.metrics?.[`wt_sent_${msg.name}`]?.values?.count ?? 0;
    const actualPct = total > 0 ? ((count / total) * 100).toFixed(2) : "0.00";
    const targetPct = ((msg.weight / TOTAL_WEIGHT) * 100).toFixed(2);
    const label = msg.name.padEnd(20, ".");

    lines.push(
      `    ${label}: actual=${actualPct}%  target=${targetPct}% (weight=${msg.weight})`,
    );
  }

  lines.push("");

  return {
    stdout: `${base}\n${lines.join("\n")}\n`,
  };
}

export default function (): void {
  const chosen = pickWeightedMessage();
  const envelope = { op: chosen.op, ...chosen.buildPayload() };
  const payloadBytes = encodeJsonBytes(envelope);

  const startedAt = Date.now();
  let responseBytes: number[] | null = null;
  let transportOk = false;

  try {
    responseBytes = client.sendAndRead(chosen, payloadBytes);
    transportOk = Array.isArray(responseBytes);
  } catch {
    client.reset();
    try {
      responseBytes = client.sendAndRead(chosen, payloadBytes);
      transportOk = Array.isArray(responseBytes);
    } catch (err) {
      client.reset();
      console.error(`WebTransport failed (${chosen.name}):`, err);
      transportOk = false;
    }
  } finally {
    client.afterIteration();
  }

  operationDuration.add(Date.now() - startedAt, { message: chosen.name });

  const echoOk =
    transportOk &&
    responseBytes !== null &&
    bytesMatch(responseBytes, payloadBytes);

  let jsonOk = false;
  if (echoOk && responseBytes !== null) {
    try {
      const parsed = JSON.parse(decodeBytesToString(responseBytes)) as {
        op?: string;
      };
      jsonOk = parsed.op === chosen.op;
    } catch {
      jsonOk = false;
    }
  }

  check(
    { transportOk, echoOk, jsonOk },
    {
      [`${chosen.name} byte echo matches`]: (s) => s.echoOk,
    },
  );
}
