export type Health = 'online' | 'offline';
export async function checkHealth(fetcher: typeof fetch = fetch, timeoutMs = 3000): Promise<Health> {
  const controller = new AbortController();
  let timer: ReturnType<typeof setTimeout> | undefined;
  try {
    const request = async (): Promise<Health> => {
      const res = await fetcher('/healthz', { method: 'GET', cache: 'no-store', credentials: 'same-origin', redirect: 'error', signal: controller.signal });
      if (!res.ok || !res.headers.get('content-type')?.toLowerCase().startsWith('application/json')) return 'offline';
      const payload: unknown = await res.json();
      return typeof payload === 'object' && payload !== null && 'status' in payload && payload.status === 'ok' ? 'online' : 'offline';
    };
    return await Promise.race([request(), new Promise<Health>(resolve => {
      timer = setTimeout(() => { resolve('offline'); controller.abort(); }, timeoutMs);
    })]);
  } catch {
    return 'offline';
  } finally {
    if (timer !== undefined) clearTimeout(timer);
  }
}
