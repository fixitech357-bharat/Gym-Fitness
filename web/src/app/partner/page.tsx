'use client';

import { Suspense, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useRouter, useSearchParams } from 'next/navigation';
import { ArrowRight, Building2, Check, Globe2, Loader2, Palette, ShieldCheck, Sparkles } from 'lucide-react';
import Logo from '@/components/Logo';
import { Button, Field, Input, Select } from '@/components/ui';
import { api } from '@/lib/api';
import { cx, inr } from '@/lib/format';

const PLAN_OPTIONS = [
  { code: 'gym_starter', name: 'Gym Starter', price: 1999, blurb: 'Single location, up to 100 members, 3 trainers, 1 branch.' },
  { code: 'gym_growth', name: 'Gym Growth', price: 4999, blurb: 'Up to 1,000 members, 15 trainers, 3 branches, custom domain.' },
  { code: 'gym_enterprise', name: 'Gym Enterprise', price: 9999, blurb: 'Unlimited members, trainers & branches, priority onboarding.' },
];

const COLOR_PRESETS = ['#F97316', '#0EA5E9', '#EF4444', '#14B8A6', '#8B5CF6', '#EAB308', '#6FCF3F', '#EC4899'];

function slugify(s: string) {
  return s
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9\s-]/g, '')
    .replace(/\s+/g, '-')
    .replace(/-+/g, '-')
    .slice(0, 40);
}

