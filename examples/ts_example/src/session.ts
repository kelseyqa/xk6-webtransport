import wt from "k6/x/webtransport";
import { Counter, Trend } from "k6/metrics";
import { WeightedMessage } from "./config";

export const initialConnections = new Counter("wt_initial_connections");
export const reconnects = new Counter("wt_session_reconnects");
export const sentTotal = new Counter("wt_sent_total");
export const operationDuration = new Trend("wt_operation_duration_ms", true);

export const sentByType: Record<WeightedMessage["name"], Counter> = {
  heartbeat: new Counter("wt_sent_heartbeat"),
  get_data: new Counter("wt_sent_get_data"),
  put_data: new Counter("wt_sent_put_data"),
  delete_stale_item: new Counter("wt_sent_delete_stale_item"),
};

export function recordSent(msg: WeightedMessage): void {
  sentTotal.add(1, { message: msg.name, op: msg.op });
  sentByType[msg.name].add(1);
}

export class SessionClient {
  private readonly url: string;
  private readonly persistent: boolean;
  private connected = false;
  private hasConnectedOnce = false;

  constructor(url: string, persistent: boolean) {
    this.url = url;
    this.persistent = persistent;
  }

  private ensureConnected(): void {
    if (this.persistent && this.connected) {
      return;
    }

    wt.connect(this.url);
    this.connected = true;

    if (!this.hasConnectedOnce) {
      initialConnections.add(1, { vu: String(__VU) });
      this.hasConnectedOnce = true;
    } else {
      reconnects.add(1, { vu: String(__VU) });
    }
  }

  public reset(): void {
    if (!this.connected) {
      return;
    }
    try {
      wt.close();
    } catch {
      // Ignore close failures on broken sessions
    } finally {
      this.connected = false;
    }
  }

  public afterIteration(): void {
    if (!this.persistent) {
      this.reset();
    }
  }

  public sendAndRead(msg: WeightedMessage, payloadBytes: number[]): number[] {
    this.ensureConnected();

    const streamId = wt.openStream();
    wt.setActiveStream(streamId);
    wt.write(payloadBytes);
    recordSent(msg);

    return wt.readFull(payloadBytes.length);
  }
}
