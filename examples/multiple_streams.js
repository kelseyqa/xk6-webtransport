import wt from "k6/x/webtransport";

const url = __ENV.WT_URL || "https://127.0.0.1:8443/webtransport";

export default function () {
  try {
    const data = [0, 1, 2, 3, 4];

    wt.connect(url);

    const streamOneid = wt.openStream();
    wt.write(data);

    const streamTwoid = wt.openStream();
    wt.write(data);

    wt.setActiveStream(streamOneid);
    wt.write(data);

    wt.close();
  } catch (e) {
    console.error("WebTransport error:", e);
    throw e;
  }
}
