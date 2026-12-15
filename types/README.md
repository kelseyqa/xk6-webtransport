# @kelseyqa/xk6-webtransport-types

TypeScript type declarations for the [xk6-webtransport](https://github.com/kelseyqa/xk6-webtransport) k6 extension.

[![npm version](https://badge.fury.io/js/%40kelseyqa%2Fxk6-webtransport-types.svg)](https://www.npmjs.com/package/@kelseyqa/xk6-webtransport-types)
[![npm downloads](https://img.shields.io/npm/dm/@kelseyqa/xk6-webtransport-types.svg)](https://www.npmjs.com/package/@kelseyqa/xk6-webtransport-types)

## Installation

Install as a dev dependency:

```shell
npm install --save-dev @kelseyqa/xk6-webtransport-types
```

## Setup

Add the package to your `tsconfig.json` compiler options:

```json
{
  "compilerOptions": {
    "types": ["k6", "@kelseyqa/xk6-webtransport-types"]
  }
}
```

## Usage

```typescript
import wt from "k6/x/webtransport";

wt.connect("https://localhost:443/webtransport");

const streamId = wt.openStream();
wt.write([1, 2, 3]);
wt.closeWrite();

const response = wt.readAll();
wt.closeStream();
wt.close();
```

## API reference

The package declares a single default export, `wt`, of type `WebTransport`.

### Session methods

| Method                 | Returns   | Description                                                                                                      |
| ---------------------- | --------- | ---------------------------------------------------------------------------------------------------------------- |
| `connect(url: string)` | `boolean` | Opens a session and returns `true`. Closes any session already open on this VU. Not allowed in the init context. |
| `close()`              | `void`    | Closes the session and all its streams. Safe to call more than once.                                             |

### Stream methods

| Method                                                      | Returns                        | Description                                                                                         |
| ----------------------------------------------------------- | ------------------------------ | --------------------------------------------------------------------------------------------------- |
| `openStream()`                                              | `number`                       | Opens a new bidirectional stream; it becomes the active stream.                                     |
| `setActiveStream(id: number)`                               | `void`                         | Switches the active stream for subsequent `write`/`read` calls; throws on an unknown ID.            |
| `write(data: number[] \| ArrayBuffer)`                      | `number`                       | Writes bytes to the active stream; returns bytes written.                                           |
| `closeWrite()`                                              | `void`                         | Closes the send side of the active stream; the server sees EOF and the stream can still be read.    |
| `readAll()`                                                 | `number[]`                     | Reads until the server closes its side of the active stream.                                        |
| `readFull(expectedReadLength: number)`                      | `number[]`                     | Reads exactly `n` bytes; throws if the stream ends first.                                           |
| `readAtLeast(maxReadLength: number, minReadLength: number)` | `number[]`                     | Reads up to `max` bytes and at least `min`; throws if the stream ends before `min` bytes.           |
| `readAsync(maxReadLength: number)`                          | `Promise<ArrayBuffer \| null>` | Performs one non-blocking read. Resolves with `null` at end of stream, rejects on error or timeout. |
| `closeStream()`                                             | `void`                         | Closes the active stream in both directions.                                                        |
| `closeStreamByID(id: number)`                               | `void`                         | Closes a stream by ID; throws on an unknown ID.                                                     |
| `closeAllStreams()`                                         | `void`                         | Closes all open streams.                                                                            |

### Datagram methods

| Method                                        | Returns    | Description                                                           |
| --------------------------------------------- | ---------- | --------------------------------------------------------------------- |
| `sendDatagram(data: number[] \| ArrayBuffer)` | `void`     | Sends a datagram; throws if it is too large for the connection.       |
| `receiveDatagram()`                           | `number[]` | Receives the next datagram; throws if none arrives within 10 seconds. |

## Notes

- `readAsync` resolves with an `ArrayBuffer`, while the other read methods return `number[]`. Do not run several reads on the same stream at the same time.
- `write`, `closeWrite` and the read methods need an active stream. `openStream()` and `setActiveStream()` set it.
- Streams are not closed automatically, not even after `readAll()` reaches the end. Close a stream with `closeStream()` or `closeStreamByID()` when you have finished with it.

## Compatibility

Type declarations track the xk6-webtransport extension releases. Use the types version that matches the extension version you build with k6.

## Full documentation

See the [xk6-webtransport README](https://github.com/kelseyqa/xk6-webtransport#readme) for build instructions, metrics, testing, and usage examples.

## License

Apache-2.0
