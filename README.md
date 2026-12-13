# xk6-webtransport

![ ](https://github.com/kelseyqa/xk6-webtransport/actions/workflows/test.yaml/badge.svg)

[k6](https://github.com/grafana/k6) extension to use the WebTransport protocol.

Implemented using the [xk6](https://github.com/grafana/xk6) system and [webtransport-go](https://github.com/quic-go/webtransport-go).

## Version

- k6 v2.4.0
- Go 1.26.0
- webtransport-go v0.9.0

Supports:

- bidirectional streams
- datagrams
- promise-based reads (`readAsync`)

## Contents

- [Build](#build)
- [Supported features](#supported-features)
  - [Errors and timeouts](#errors-and-timeouts)
  - [Session methods](#session-methods)
  - [Stream methods](#stream-methods)
  - [Datagram methods](#datagram-methods)
- [Usage example](#usage-example)
- [TypeScript types](#typescript-types)
- [Metrics](#metrics)
- [Testing](#testing)
  - [Test Backend](#test-backend)
  - [Running examples against the test backend](#running-examples-against-the-test-backend)

## Build

To build a `k6` binary with this extension, first ensure you have the prerequisites:

- Go 1.26.0
- Git

Then:

- Install `xk6`:

```shell
go install go.k6.io/xk6/cmd/xk6@latest
```

- Build the binary:

```shell
xk6 build v2.4.0 --with github.com/kelseyqa/xk6-webtransport=.
```

## Supported features

- Sessions
  - Connect
  - Close
- Bidirectional streams
  - Write
  - CloseWrite
  - ReadAll
  - ReadFull
  - ReadAtLeast
  - ReadAsync (promise-based)
  - Multiple streams (OpenStream, SetActiveStream, CloseStream, CloseStreamByID, CloseAllStreams)
- Datagrams
  - SendDatagram
  - ReceiveDatagram

### TLS

Certificate verification follows k6's own settings. To connect to a server with a self-signed certificate, run k6 with `--insecure-skip-tls-verify` (or set `insecureSkipTLSVerify: true` in `options`).

The extension dials with its own QUIC transport, not k6's dialer. k6 network options such as `blockHostnames`, `blacklistIPs`, `hosts` and proxy settings are not applied to WebTransport connections.

### Errors and timeouts

Every method that can fail throws a JavaScript exception, so wrap calls in `try`/`catch` to carry on after a failure. The tables below show the value a call returns in JavaScript. Failures are also counted in `webtransport_errors`.

- Reads, writes and `receiveDatagram()` time out after 10 seconds, and are interrupted when the VU's iteration ends.
- `connect()` times out after 30 seconds.

### Session methods

| Method         | Returns   | Description                                                                                                      |
| -------------- | --------- | ---------------------------------------------------------------------------------------------------------------- |
| `connect(url)` | `boolean` | Opens a session and returns `true`. Closes any session already open on this VU. Not allowed in the init context  |
| `close()`      |           | Closes the session and all its streams, and records `webtransport_session_duration`. Safe to call more than once |

### Stream methods

| Method                                      | Returns                        | Description                                                                                                                            |
| ------------------------------------------- | ------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| `openStream()`                              | `number` (stream ID)           | Opens a new bidirectional stream; it becomes the active stream                                                                         |
| `setActiveStream(id)`                       |                                | Switches the active stream for subsequent `write`/`read` calls; throws on an unknown ID                                                |
| `write(data)`                               | `number` (bytes written)       | Writes bytes to the active stream                                                                                                      |
| `closeWrite()`                              |                                | Closes the send side of the active stream; the server sees EOF and the stream can still be read                                        |
| `readAll()`                                 | `number[]`                     | Reads until the server closes its side of the active stream; call `closeWrite()` first when talking to an echo server                  |
| `readFull(n)`                               | `number[]`                     | Reads exactly `n` bytes from the active stream. Throws if the stream ends first; the bytes already read are discarded                  |
| `readAtLeast(maxReadLength, minReadLength)` | `number[]`                     | Reads up to `max` bytes and at least `min`. Throws if the stream ends before `min` bytes                                               |
| `readAsync(maxReadLength)`                  | `Promise<ArrayBuffer \| null>` | Performs one read of up to `max` bytes without blocking the script. Resolves with `null` at end of stream, rejects on error or timeout |
| `closeStream()`                             |                                | Closes the active stream in both directions. Afterwards there is no active stream; does nothing if there is none                       |
| `closeStreamByID(id)`                       |                                | Closes a stream by ID; throws on an unknown ID                                                                                         |
| `closeAllStreams()`                         |                                | Closes all open streams                                                                                                                |

Notes:

- `write`, `closeWrite` and the read methods need an active stream. `openStream()` and `setActiveStream()` set it.
- Streams are not closed automatically, not even after `readAll()` reaches the end. Close a stream with `closeStream()` or `closeStreamByID()` when you have finished with it. Otherwise it stays open and counted in `webtransport_streams_active` until `close()`.
- `readAsync` resolves with an `ArrayBuffer`, while the other read methods return `number[]`. Do not run several reads on the same stream at the same time.

### Datagram methods

| Method               | Returns    | Description                                                          |
| -------------------- | ---------- | -------------------------------------------------------------------- |
| `sendDatagram(data)` |            | Sends a datagram; throws if it is too large for the connection       |
| `receiveDatagram()`  | `number[]` | Receives the next datagram; throws if none arrives within 10 seconds |

## Usage example

An example of using the extension to create a bidirectional stream. More in [examples](examples).

```javascript
import { check } from "k6";
import wt from "k6/x/webtransport";

export default function () {
  const url = "https://localhost:443/webtransport";
  wt.connect(url);

  const streamId = wt.openStream();
  const data = [104, 101, 108, 108, 111];
  wt.write(data);
  wt.closeWrite();

  const response = wt.readAll();
  check(response, {
    "stream echo matches sent data": (r) =>
      JSON.stringify(Array.from(r)) === JSON.stringify(data),
  });

  wt.close();
}
```

Reading without blocking, with `readAsync`:

```javascript
import wt from "k6/x/webtransport";

export default async function () {
  wt.connect("https://localhost:443/webtransport");
  wt.openStream();

  const pending = wt.readAsync(1024);
  wt.write([1, 2, 3]);

  const bytes = new Uint8Array(await pending);
  wt.closeStream();
  wt.close();
}
```

## TypeScript types

TypeScript type declarations for the `k6/x/webtransport` extension are provided in [`types/`](types) and published as [`@kelseyqa/xk6-webtransport-types`](https://www.npmjs.com/package/@kelseyqa/xk6-webtransport-types).

Install as a dev dependency:

```shell
npm install --save-dev @kelseyqa/xk6-webtransport-types
```

Add the package to your `tsconfig.json` compiler options:

```json
{
  "compilerOptions": {
    "types": ["k6", "@kelseyqa/xk6-webtransport-types"]
  }
}
```

Then import and use the extension with full type checking:

```typescript
import wt from "k6/x/webtransport";

wt.connect("https://localhost:443/webtransport");
const id = wt.openStream();
wt.write([1, 2, 3]);
wt.close();
```

A complete TypeScript load test example is available in [`examples/ts_example`](examples/ts_example).

## Metrics

| Metric                                | Type    | Description                                                   |
| ------------------------------------- | ------- | ------------------------------------------------------------- |
| webtransport_sessions                 | counter | Number of sessions established                                |
| webtransport_connecting               | trend   | Time to establish a session (QUIC, TLS and CONNECT handshake) |
| webtransport_session_duration         | trend   | Time from connect to `close()`                                |
| webtransport_errors                   | counter | Failed operations, tagged `op` and `kind`                     |
| webtransport_read_bytes               | counter | Total bytes read                                              |
| webtransport_read_count               | counter | Total read count                                              |
| webtransport_read_size                | trend   | Trends of read size per operation                             |
| webtransport_read_duration            | trend   | Time spent blocked in a read call                             |
| webtransport_write_bytes              | counter | Total bytes written                                           |
| webtransport_write_count              | counter | Total write count                                             |
| webtransport_write_size               | trend   | Trends of write size per operation                            |
| webtransport_write_duration           | trend   | Time spent blocked in a write call                            |
| webtransport_streams_total            | counter | Total number of streams opened                                |
| webtransport_streams_active           | gauge   | Number of open streams (per VU)                               |
| webtransport_datagrams_sent_count     | counter | Number of sent datagrams                                      |
| webtransport_datagrams_sent_bytes     | counter | Total bytes sent in datagrams                                 |
| webtransport_datagrams_sent_size      | trend   | Trends of sent datagram size                                  |
| webtransport_datagrams_received_count | counter | Number of received datagrams                                  |
| webtransport_datagrams_received_bytes | counter | Total bytes received in datagrams                             |
| webtransport_datagrams_received_size  | trend   | Trends of received datagram size                              |

Samples carry the VU's tags plus `url`, and the bytes also count towards `data_sent` and `data_received`.
`webtransport_errors` has `op` (`connect`, `read`, `write` or `datagram`) and `kind` (`timeout`, `reset` or `other`) tags.
`readAll()` includes the wait for the server to close its side, and a session that is never closed records no duration.

```javascript
export const options = {
  thresholds: { webtransport_errors: ["count==0"] },
};
```

## Testing

Run all Go tests:

```shell
go test ./... -count=1
```

Run a specific package or test:

```shell
go test ./internal/testbe/... -v -run TestStreamEcho
go test ./... -v -run TestJSStreamEcho
```

Run the linter (the same configuration CI uses, see [`.golangci.yml`](.golangci.yml)):

```shell
golangci-lint run
```

### Test Backend

A minimal WebTransport test backend is included at [`internal/testbe`](internal/testbe).
It generates a self-signed certificate for `localhost`, `127.0.0.1` and `::1`, listens on `127.0.0.1`, and echoes bidirectional streams and datagrams.

#### As a standalone server (for manual testing)

```shell
go run ./cmd/testserver
# → WebTransport test backend listening url=https://127.0.0.1:PORT/webtransport
```

The port is ephemeral unless the `TESTBE_PORT` environment variable is set.

Use this with the example scripts in [`examples/`](examples):

| Script                | Purpose                                                              |
| --------------------- | -------------------------------------------------------------------- |
| `stream_echo.js`      | Opens a stream, writes data, reads echo, asserts match via `check()` |
| `datagram_echo.js`    | Sends a datagram, receives echo, asserts match via `check()`         |
| `read_all.js`         | Basic connect → write → closeWrite → readAll → close                 |
| `multiple_streams.js` | Demonstrates multiple concurrent streams with `setActiveStream`      |
| `datagrams.js`        | Basic send/receive datagram                                          |
| `smoke.js`            | CI smoke test; and fails on any error                                |

[`ts_example`](examples/ts_example) is a TypeScript load test that sends weighted messages at a ramping arrival rate. See its `package.json` for the build script.

The scripts can target a specified URL using the `WT_URL` env var.

#### In Go integration tests (`modulestest`)

`testbe` is an internal package, so this works only from inside this repository.

```go
import (
    "go.k6.io/k6/v2/js/modulestest"

    wt "github.com/kelseyqa/xk6-webtransport"
    "github.com/kelseyqa/xk6-webtransport/internal/testbe"
)

// Start the test backend on an ephemeral port
server, err := testbe.NewServerOnPort(0)
if err != nil {
    // handle error
}
t.Cleanup(func() { _ = server.Close() })

// Register the extension in a modulestest runtime
runtime := modulestest.NewRuntime(t)
err = runtime.SetupModuleSystem(map[string]any{
    "k6/x/webtransport": new(wt.RootModule),
}, nil, nil)
// ... run JS scripts against server.URL
```

`server.TLSClientConfig()` trusts the backend's certificate. See [`env_test.go`](env_test.go) for a helper that moves the runtime into a VU context and collects the emitted samples.

### Running examples against the test backend

1. Start the test backend (self-signed certificate; set `TESTBE_PORT` for a fixed port):

   ```shell
   go run ./cmd/testserver
   # → WebTransport test backend listening url=https://127.0.0.1:PORT/webtransport
   ```

2. Edit the URL in the example scripts to match the printed address (e.g. `examples/stream_echo.js`).

3. Build k6 with this extension and run the example:

   ```shell
   xk6 build v2.4.0 --with github.com/kelseyqa/xk6-webtransport=.
   ./k6 run --insecure-skip-tls-verify examples/stream_echo.js
   ```

The `stream_echo.js` and `datagram_echo.js` scripts assert echo roundtrips with k6's `check()`.
