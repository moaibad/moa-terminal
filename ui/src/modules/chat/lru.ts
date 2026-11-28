// A small least-recently-used cache: a Map keeps insertion order, so the
// first key is the oldest and a hit moves its key to the end.
export class Lru<K, V> {
  private map = new Map<K, V>();
  private limit: number;

  constructor(limit: number) {
    this.limit = limit;
  }

  get(key: K): V | undefined {
    const v = this.map.get(key);
    if (v !== undefined) {
      this.map.delete(key);
      this.map.set(key, v);
    }
    return v;
  }

  set(key: K, value: V) {
    this.map.delete(key);
    this.map.set(key, value);
    while (this.map.size > this.limit) this.map.delete(this.map.keys().next().value as K);
  }

  delete(key: K) {
    this.map.delete(key);
  }

  get size(): number {
    return this.map.size;
  }
}
