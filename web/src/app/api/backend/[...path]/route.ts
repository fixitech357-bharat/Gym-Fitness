import { NextRequest } from 'next/server';

export const dynamic = 'force-dynamic';

function apiOrigin() {
  return (process.env.API_ORIGIN || 'http://127.0.0.1:8090').replace(/\/+$/, '');
}

type Ctx = { params: Promise<{ path: string[] }> };

const FORWARD_HEADERS = [
  'cookie',
  'authorization',
  'content-type',
  'accept',
  'accept-language',
  'x-tenant-slug',
  'x-gym-slug',
  'user-agent',
  'x-forwarded-for',
];

async function proxy(req: NextRequest, ctx: Ctx): Promise<Response> {
  const { path } = await ctx.params;
  const target = `${apiOrigin()}/api/${path.map((p) => encodeURIComponent(p)).join('/')}${req.nextUrl.search || ''}`;

  const headers = new Headers();
  for (const name of FORWARD_HEADERS) {
    const value = req.headers.get(name);
    if (value) headers.set(name, value);
  }

  let body: ArrayBuffer | undefined;
  if (req.method !== 'GET' && req.method !== 'HEAD') {
    const buf = await req.arrayBuffer();
    if (buf.byteLength > 0) body = buf;
  }

  try {
    const res = await fetch(target, {
      method: req.method,
      headers,
      body,
      cache: 'no-store',
      redirect: 'manual',
    });

    const out = new Headers();
    for (const name of ['content-type', 'content-disposition', 'cache-control', 'content-length', 'location']) {
      const value = res.headers.get(name);
      if (value) out.set(name, value);
    }
    const getSetCookie = (res.headers as unknown as { getSetCookie?: () => string[] }).getSetCookie;
    const cookies = typeof getSetCookie === 'function' ? getSetCookie.call(res.headers) : [];
    if (cookies.length > 0) {
      for (const c of cookies) out.append('set-cookie', c);
    } else {
      const single = res.headers.get('set-cookie');
      if (single) out.append('set-cookie', single);
    }

    const payload = await res.arrayBuffer();
    return new Response(payload, { status: res.status, headers: out });
  } catch {
    return Response.json({ error: 'The API server is not reachable. Please try again.' }, { status: 502 });
  }
}

export const GET = proxy;
export const POST = proxy;
export const PUT = proxy;
export const PATCH = proxy;
export const DELETE = proxy;
export const OPTIONS = proxy;
