// PTY stream for one session (/ws/session/{id}). Binary frames carry raw
// terminal bytes both ways; resize goes as a JSON text frame. Reconnects on
// drop (the daemon replays its buffer, so nothing is lost visually).

export interface StreamHandlers {
  onData: (bytes: Uint8Array) => void;
  onReplayStart?: () => void;
}

export class PtyStream {
  private ws: WebSocket | null = null;
  private closed = false;
  private retry = 0;
  private pendingResize: { cols: number; rows: number } | null = null;
  private encoder = new TextEncoder();

  constructor(
    private base: () => string,
    private token: () => string,
    private sessionId: string,
    private h: StreamHandlers,
  ) {
    this.open();
  }

  private open() {
    if (this.closed) return;
    const ws = new WebSocket(`${this.base()}/ws/session/${this.sessionId}?token=${encodeURIComponent(this.token())}`);
    ws.binaryType = "arraybuffer";
    ws.onopen = () => {
      this.retry = 0;
      this.ws = ws;
      this.h.onReplayStart?.();
      if (this.pendingResize) this.resize(this.pendingResize.cols, this.pendingResize.rows);
    };
    ws.onmessage = (e) => {
      if (e.data instanceof ArrayBuffer) this.h.onData(new Uint8Array(e.data));
    };
    ws.onclose = () => {
      if (this.ws === ws) this.ws = null;
      if (this.closed) return;
      const delay = Math.min(5000, 300 * 2 ** this.retry++);
      setTimeout(() => this.open(), delay);
    };
  }

  /** Force a fresh connection (e.g. after the daemon restarted). */
  reconnect() {
    this.ws?.close();
  }

  write(data: string | Uint8Array<ArrayBuffer>) {
    const b = typeof data === "string" ? this.encoder.encode(data) : data;
    if (this.ws?.readyState === WebSocket.OPEN) this.ws.send(b);
  }

  resize(cols: number, rows: number) {
    this.pendingResize = { cols, rows };
    if (this.ws?.readyState === WebSocket.OPEN) this.ws.send(JSON.stringify({ type: "resize", cols, rows }));
  }

  close() {
    this.closed = true;
    this.ws?.close();
  }
}
