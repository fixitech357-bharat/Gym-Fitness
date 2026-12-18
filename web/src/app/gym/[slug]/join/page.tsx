'use client';

import { Suspense, useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { useParams, useRouter, useSearchParams } from 'next/navigation';
import { ArrowLeft, ArrowRight, BadgeCheck, Check, Lock, ShieldCheck, Sparkles, Tag } from 'lucide-react';
import { Button, Field, Input, PageLoader, Select, Textarea } from '@/components/ui';
import { api } from '@/lib/api';
import { cx, inr, todayISO } from '@/lib/format';

function JoinInner() {
  const params = useParams<{ slug: string }>();
  const search = useSearchParams();
  const router = useRouter();
  const slug = params?.slug || '';
  const planIdParam = search.get('plan') || '';
  const [gymData, setGymData] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [offerInput, setOfferInput] = useState('');
  const [appliedOffer, setAppliedOffer] = useState<any>(null);
  const [offerMsg, setOfferMsg] = useState('');
  const [form, setForm] = useState({
    plan_id: planIdParam,
    full_name: '',
    email: '',
    phone: '',
    password: '',
    date_of_birth: '',
    gender: 'male',
    height_cm: '170',
    weight_kg: '70',
    goal: 'general_fitness',
    activity_level: 'moderate',
    medical_conditions: '',
    emergency_contact_name: '',
    emergency_contact_phone: '',
    guardian_name: '',
    guardian_consent: false,
    health_consent: false,
    start_date: todayISO(),
  });

  useEffect(() => {
    api(`/public/gym/${slug}`)
      .then((d) => {
        setGymData(d);
        setForm((f) => ({ ...f, plan_id: f.plan_id || d.plans?.[0]?.id || '' }));
      })
      .catch(() => setGymData(null))
      .finally(() => setLoading(false));
  }, [slug]);

  const set = (k: string, v: any) => setForm((f) => ({ ...f, [k]: v }));
  const plans: any[] = gymData?.plans || [];
  const offers: any[] = gymData?.offers || [];
  const plan = plans.find((p) => p.id === form.plan_id);
  const b = gymData?.branding || {};
  const primary = b.primary_color || '#6FCF3F';

  const age = useMemo(() => {
    if (!form.date_of_birth) return 0;
    const dob = new Date(form.date_of_birth);
    const t = new Date();
    let a = t.getFullYear() - dob.getFullYear();
    if (t.getMonth() < dob.getMonth() || (t.getMonth() === dob.getMonth() && t.getDate() < dob.getDate())) a--;
    return a;
  }, [form.date_of_birth]);
  const isMinor = form.date_of_birth && age > 0 && age < 18;

  const discount = useMemo(() => {
    if (!plan || !appliedOffer) return 0;
    const d = appliedOffer.discount_type === 'percent' ? Math.round(plan.price * Number(appliedOffer.discount_value)) / 100 : Number(appliedOffer.discount_value);
    return Math.min(plan.price, Math.round(d * 100) / 100);
  }, [plan, appliedOffer]);
  const total = Math.max(0, Number(plan?.price || 0) - discount);

  const applyOffer = () => {
    const code = offerInput.trim().toUpperCase();
    if (!code) return;
    const found = offers.find((o) => (o.code || '').toUpperCase() === code);
    if (found) {
      setAppliedOffer(found);
      setOfferMsg(`Applied ${found.name}`);
    } else {
      setAppliedOffer(null);
      setOfferMsg('That code is not valid for this gym.');
    }
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    if (!form.plan_id) {
      setError('Choose a membership plan.');
      return;
    }
    if (!form.health_consent) {
      setError('Please give your health data consent to continue.');
      return;
    }
    if (isMinor && (!form.guardian_name.trim() || !form.guardian_consent)) {
      setError('A parent or guardian name and consent are required for members under 18.');
      return;
    }
    setSubmitting(true);
    try {
      const res = await api(`/public/gym/${slug}/join`, {
        method: 'POST',
        body: {
          ...form,
          height_cm: Number(form.height_cm),
          weight_kg: Number(form.weight_kg),
          offer_code: appliedOffer ? offerInput.trim().toUpperCase() : '',
        },
      });
      router.push(res.redirect || `/checkout/${res.invoice_id}?gym=${slug}`);
      router.refresh();
    } catch (err: any) {
      setError(err.message || 'Could not complete your join request.');
      setSubmitting(false);
    }
  };

  if (loading) return <div className="min-h-screen bg-[#F7F8F6]"><PageLoader label="Preparing your membership…" /></div>;
  if (!gymData) {
    return (
      <div className="flex min-h-screen flex-col items-center justify-center bg-[#F7F8F6] px-5 text-center">
        <p className="text-2xl font-extrabold text-slate-900">Gym not found</p>
        <Link href="/" className="btn-primary mt-5">Back to JourneyFitDaily</Link>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-[#F7F8F6]" style={{ ['--gym-primary' as any]: primary }}>
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-5">
          <Link href={`/gym/${slug}`} className="inline-flex items-center gap-2 text-[13px] font-bold text-slate-600 hover:text-slate-900">
            <ArrowLeft size={15} /> Back to {gymData.gym?.name}
          </Link>
          <span className="inline-flex items-center gap-1.5 text-[12px] font-semibold text-slate-500"><Lock size={13} /> Secure online joining</span>
        </div>
      </header>

      <div className="mx-auto max-w-6xl px-5 py-10">
        <div className="max-w-2xl">
          <p className="eyebrow" style={{ color: '#3F6B1F' }}>Join {gymData.gym?.name}</p>
          <h1 className="font-display mt-2 text-[32px] font-extrabold tracking-tight text-slate-900 sm:text-[38px]">Your membership starts here</h1>
          <p className="mt-2 text-[14.5px] leading-relaxed text-slate-500">Choose your plan, tell us a little about your goals, and create your member account. You&apos;ll pay securely on the next step.</p>
        </div>

        <form onSubmit={submit} className="mt-8 grid gap-6 lg:grid-cols-[1fr_360px]">
          <div className="space-y-6">
            {error && <div className="rounded-xl border border-red-100 bg-red-50 px-4 py-3 text-[13px] font-medium text-red-700">{error}</div>}

            <section className="card p-6">
              <div className="flex items-center gap-3">
                <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[#0B1220] text-[12px] font-bold text-white">1</span>
                <h2 className="text-[16px] font-bold text-slate-900">Choose your plan</h2>
              </div>
              <div className="mt-4 grid gap-3">
                {plans.map((p) => (
                  <label key={p.id} className={cx('flex cursor-pointer items-start gap-3 rounded-2xl border p-4 transition', form.plan_id === p.id ? 'border-slate-900 bg-slate-50 ring-2 ring-slate-900/10' : 'border-slate-200 hover:border-slate-300')}>
                    <input type="radio" name="plan" checked={form.plan_id === p.id} onChange={() => set('plan_id', p.id)} className="mt-1 h-4 w-4 accent-slate-900" />
                    <span className="flex-1">
                      <span className="flex flex-wrap items-center justify-between gap-2">
                        <span className="text-[14.5px] font-bold text-slate-900">{p.name} <span className="ml-1 text-[12px] font-medium text-slate-500">· {p.duration_months === 1 ? '1 month' : p.duration_months === 12 ? '12 months' : `${p.duration_months} months`}</span></span>
                        <span className="text-[15px] font-extrabold text-slate-900">{inr(p.price)}</span>
                      </span>
                      <span className="mt-1 block text-[12.5px] text-slate-500">{p.description}</span>
                    </span>
                  </label>
                ))}
              </div>
              <div className="mt-5 grid gap-4 sm:grid-cols-2">
                <Field label="Membership start date" hint="Today or a future date.">
                  <Input type="date" value={form.start_date} min={todayISO()} onChange={(e) => set('start_date', e.target.value)} required />
                </Field>
                <Field label="Offer code" hint={offers.length ? `Try: ${offers.map((o) => o.code).join(', ')}` : 'Optional'}>
                  <div className="flex gap-2">
                    <Input value={offerInput} onChange={(e) => setOfferInput(e.target.value.toUpperCase())} placeholder="Enter code" />
                    <button type="button" onClick={applyOffer} className="btn-outline shrink-0"><Tag size={14} /> Apply</button>
                  </div>
                </Field>
              </div>
              {offerMsg && <p className={cx('mt-2 text-[12.5px] font-medium', appliedOffer ? 'text-emerald-600' : 'text-red-600')}>{offerMsg}</p>}
            </section>

            <section className="card p-6">
              <div className="flex items-center gap-3">
                <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[#0B1220] text-[12px] font-bold text-white">2</span>
                <h2 className="text-[16px] font-bold text-slate-900">Create your member account</h2>
              </div>
              <div className="mt-4 grid gap-4 sm:grid-cols-2">
                <Field label="Full name" required className="sm:col-span-2"><Input value={form.full_name} onChange={(e) => set('full_name', e.target.value)} placeholder="Your full name" required /></Field>
                <Field label="Email address" required><Input type="email" value={form.email} onChange={(e) => set('email', e.target.value)} placeholder="you@example.com" required /></Field>
                <Field label="Mobile number" required><Input value={form.phone} onChange={(e) => set('phone', e.target.value)} placeholder="+91 98xxx xxxxx" required /></Field>
                <Field label="Create a password" required hint="At least 8 characters with a letter and a number." className="sm:col-span-2"><Input type="password" value={form.password} onChange={(e) => set('password', e.target.value)} placeholder="Choose a strong password" required /></Field>
              </div>
              <p className="mt-3 text-[12.5px] text-slate-500">Already have an account? <Link href={`/gym/${slug}/login`} className="font-bold text-slate-900 underline underline-offset-2">Log in</Link></p>
            </section>

            <section className="card p-6">
              <div className="flex items-center gap-3">
                <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[#0B1220] text-[12px] font-bold text-white">3</span>
                <h2 className="text-[16px] font-bold text-slate-900">A little about you</h2>
              </div>
              <div className="mt-4 grid gap-4 sm:grid-cols-2">
                <Field label="Date of birth" required><Input type="date" value={form.date_of_birth} onChange={(e) => set('date_of_birth', e.target.value)} required /></Field>
                <Field label="Gender">
                  <Select value={form.gender} onChange={(e) => set('gender', e.target.value)}>
                    <option value="male">Male</option><option value="female">Female</option><option value="other">Other</option><option value="prefer_not_to_say">Prefer not to say</option>
                  </Select>
                </Field>
                <div className="grid grid-cols-2 gap-4">
                  <Field label="Height (cm)" required><Input type="number" min={80} max={250} value={form.height_cm} onChange={(e) => set('height_cm', e.target.value)} required /></Field>
                  <Field label="Weight (kg)" required><Input type="number" min={20} max={400} step="0.1" value={form.weight_kg} onChange={(e) => set('weight_kg', e.target.value)} required /></Field>
                </div>
                <Field label="Primary goal">
                  <Select value={form.goal} onChange={(e) => set('goal', e.target.value)}>
                    <option value="fat_loss">Lose fat</option><option value="weight_loss">Lose weight</option><option value="muscle_gain">Build muscle</option><option value="strength">Get stronger</option><option value="endurance">Improve endurance</option><option value="general_fitness">General fitness</option>
                  </Select>
                </Field>
                <Field label="Activity level">
                  <Select value={form.activity_level} onChange={(e) => set('activity_level', e.target.value)}>
                    <option value="light">Lightly active</option><option value="moderate">Moderately active</option><option value="active">Very active</option><option value="very_active">Athlete</option>
                  </Select>
                </Field>
                <Field label="Medical conditions or injuries (optional)" className="sm:col-span-2">
                  <Textarea value={form.medical_conditions} onChange={(e) => set('medical_conditions', e.target.value)} placeholder="Anything your trainer should know? Leave blank if none." rows={2} />
                </Field>
                <Field label="Emergency contact name" required><Input value={form.emergency_contact_name} onChange={(e) => set('emergency_contact_name', e.target.value)} placeholder="Name" required /></Field>
                <Field label="Emergency contact phone" required><Input value={form.emergency_contact_phone} onChange={(e) => set('emergency_contact_phone', e.target.value)} placeholder="Phone number" required /></Field>
              </div>
              {isMinor && (
                <div className="mt-5 rounded-2xl border border-amber-200 bg-amber-50 p-4">
                  <p className="text-[13px] font-bold text-amber-900">Parent / guardian consent required (under 18)</p>
                  <div className="mt-3 grid gap-3 sm:grid-cols-2">
                    <Field label="Parent / guardian name" required><Input value={form.guardian_name} onChange={(e) => set('guardian_name', e.target.value)} /></Field>
                    <label className="mt-6 flex items-start gap-2.5 text-[12.5px] text-amber-900">
                      <input type="checkbox" checked={form.guardian_consent} onChange={(e) => set('guardian_consent', e.target.checked)} className="mt-0.5 h-4 w-4 accent-amber-700" />
                      I am the parent/guardian and I consent to this membership and health data processing.
                    </label>
                  </div>
                </div>
              )}
            </section>

            <section className="card p-6">
              <div className="flex items-center gap-3">
                <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[#0B1220] text-[12px] font-bold text-white">4</span>
                <h2 className="text-[16px] font-bold text-slate-900">Consent & finish</h2>
              </div>
              <label className="mt-4 flex items-start gap-3 rounded-2xl border border-slate-200 bg-slate-50/70 p-4 text-[12.5px] leading-relaxed text-slate-600">
                <input type="checkbox" checked={form.health_consent} onChange={(e) => set('health_consent', e.target.checked)} className="mt-0.5 h-4 w-4 rounded border-slate-300 accent-slate-900" required />
                <span><strong className="font-semibold text-slate-800">Health & fitness data consent.</strong> I consent to {gymData.gym?.name} and JourneyFitDaily storing my health, body measurement, emergency contact and activity information to deliver my membership and fitness plans. I can withdraw consent or request deletion by contacting the gym.</span>
              </label>
              <Button type="submit" variant="primary" size="lg" loading={submitting} icon={<ArrowRight size={17} />} className="mt-5 w-full sm:w-auto" style={undefined}>
                Continue to secure payment · {inr(total)}
              </Button>
            </section>
          </div>

          <aside>
            <div className="sticky top-6 space-y-4">
              <div className="overflow-hidden rounded-3xl border border-slate-200 bg-white shadow-soft">
                <div className="relative h-28">
                  <img src={b.hero_image_url || '/images/gym-interior.jpg'} alt="" className="h-full w-full object-cover" />
                  <div className="absolute inset-0 bg-gradient-to-t from-black/60 to-transparent" />
                  <p className="absolute bottom-3 left-4 text-[14px] font-extrabold text-white">{gymData.gym?.name}</p>
                </div>
                <div className="p-5">
                  <p className="text-[11px] font-bold uppercase tracking-[0.14em] text-slate-400">Order summary</p>
                  {plan ? (
                    <>
                      <div className="mt-4 space-y-2.5 text-[13.5px]">
                        <div className="flex justify-between gap-3"><span className="text-slate-500">{plan.name} membership</span><span className="font-semibold text-slate-900">{inr(plan.price)}</span></div>
                        <div className="flex justify-between gap-3 text-slate-500"><span>Starts</span><span>{new Date(form.start_date + 'T00:00:00').toLocaleDateString('en-IN', { day: 'numeric', month: 'short', year: 'numeric' })}</span></div>
                        {discount > 0 && <div className="flex justify-between gap-3 text-emerald-600"><span>Offer ({appliedOffer.code})</span><span className="font-semibold">− {inr(discount)}</span></div>}
                      </div>
                      <div className="mt-4 flex items-end justify-between border-t border-dashed border-slate-200 pt-4">
                        <span className="text-[13px] font-semibold text-slate-600">Total due today</span>
                        <span className="font-display text-[26px] font-extrabold tracking-tight text-slate-900">{inr(total)}</span>
                      </div>
                      <div className="mt-4 space-y-2 text-[12px] text-slate-500">
                        <p className="flex items-center gap-2"><Check size={13} className="text-emerald-500" /> Secure payment on the next step</p>
                        <p className="flex items-center gap-2"><Check size={13} className="text-emerald-500" /> Member app access right after payment</p>
                        <p className="flex items-center gap-2"><Check size={13} className="text-emerald-500" /> Your first measurement recorded at signup</p>
                      </div>
                    </>
                  ) : (
                    <p className="mt-3 text-[13px] text-slate-500">Choose a plan to see your total.</p>
                  )}
                </div>
              </div>
              <div className="flex items-start gap-2.5 rounded-2xl border border-slate-200 bg-white p-4 text-[12px] leading-relaxed text-slate-500 shadow-soft">
                <ShieldCheck size={17} className="mt-0.5 shrink-0 text-emerald-600" /> Payments are processed securely. In this demo environment a sandbox checkout is used — no real money is charged.
              </div>
            </div>
          </aside>
        </form>
      </div>
    </div>
  );
}

export default function JoinPage() {
  return (
    <Suspense fallback={<div className="min-h-screen bg-[#F7F8F6]"><PageLoader /></div>}>
      <JoinInner />
    </Suspense>
  );
}
