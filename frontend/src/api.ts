import type { Instance, InstanceDetail, EnvVars, Config } from './types';

async function http<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    headers: { 'Content-Type': 'application/json' },
    ...init,
  });
  if (!res.ok) {
    let detail = `${res.status} ${res.statusText}`;
    try {
      const body = await res.json();
      if (body?.error) detail = body.error;
    } catch {
      // ignore
    }
    throw new Error(detail);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export const api = {
  list: () => http<Instance[]>('/api/instances'),
  get: (id: string) => http<InstanceDetail>(`/api/instances/${id}`),
  create: (body: { name: string; env: EnvVars; config: Config }) =>
    http<Instance>('/api/instances', { method: 'POST', body: JSON.stringify(body) }),
  update: (id: string, body: { name?: string; env?: EnvVars; config?: Config }) =>
    http<void>(`/api/instances/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  delete: (id: string) =>
    http<void>(`/api/instances/${id}`, { method: 'DELETE' }),
  start: (id: string) =>
    http<void>(`/api/instances/${id}/start`, { method: 'POST' }),
  stop: (id: string) =>
    http<void>(`/api/instances/${id}/stop`, { method: 'POST' }),
  restart: (id: string) =>
    http<void>(`/api/instances/${id}/restart`, { method: 'POST' }),
  recreate: (id: string) =>
    http<void>(`/api/instances/${id}/recreate`, { method: 'POST' }),
};

export function logsWS(id: string): WebSocket {
  // Vite proxies /api/* (including ws upgrades) to the backend.
  const proto = window.location.protocol === 'https:' ? 'wss' : 'ws';
  return new WebSocket(`${proto}://${window.location.host}/api/instances/${id}/logs/ws`);
}
