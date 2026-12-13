import wt from "k6/x/webtransport";

const url = __ENV.WT_URL || "https://127.0.0.1:8443/webtransport";

export default function () {
  try {
    let data = [0, 1, 2, 3, 4];

    wt.connect(url);

    wt.sendDatagram(data);

    const response = wt.receiveDatagram();
    // handle response
  } catch (e) {
    console.error("WebTransport error:", e);
    throw e;
  }
}