function PartnerInner() {
  const router = useRouter();
  const search = useSearchParams();
  const planParam = search.get('plan');
  const [form, setForm] = useState({
    owner_name: '',
    email: '',
    phone: '',
    password: '',
    gym_name: '',
    slug: '',
    gym_type: 'Strength & Conditioning',
    city: '',
    state: '',
    plan_code: PLAN_OPTIONS.some((p) => p.code === planParam) ? (planParam as string) : 'gym_growth',
    primary_color: '#F97316',
    health_consent: false,
  });
  const [slugTouched, setSlugTouched] = useState(false);
  const [slugState, setSlugState] = useState<'idle' | 'checking' | 'ok' | 'taken' | 'invalid'>('idle');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const set = (k: string, v: any) => setForm((f) => ({ ...f, [k]: v }));

  useEffect(() => {
    if (!slugTouched && form.gym_name) set('slug', slugify(form.gym_name));
  }, [form.gym_name, slugTouched]);

  useEffect(() => {
    const slug = form.slug;
    if (!slug) {
      setSlugState('idle');
      return;
    }
    if (!/^[a-z0-9](?:[a-z0-9-]{1,38}[a-z0-9])$/.test(slug)) {
      setSlugState('invalid');
      return;
    }
    setSlugState('checking');
    const t = setTimeout(() => {
      api<{ available: boolean }>(`/auth/slug-available?slug=${encodeURIComponent(slug)}`)
        .then((r) => setSlugState(r.available ? 'ok' : 'taken'))
        .catch(() => setSlugState('idle'));
    }, 350);
    return () => clearTimeout(t);
  }, [form.slug]);

  const selectedPlan = useMemo(() => PLAN_OPTIONS.find((p) => p.code === form.plan_code) || PLAN_OPTIONS[1], [form.plan_code]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!form.health_consent) {
      setError('Please accept the terms and privacy policy to create a gym account.');
      return;
    }
    if (slugState === 'taken') {
      setError('That gym link is already taken. Try another one.');
      return;
    }
    setLoading(true);
    try {
      const me = await api('/auth/register-gym', { method: 'POST', body: form });
      router.push(me.primary_redirect || `/gym/${form.slug}/dashboard`);
      router.refresh();
    } catch (err: any) {
      setError(err.message || 'Could not create your gym workspace.');
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-[#F6F8F5]">
      <header className="sticky top-0 z-40 border-b border-slate-200/70 bg-white/85 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-5 lg:px-8">
          <Logo href="/" />
          <div className="flex items-center gap-2 text-[13px]">
            <span className="hidden text-slate-500 sm:inline">Already have a workspace?</span>
            <Link href="/login" className="rounded-lg px-3 py-2 font-bold text-slate-900 hover:bg-slate-100">Log in</Link>
          </div>
        </div>
      </header>

      <div className="mx-auto grid max-w-7xl gap-10 px-5 py-10 lg:grid-cols-[1fr_360px] lg:px-8 lg:py-14">
        <div>
          <div className="flex flex-wrap items-center gap-2 text-[12px] font-semibold text-orange-700">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-orange-100 px-3 py-1"><Sparkles size={12} /> 14-day free trial</span>
            <span className="inline-flex items-center gap-1.5 rounded-full bg-emerald-100 px-3 py-1 text-emerald-700"><Check size={12} /> No card required</span>
          </div>
          <h1 className="font-display mt-4 text-[34px] font-extrabold leading-tight tracking-tight text-slate-900 sm:text-[42px]">Put your gym online today</h1>
          <p className="mt-3 max-w-2xl text-[15px] leading-relaxed text-slate-500">Create your white-label workspace in about two minutes. You&apos;ll get a branded public website, member CRM, payments, trainer tools and a 14-day trial — our team reviews and activates new gyms quickly.</p>

          <form onSubmit={submit} className="mt-8 space-y-6">
            {error && <div className="rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-[13px] font-medium text-red-700">{error}</div>}

            <section className="card p-6">
              <div className="mb-5 flex items-center gap-3">
                <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#0B1220] text-lime-400"><Building2 size={17} /></span>
                <div><h2 className="text-[15px] font-bold text-slate-900">Gym details</h2><p className="text-[12.5px] text-slate-500">This is what members will see on your website.</p></div>
              </div>
              <div className="grid gap-4 sm:grid-cols-2">
                <Field label="Gym name" required className="sm:col-span-2">
                  <Input value={form.gym_name} onChange={(e) => set('gym_name', e.target.value)} placeholder="e.g. Iron House Fitness" required />
                </Field>
                <Field
                  label="Your gym link"
                  required
                  hint={slugState === 'taken' ? 'That link is taken — try another.' : slugState === 'invalid' ? 'Use 3–40 lowercase letters, numbers or hyphens.' : 'Your public website address on JourneyFitDaily.'}
                >
                  <div className="flex items-center overflow-hidden rounded-xl border border-slate-200 bg-white focus-within:ring-4 focus-within:ring-slate-900/5">
                    <span className="border-r border-slate-200 bg-slate-50 px-3 py-2.5 text-[12.5px] font-medium text-slate-500">/gym/</span>
                    <input
                      value={form.slug}
                      onChange={(e) => {
                        setSlugTouched(true);
                        set('slug', slugify(e.target.value));
                      }}
                      className="w-full px-3 py-2.5 text-sm outline-none"
                      placeholder="iron-house"
                      required
                    />
                    <span className="pr-3.5">
                      {slugState === 'checking' && <Loader2 size={15} className="animate-spin text-slate-400" />}
                      {slugState === 'ok' && <Check size={16} className="text-emerald-500" />}
                    </span>
                  </div>
                </Field>
                <Field label="Gym type">
                  <Select value={form.gym_type} onChange={(e) => set('gym_type', e.target.value)}>
                    {['Strength & Conditioning', 'Functional Fitness Studio', 'Bodybuilding Gym', 'CrossFit Box', 'Yoga Studio', 'Pilates Studio', 'Personal Training Studio', 'Sports Academy', 'Wellness Club'].map((t) => (
                      <option key={t} value={t}>{t}</option>
                    ))}
                  </Select>
                </Field>
                <div className="grid grid-cols-2 gap-4">
                  <Field label="City" required><Input value={form.city} onChange={(e) => set('city', e.target.value)} placeholder="Mumbai" required /></Field>
                  <Field label="State"><Input value={form.state} onChange={(e) => set('state', e.target.value)} placeholder="Maharashtra" /></Field>
                </div>
                <Field label="Gym phone" className="sm:col-span-2"><Input value={form.phone} onChange={(e) => set('phone', e.target.value)} placeholder="+91 98xxx xxxxx" /></Field>
              </div>
            </section>

            <section className="card p-6">
              <div className="mb-5 flex items-center gap-3">
                <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#0B1220] text-lime-400"><ShieldCheck size={17} /></span>
                <div><h2 className="text-[15px] font-bold text-slate-900">Owner account</h2><p className="text-[12.5px] text-slate-500">You&apos;ll use this to sign in and manage the gym.</p></div>
              </div>
              <div className="grid gap-4 sm:grid-cols-2">
                <Field label="Your full name" required><Input value={form.owner_name} onChange={(e) => set('owner_name', e.target.value)} placeholder="e.g. Ananya Sharma" required /></Field>
                <Field label="Work email" required><Input type="email" value={form.email} onChange={(e) => set('email', e.target.value)} placeholder="you@yourgym.com" required /></Field>
                <Field label="Password" required hint="At least 8 characters with a letter and a number." className="sm:col-span-2">
                  <Input type="password" value={form.password} onChange={(e) => set('password', e.target.value)} placeholder="Create a strong password" required />
                </Field>
              </div>
            </section>

            <section className="card p-6">
              <div className="mb-5 flex items-center gap-3">
                <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#0B1220] text-lime-400"><Sparkles size={17} /></span>
                <div><h2 className="text-[15px] font-bold text-slate-900">Choose your plan</h2><p className="text-[12.5px] text-slate-500">Every plan starts with a 14-day free trial. Change or cancel anytime.</p></div>
              </div>
              <div className="grid gap-3">
                {PLAN_OPTIONS.map((p) => (
                  <label key={p.code} className={cx('flex cursor-pointer items-start gap-3 rounded-2xl border p-4 transition', form.plan_code === p.code ? 'border-[#0B1220] bg-slate-50 ring-2 ring-[#0B1220]/10' : 'border-slate-200 bg-white hover:border-slate-300')}>
                    <input type="radio" name="plan" checked={form.plan_code === p.code} onChange={() => set('plan_code', p.code)} className="mt-1 h-4 w-4 accent-slate-900" />
                    <span className="flex-1">
                      <span className="flex items-center justify-between gap-3">
                        <span className="text-[14px] font-bold text-slate-900">{p.name}</span>
                        <span className="text-[14px] font-extrabold text-slate-900">{inr(p.price)}<span className="text-[11px] font-medium text-slate-500">/mo</span></span>
                      </span>
                      <span className="mt-0.5 block text-[12.5px] text-slate-500">{p.blurb}</span>
                    </span>
                  </label>
                ))}
              </div>
            </section>

            <section className="card p-6">
              <div className="mb-5 flex items-center gap-3">
                <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#0B1220] text-lime-400"><Palette size={17} /></span>
                <div><h2 className="text-[15px] font-bold text-slate-900">Brand colour</h2><p className="text-[12.5px] text-slate-500">Used across your website and workspaces. Fine-tune it later in Settings.</p></div>
              </div>
              <div className="flex flex-wrap items-center gap-2.5">
                {COLOR_PRESETS.map((c) => (
                  <button key={c} type="button" onClick={() => set('primary_color', c)} className={cx('h-9 w-9 rounded-xl ring-offset-2 transition hover:scale-105', form.primary_color === c && 'ring-2 ring-slate-900')} style={{ background: c }} aria-label={`Choose colour ${c}`} />
                ))}
                <label className="ml-1 inline-flex cursor-pointer items-center gap-2 rounded-xl border border-slate-200 px-3 py-2 text-[12.5px] font-semibold text-slate-600 hover:bg-slate-50">
                  <input type="color" value={form.primary_color} onChange={(e) => set('primary_color', e.target.value)} className="h-5 w-5 cursor-pointer border-0 bg-transparent p-0" /> Custom
                </label>
                <span className="ml-auto rounded-lg bg-slate-100 px-2.5 py-1 font-mono text-[12px] text-slate-600">{form.primary_color.toUpperCase()}</span>
              </div>
              <label className="mt-6 flex items-start gap-3 rounded-2xl border border-slate-200 bg-slate-50/70 p-4 text-[12.5px] leading-relaxed text-slate-600">
                <input type="checkbox" checked={form.health_consent} onChange={(e) => set('health_consent', e.target.checked)} className="mt-0.5 h-4 w-4 rounded border-slate-300 accent-slate-900" required />
                <span>I agree to the JourneyFitDaily terms of service and privacy policy, and confirm I&apos;m authorised to create a workspace for this gym. I understand new gyms are reviewed before their public website goes live.</span>
              </label>
              <Button type="submit" size="lg" loading={loading} icon={<ArrowRight size={17} />} className="mt-5 w-full sm:w-auto">
                Create my gym workspace
              </Button>
            </section>
          </form>
        </div>

        <aside className="hidden lg:block">
          <div className="sticky top-24 space-y-4">
            <div className="overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-soft">
              <div className="relative h-40">
                <img src="/images/gym-interior.jpg" alt="" className="h-full w-full object-cover" />
                <div className="absolute inset-0 bg-gradient-to-t from-[#0B1220]/85 to-transparent" />
                <div className="absolute bottom-4 left-4 right-4 flex items-center gap-2.5 text-white">
                  <span className="flex h-9 w-9 items-center justify-center rounded-xl text-[13px] font-black text-[#08130A]" style={{ background: form.primary_color }}>{(form.gym_name || 'Your Gym').slice(0, 1).toUpperCase()}</span>
                  <div className="min-w-0"><p className="truncate text-[14px] font-bold">{form.gym_name || 'Your gym name'}</p><p className="truncate text-[11.5px] text-slate-300">/gym/{form.slug || 'your-gym'}</p></div>
                </div>
              </div>
              <div className="p-5">
                <p className="text-[11px] font-bold uppercase tracking-[0.14em] text-slate-400">What you get on day one</p>
                <ul className="mt-3.5 space-y-3 text-[13px] text-slate-600">
                  {['Branded public website with your colours & logo', 'Online joining with membership plans & offers', 'Member CRM with health & consent records', 'Automatic invoices & online payments', 'Trainer, nutritionist and owner workspaces', 'Workout & diet plan builders', 'Reports, reminders & announcements', 'Custom domain support'].map((t) => (
                    <li key={t} className="flex items-start gap-2.5"><span className="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-lime-100 text-lime-700"><Check size={10} strokeWidth={3} /></span>{t}</li>
                  ))}
                </ul>
                <div className="mt-5 rounded-2xl bg-slate-50 p-4">
                  <div className="flex items-center justify-between text-[12.5px] text-slate-500"><span>Selected plan</span><span className="font-bold text-slate-900">{selectedPlan.name}</span></div>
                  <div className="mt-2 flex items-center justify-between text-[12.5px] text-slate-500"><span>After 14-day trial</span><span className="font-bold text-slate-900">{inr(selectedPlan.price)}/month</span></div>
                </div>
              </div>
            </div>
            <div className="flex items-center gap-3 rounded-2xl border border-slate-200 bg-white p-4 text-[12.5px] text-slate-600 shadow-soft">
              <Globe2 size={18} className="shrink-0 text-orange-500" /> Want to see a finished example? <Link href="/gym/power-gym" className="font-bold text-slate-900 underline decoration-orange-400 decoration-2 underline-offset-2">Visit Power Gym</Link>
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
}

export default function PartnerPage() {
  return (
    <Suspense fallback={<div className="min-h-screen bg-[#F6F8F5]" />}>
      <PartnerInner />
    </Suspense>
  );
}
