'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowRight, Eye, EyeOff, Lock, Mail, ShieldCheck } from 'lucide-react';
import { Button, Field, Input } from '@/components/ui';
import { apiUrl, loginRequest } from '@/lib/api';
import { cx } from '@/lib/format';

export type DemoAccount = { label: string; email: string; password: string; note: string; tone: string };

export const DEMO_ACCOUNTS: DemoAccount[] = [
  { label: 'Gym Owner', email: 'owner@powergym.in', password: 'Owner@12345', note: 'Power Gym workspace', tone: 'bg-orange-50 text-orange-700 border-orange-100' },
  { label: 'Trainer', email: 'trainer@powergym.in', password: 'Trainer@12345', note: 'Assigned clients & plans', tone: 'bg-blue-50 text-blue-700 border-blue-100' },
  { label: 'Gym Member', email: 'client@powergym.in', password: 'Client@12345', note: 'Member app with plan & diet', tone: 'bg-lime-50 text-lime-700 border-lime-100' },
  { label: 'Individual Pro', email: 'independent@journeyfitdaily.com', password: 'User@12345', note: 'D2C fitness portal', tone: 'bg-emerald-50 text-emerald-700 border-emerald-100' },
  { label: 'Super Admin', email: 'admin@journeyfitdaily.com', password: 'Admin@12345', note: 'Platform control centre', tone: 'bg-violet-50 text-violet-700 border-violet-100' },
];

export async function goToDashboard(me: any) {
  return (me?.primary_redirect as string) || '/app';
}

export default function LoginForm({
  gymSlug,
  gymName,
  brandColor,
  showDemos = false,
  mode = 'page',
}: {
  gymSlug?: string;
  gymName?: string;
  brandColor?: string;
  showDemos?: boolean;
  mode?: 'page' | 'embed';
}) {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [show, setShow] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState<string | null>(null);

  const doLogin = async (em: string, pw: string, key: string) => {
    setError('');
    setLoading(key);
    try {
      const res = await fetch(apiUrl('/auth/login'), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'same-origin',
        body: JSON.stringify({ email: em, password: pw }),
      });
      const me = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(me.error || 'Could not sign you in. Check your email and password.');
      if (gymSlug) {
        const ws = (me.workspaces || []).find((w: any) => w.slug === gymSlug && w.status === 'active');
        if (!ws) {
          setError(`This account is not a member of ${gymName || 'this gym'}. Sign in with the gym account you registered with.`);
          setLoading(null);
          return;
        }
        if (ws.kind === 'staff') {
          router.push(ws.role_code === 'trainer' || ws.role_code === 'nutritionist' ? `/gym/${gymSlug}/trainer` : `/gym/${gymSlug}/dashboard`);
        } else {
          router.push(`/app?gym=${gymSlug}`);
        }
      } else {
        router.push((me.primary_redirect as string) || '/app');
      }
      router.refresh();
    } catch (e: any) {
      setError(e.message || 'Could not sign you in.');
      setLoading(null);
    }
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!email.trim() || !password) {
      setError('Enter your email and password.');
      return;
    }
    await doLogin(email.trim(), password, 'form');
  };

  return (
    <div className="w-full">
      <form onSubmit={submit} className="space-y-4">
        {error && (
          <div className="flex items-start gap-2 rounded-xl border border-red-100 bg-red-50 px-3.5 py-3 text-[13px] font-medium text-red-700">
            <ShieldCheck size={16} className="mt-0.5 shrink-0" />
            <span>{error}</span>
          </div>
        )}
        <Field label="Email address">
          <div className="relative">
            <Mail size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
            <Input
              type="email"
              autoComplete="email"
              placeholder="you@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              className="pl-10"
              style={brandColor ? { ['--tw-ring-color' as any]: brandColor } : undefined}
              required
            />
          </div>
        </Field>
        <Field label="Password">
          <div className="relative">
            <Lock size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-slate-400" />
            <Input
              type={show ? 'text' : 'password'}
              autoComplete="current-password"
              placeholder="Enter your password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="pl-10 pr-11"
              required
            />
            <button type="button" onClick={() => setShow((s) => !s)} className="absolute right-3 top-1/2 -translate-y-1/2 rounded-lg p-1 text-slate-400 hover:text-slate-700" aria-label={show ? 'Hide password' : 'Show password'}>
              {show ? <EyeOff size={16} /> : <Eye size={16} />}
            </button>
          </div>
        </Field>
        <button
          type="submit"
          disabled={loading !== null}
          className={cx('btn w-full py-3 text-[14.5px]', brandColor ? 'text-[#08130A]' : 'bg-[#0B1220] text-white hover:bg-[#182740]')}
          style={brandColor ? { background: brandColor } : undefined}
        >
          {loading === 'form' ? 'Signing in…' : 'Sign in'}
          {loading !== 'form' && <ArrowRight size={16} />}
        </button>
      </form>

      {mode === 'page' && (
        <p className="mt-5 text-center text-[13px] text-slate-500">
          New to JourneyFitDaily?{' '}
          <Link href="/signup" className="font-bold text-slate-900 underline decoration-lime-500 decoration-2 underline-offset-2 hover:text-lime-700">
            Create a free account
          </Link>
        </p>
      )}
      {gymSlug && mode === 'page' && (
        <p className="mt-4 text-center text-[13px] text-slate-500">
          Not a member yet?{' '}
          <Link href={`/gym/${gymSlug}/join`} className="font-bold text-slate-900 underline decoration-2 underline-offset-2" style={{ textDecorationColor: brandColor || '#6FCF3F' }}>
            Join {gymName || 'our gym'}
          </Link>
        </p>
      )}

      {showDemos && (
        <div className="mt-8">
          <div className="flex items-center gap-3">
            <span className="h-px flex-1 bg-slate-200" />
            <span className="text-[11px] font-bold uppercase tracking-[0.14em] text-slate-400">One-click demo accounts</span>
            <span className="h-px flex-1 bg-slate-200" />
          </div>
          <div className="mt-4 grid gap-2 sm:grid-cols-2">
            {DEMO_ACCOUNTS.map((d) => (
              <button
                key={d.email}
                type="button"
                onClick={() => doLogin(d.email, d.password, d.email)}
                disabled={loading !== null}
                className={cx('group flex items-center justify-between gap-2 rounded-xl border px-3.5 py-2.5 text-left transition hover:-translate-y-0.5 hover:shadow-sm disabled:opacity-60', d.tone)}
              >
                <span className="min-w-0">
                  <span className="block text-[12.5px] font-bold">{d.label}</span>
                  <span className="block truncate text-[11px] opacity-70">{loading === d.email ? 'Signing in…' : d.note}</span>
                </span>
                <ArrowRight size={14} className="shrink-0 opacity-50 transition group-hover:translate-x-0.5 group-hover:opacity-100" />
              </button>
            ))}
          </div>
          <p className="mt-3 text-center text-[11px] text-slate-400">Demo credentials are shown here for evaluation. Passwords are stored as bcrypt hashes.</p>
        </div>
      )}
    </div>
  );
}
