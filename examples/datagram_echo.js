import { check } from "k6";
import wt from "k6/x/webtransport";

const url = __ENV.WT_URL || "https://127.0.0.1:8443/webtransport";

export default function () {
  try {
    wt.connect(url);

    const msg = [116, 101, 115, 116];
    wt.sendDatagram(msg);

    const response = wt.receiveDatagram();

    check(response, {
      "datagram echo matches sent data": (r) =>
        JSON.stringify(r) === JSON.stringify(msg),
    });

    wt.close();
  } catch (e) {
    console.error("WebTransport error:", e);
    throw e;
  }
}
