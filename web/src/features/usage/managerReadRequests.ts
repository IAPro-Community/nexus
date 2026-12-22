const pendingReads = new Map<string, Promise<unknown>>();

/** Coalesce concurrent Manager GETs across visible panels without caching results. */
export function managerReadOnce<T>(key: string, read: () => Promise<T>): Promise<T> {
  const pending = pendingReads.get(key);
  if (pending) return pending as Promise<T>;

  const request = Promise.resolve()
    .then(read)
    .finally(() => {
      if (pendingReads.get(key) === request) pendingReads.delete(key);
    });
  pendingReads.set(key, request);
  return request;
}
