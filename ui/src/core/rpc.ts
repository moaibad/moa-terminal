// Control connection to moa_daemon (/ws/control). Requests get replies by id;
// events fan out to listeners by type.

type Listener = (data: any) => void;
type Pending = { resolve: (v: any) => void; reject: (e: Error) => void };

export class Rpc {
  private ws: WebSocket | null = null;
  private nextId = 0;
  private pending = new Map<string, Pending>();
  private listeners = new Map<string, Set<Listener>>();
  private closeHandlers = new Set<() => void>();
  base = "";
  token = "";

  connect(base: string, token: string): Promise<void> {
    this.base = base;
    this.token = token;
    return new Promise((resolve, reject) => {
      const ws = new WebSocket(`${base}/ws/control?token=${encodeURIComponent(token)}`);
      let opened = false;
      ws.onopen = () => {
        opened = true;
        this.ws = ws;
        resolve();
      };
      ws.onmessage = (e) => this.onMessage(String(e.data));
      ws.onclose = () => {
        if (!opened) reject(new Error("could not connect to the daemon"));
        if (this.ws === ws) this.ws = null;
        for (const p of this.pending.values()) p.reject(new Error("daemon connection lost"));
        this.pending.clear();
        if (opened) for (const h of this.closeHandlers) h();
      };
    });
  }

  get connected(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  onClose(h: () => void): () => void {
    this.closeHandlers.add(h);
    return () => this.closeHandlers.delete(h);
  }

  /** Sends a request. With timeoutMs, gives up (rejects) if no reply came
   *  by then, so a caller is never left waiting forever. */
  call<T = any>(type: string, data?: unknown, timeoutMs = 0): Promise<T> {
    const ws = this.ws;
    if (!ws || ws.readyState !== WebSocket.OPEN) return Promise.reject(new Error("daemon is not connected"));
    const id = String(++this.nextId);
    return new Promise<T>((resolve, reject) => {
      let timer: ReturnType<typeof setTimeout> | undefined;
      const done = <V>(f: (v: V) => void) => (v: V) => {
        if (timer) clearTimeout(timer);
        f(v);
      };
      this.pending.set(id, { resolve: done(resolve), reject: done(reject) });
      if (timeoutMs > 0) {
        timer = setTimeout(() => {
          if (this.pending.delete(id)) reject(new Error(`no answer from the daemon (${type})`));
        }, timeoutMs);
      }
      ws.send(JSON.stringify({ id, type, data }));
    });
  }

  on(type: string, fn: Listener): () => void {
    let set = this.listeners.get(type);
    if (!set) this.listeners.set(type, (set = new Set()));
    set.add(fn);
    return () => set!.delete(fn);
  }

  private onMessage(raw: string) {
    let m: { id?: string; type: string; data?: any; error?: string };
    try {
      m = JSON.parse(raw);
    } catch {
      return;
    }
    if (m.id && this.pending.has(m.id)) {
      const p = this.pending.get(m.id)!;
      this.pending.delete(m.id);
      if (m.error) p.reject(new Error(m.error));
      else p.resolve(m.data);
      return;
    }
    for (const fn of this.listeners.get(m.type) ?? []) fn(m.data);
  }
}

export const rpc = new Rpc();
