import { check } from "k6";
import wt from "k6/x/webtransport";

const url = __ENV.WT_URL || "https://127.0.0.1:8443/webtransport";

export default function () {
  try {
    wt.connect(url);

    const streamId = wt.openStream();
    const data = [104, 101, 108, 108, 111];

    wt.write(data);
    const response = wt.readFull(data.length);

    check(response, {
      "stream echo matches sent data": (r) =>
        JSON.stringify(r) === JSON.stringify(data),
    });

    wt.close();
  } catch (e) {
    console.error("WebTransport error:", e);
    throw e;
  }
}
