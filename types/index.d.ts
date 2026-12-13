declare module "k6/x/webtransport" {
  interface WebTransport {
    // Session methods
    connect(url: string): boolean;
    close(): void;

    // Stream lifecycle
    openStream(): number;
    setActiveStream(id: number): void;
    closeStream(): void;
    closeStreamByID(id: number): void;
    closeAllStreams(): void;

    // Stream I/O
    write(data: number[] | ArrayBuffer): number;
    closeWrite(): void;
    readAll(): number[];
    readFull(expectedReadLength: number): number[];
    readAtLeast(maxReadLength: number, minReadLength: number): number[];
    readAsync(maxReadLength: number): Promise<ArrayBuffer | null>;

    // Datagrams
    sendDatagram(data: number[] | ArrayBuffer): void;
    receiveDatagram(): number[];
  }

  const wt: WebTransport;
  export default wt;
}
