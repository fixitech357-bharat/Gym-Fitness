export class ApiError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

type ApiOpts = {
  method?: string;
  body?: unknown;
  tenant?: string;
  gym?: string | null;
  formData?: FormData;
  cache?: RequestCache;
  signal?: AbortSignal;
};

export const API_BACKEND = '/api/backend/v1';

export function apiUrl(path: string, opts: { gym?: string | null } = {}) {
  const clean = path.startsWith('/') ? path : `/${path}`;
  let url = `${API_BACKEND}${clean}`;
  if (opts.gym) {
    url += (url.includes('?') ? '&' : '?') + `gym=${encodeURIComponent(opts.gym)}`;
  }
  return url;
}

export async function api<T = any>(path: string, opts: ApiOpts = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  if (opts.tenant) headers['X-Tenant-Slug'] = opts.tenant;
  let body: BodyInit | undefined;
  if (opts.formData) {
    body = opts.formData;
  } else if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(opts.body);
  }
  const res = await fetch(apiUrl(path, { gym: opts.gym }), {
    method: opts.method || (body ? 'POST' : 'GET'),
    headers,
    body,
    credentials: 'same-origin',
    cache: opts.cache || 'no-store',
    signal: opts.signal,
  });
  const text = await res.text();
  let data: any = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
  }
  if (!res.ok) {
    const msg =
      (data && typeof data === 'object' && (data.error || data.message)) ||
      (res.status === 401 ? 'Please sign in to continue.' : 'Something went wrong. Please try again.');
    throw new ApiError(String(msg), res.status);
  }
  return data as T;
}

/** Auth helpers */
export async function loginRequest(email: string, password: string) {
  return api('/auth/login', { method: 'POST', body: { email, password } });
}

export async function logoutRequest() {
  return api('/auth/logout', { method: 'POST' });
}

export async function fetchMe() {
  return api('/auth/me');
}

export const SERVER_API = process.env.API_ORIGIN || 'http://127.0.0.1:8090';
