import wt from "k6/x/webtransport";

const url = __ENV.WT_URL || "https://127.0.0.1:8443/webtransport";

export default function () {
  try {
    const data = [104, 101, 108, 108, 111];

    wt.connect(url);
    wt.openStream();

    wt.write(data);
    wt.closeWrite();

    const response = wt.readAll();
    // handle response

    wt.close();
  } catch (e) {
    console.error("WebTransport error:", e);
    throw e;
  }
}
