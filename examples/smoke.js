import { check } from "k6";
import wt from "k6/x/webtransport";

const url = __ENV.WT_URL || "https://127.0.0.1:8443/webtransport";

export const options = {
  thresholds: {
    checks: ["rate==1"],
    webtransport_errors: ["count==0"],
  },
};

export default function () {
  wt.connect(url);

  const data = [104, 101, 108, 108, 111];
  wt.openStream();
  wt.write(data);
  wt.closeWrite();
  check(wt.readAll(), {
    "stream echo matches sent data": (r) =>
      JSON.stringify(Array.from(r)) === JSON.stringify(data),
  });

  wt.sendDatagram([1, 2, 3]);
  check(wt.receiveDatagram(), {
    "datagram echo matches sent data": (r) =>
      JSON.stringify(Array.from(r)) === JSON.stringify([1, 2, 3]),
  });

  wt.close();
}
